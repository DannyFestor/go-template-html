//go:build feature

package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/factory"
	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/testsupport/testtotp"
)

const (
	invalidTwoFactorCode   = "The provided code is invalid."
	twoFactorEnabledStatus = "Two-factor authentication is enabled."
	setupCouldNotComplete  = "The setup could not be completed. Start again."
	badgeSelector          = "main#app-main span.rounded-full"
	statusSelector         = `main [role="status"]`
)

type twoFactorSetup struct {
	token    string
	setupKey string
	secret   domain.TwoFactorSecret
}

func startAppAsAdaWhoConfirmedThePassword(t *testing.T) (*app, domain.User) {
	t.Helper()

	running := startApp(t)
	user := running.createAda(t)
	require.Equal(t, http.StatusSeeOther, running.login(t, credentials(adaEmail, factory.Password)).status)
	require.Equal(t, http.StatusSeeOther, running.confirmPassword(t, factory.Password).status)

	return running, user
}

func (a *app) beginTwoFactorSetup(t *testing.T) twoFactorSetup {
	t.Helper()

	started := a.post(t, route.SettingsTwoFactorEnable, url.Values{})
	require.Equal(t, http.StatusOK, started.status)

	return setupOn(t, started.document(t))
}

func setupOn(t *testing.T, document *goquery.Document) twoFactorSetup {
	t.Helper()

	setupKey := document.Find("[data-setup-key]").Text()
	require.NotEmpty(t, setupKey)

	return twoFactorSetup{
		token:    document.Find(`#two-factor-setup input[name="token"]`).AttrOr("value", ""),
		setupKey: setupKey,
		secret:   testtotp.SecretOf(t, setupKey),
	}
}

func (a *app) confirmTwoFactor(t *testing.T, token, code string) response {
	t.Helper()

	return a.post(t, route.SettingsTwoFactorConfirm, url.Values{"token": {token}, "code": {code}})
}

func (a *app) enableTwoFactor(t *testing.T) twoFactorSetup {
	t.Helper()

	setup := a.beginTwoFactorSetup(t)
	confirmed := a.confirmTwoFactor(t, setup.token, testtotp.CodeNow(setup.secret))
	require.Equal(t, http.StatusSeeOther, confirmed.status)

	return setup
}

func (a *app) twoFactorSecretOf(t *testing.T, user domain.User) (domain.TwoFactorSecret, bool) {
	t.Helper()

	secret, found, err := a.TwoFactorSecrets.Find(t.Context(), user.ID)
	require.NoError(t, err)

	return secret, found
}

func (a *app) recoveryCodesOf(t *testing.T, user domain.User) []domain.RecoveryCode {
	t.Helper()

	codes, err := a.RecoveryCodes.List(t.Context(), user.ID)
	require.NoError(t, err)

	return codes
}

func TestTheTwoFactorPagesSendAUserWhoHasNotConfirmedThePasswordToDoSo(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.signInAsAda(t)

	for name, fetch := range map[string]func() response{
		"page":     func() response { return running.get(t, route.SettingsTwoFactor) },
		"enable":   func() response { return running.post(t, route.SettingsTwoFactorEnable, url.Values{}) },
		"confirm":  func() response { return running.confirmTwoFactor(t, "token", "123456") },
		"disable":  func() response { return running.post(t, route.SettingsTwoFactorDisable, url.Values{}) },
		"recovery": func() response { return running.post(t, route.SettingsTwoFactorRecoveryCodes, url.Values{}) },
	} {
		sent := fetch()

		assert.Equal(t, http.StatusSeeOther, sent.status, name)
		assert.Equal(t, route.ConfirmPassword, sent.header.Get("Location"), name)
	}
}

func TestTheTwoFactorPageOffersToEnableItWhileItIsOff(t *testing.T) {
	t.Parallel()

	running, _ := startAppAsAdaWhoConfirmedThePassword(t)

	document := running.page(t, route.SettingsTwoFactor)

	assert.Equal(t, "Disabled", document.Find(badgeSelector).Text())
	assert.Equal(t, 1, document.Find(`form[method="post"][action="`+route.SettingsTwoFactorEnable+`"]`).Length())
	assert.Zero(t, document.Find("[data-recovery-code]").Length())
}

func TestStartingTheSetupShowsTheQRCodeTheSetupKeyAndAFormForTheCode(t *testing.T) {
	t.Parallel()

	running, _ := startAppAsAdaWhoConfirmedThePassword(t)

	started := running.post(t, route.SettingsTwoFactorEnable, url.Values{})

	require.Equal(t, http.StatusOK, started.status)

	document := started.document(t)
	assert.Regexp(t, `^data:image/png;base64,`, document.Find("#two-factor-setup img").AttrOr("src", ""))
	assert.Regexp(t, `^[A-Z2-7]{32}$`, document.Find("[data-setup-key]").Text())
	assert.NotEmpty(t, document.Find(`#two-factor-setup input[name="token"]`).AttrOr("value", ""))
	assert.Equal(t, "one-time-code", document.Find(`#two-factor-setup input[name="code"]`).AttrOr("autocomplete", ""))
}

func TestStartingTheSetupDoesNotEnableTwoFactorAuthenticationYet(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)

	running.beginTwoFactorSetup(t)

	_, enabled := running.twoFactorSecretOf(t, user)
	assert.False(t, enabled)
	assert.Empty(t, running.recoveryCodesOf(t, user))
}

func TestTheSetupResponseIsNeverCompressedBecauseItRevealsASecret(t *testing.T) {
	t.Parallel()

	running, _ := startAppAsAdaWhoConfirmedThePassword(t)

	started := running.send(t, outgoing{
		method:  http.MethodPost,
		path:    route.SettingsTwoFactorEnable,
		headers: map[string]string{"Accept-Encoding": "gzip", "Content-Type": "application/x-www-form-urlencoded"},
		body:    nil,
	})

	assert.Equal(t, http.StatusOK, started.status)
	assert.Empty(t, started.header.Get("Content-Encoding"))
}

func TestAValidCodeEnablesTwoFactorAuthenticationWithTheShownSecret(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	setup := running.beginTwoFactorSetup(t)

	confirmed := running.confirmTwoFactor(t, setup.token, testtotp.CodeNow(setup.secret))

	require.Equal(t, http.StatusSeeOther, confirmed.status)
	assert.Equal(t, route.SettingsTwoFactor, confirmed.header.Get("Location"))

	stored, enabled := running.twoFactorSecretOf(t, user)
	assert.True(t, enabled)
	assert.Equal(t, setup.secret, stored)
	assert.Len(t, running.recoveryCodesOf(t, user), domain.RecoveryCodeSetSize)

	page := running.page(t, route.SettingsTwoFactor)
	assert.Equal(t, twoFactorEnabledStatus, page.Find(statusSelector).Text())
	assert.Equal(t, "Enabled", page.Find(badgeSelector).Text())
}

func TestAWrongCodeDoesNotEnableTwoFactorAuthenticationAndKeepsTheSetupOpen(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	setup := running.beginTwoFactorSetup(t)

	refused := running.confirmTwoFactor(t, setup.token, testtotp.CodeNotAcceptedNow(setup.secret))

	require.Equal(t, http.StatusUnprocessableEntity, refused.status)

	document := refused.document(t)
	assert.Equal(t, invalidTwoFactorCode, document.Find("#code-error").Text())
	assert.Equal(t, setup.setupKey, document.Find("[data-setup-key]").Text())
	assert.Equal(t, setup.token, document.Find(`#two-factor-setup input[name="token"]`).AttrOr("value", ""))

	_, enabled := running.twoFactorSecretOf(t, user)
	assert.False(t, enabled)
	assert.Empty(t, running.recoveryCodesOf(t, user))
}

func TestACodeThatIsNotSixDigitsDoesNotEnableTwoFactorAuthentication(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	setup := running.beginTwoFactorSetup(t)

	refused := running.confirmTwoFactor(t, setup.token, "")

	require.Equal(t, http.StatusUnprocessableEntity, refused.status)
	assert.Equal(t,
		"Enter the 6-digit code from your authenticator app.",
		refused.document(t).Find("#code-error").Text(),
	)

	_, enabled := running.twoFactorSecretOf(t, user)
	assert.False(t, enabled)
}

func TestACodeOfAnotherSecretDoesNotEnableTwoFactorAuthentication(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	setup := running.beginTwoFactorSetup(t)
	other := running.beginTwoFactorSetup(t)

	refused := running.confirmTwoFactor(t, setup.token, testtotp.CodeNotAcceptedNow(other.secret))

	assert.Equal(t, http.StatusUnprocessableEntity, refused.status)

	_, enabled := running.twoFactorSecretOf(t, user)
	assert.False(t, enabled)
}

func TestATamperedSetupTokenSendsTheUserBackToStartAgain(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	setup := running.beginTwoFactorSetup(t)

	refused := running.confirmTwoFactor(t, setup.token+"AA", testtotp.CodeNow(setup.secret))

	require.Equal(t, http.StatusSeeOther, refused.status)
	assert.Equal(t, route.SettingsTwoFactor, refused.header.Get("Location"))
	assert.Equal(t, setupCouldNotComplete, running.page(t, route.SettingsTwoFactor).Find(statusSelector).Text())

	_, enabled := running.twoFactorSecretOf(t, user)
	assert.False(t, enabled)
}

func TestStartingTheSetupAgainWhileEnabledKeepsTheSecret(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	setup := running.enableTwoFactor(t)

	restarted := running.post(t, route.SettingsTwoFactorEnable, url.Values{})

	assert.Equal(t, http.StatusSeeOther, restarted.status)

	stored, _ := running.twoFactorSecretOf(t, user)
	assert.Equal(t, setup.secret, stored)
}

func TestAStaleSetupFormCannotReplaceTheSecretOfEnabledTwoFactorAuthentication(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	stale := running.beginTwoFactorSetup(t)
	enabled := running.enableTwoFactor(t)

	replayed := running.confirmTwoFactor(t, stale.token, testtotp.CodeNow(stale.secret))

	assert.Equal(t, http.StatusSeeOther, replayed.status)

	stored, _ := running.twoFactorSecretOf(t, user)
	assert.Equal(t, enabled.secret, stored)
}
