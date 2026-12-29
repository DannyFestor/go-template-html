//go:build feature

package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/factory"
	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/testsupport/testapp"
	"github.com/DannyFestor/go-template-html/internal/testsupport/testtotp"
)

const (
	loginExpiredStatus  = "Your login has expired. Please log in again."
	invalidRecoveryCode = "The provided recovery code is invalid."
	pendingLoginTimeout = time.Microsecond
	alertSelector       = `form [role="alert"]`
)

func adasTwoFactorSecret() domain.TwoFactorSecret {
	return domain.TwoFactorSecret("12345678901234567890")
}

func adasRecoveryCodes() []domain.RecoveryCode {
	return []domain.RecoveryCode{"AAAAAAAAAA-BBBBBBBBBB", "CCCCCCCCCC-DDDDDDDDDD", "EEEEEEEEEE-FFFFFFFFFF"}
}

func (a *app) createAdaWithTwoFactor(t *testing.T) domain.User {
	t.Helper()

	ada := a.createAda(t)
	require.NoError(t, a.TwoFactorSecrets.Save(t.Context(), ada.ID, adasTwoFactorSecret()))
	require.NoError(t, a.RecoveryCodes.Add(t.Context(), ada.ID, adasRecoveryCodes()))

	return ada
}

func (a *app) challenge(t *testing.T, form url.Values) response {
	t.Helper()

	return a.post(t, route.TwoFactorChallenge, form)
}

func (a *app) passWithTheCode(t *testing.T) response {
	t.Helper()

	return a.challenge(t, url.Values{"code": {testtotp.CodeNow(adasTwoFactorSecret())}})
}

func (a *app) logInUpToTheChallenge(t *testing.T, form url.Values) {
	t.Helper()

	loggedIn := a.login(t, form)

	require.Equal(t, http.StatusSeeOther, loggedIn.status)
	require.Equal(t, route.TwoFactorChallenge, loggedIn.header.Get("Location"))
}

func (a *app) isSignedIn(t *testing.T) bool {
	t.Helper()

	return a.get(t, route.Dashboard).status == http.StatusOK
}

func startAppAtTheChallenge(t *testing.T) (*app, domain.User) {
	t.Helper()

	running := startApp(t)
	ada := running.createAdaWithTwoFactor(t)
	running.logInUpToTheChallenge(t, credentials(adaEmail, factory.Password))

	return running, ada
}

func TestACorrectPasswordSendsAUserWithTwoFactorAuthenticationToTheChallengeWithoutSigningThemIn(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createAdaWithTwoFactor(t)

	loggedIn := running.login(t, credentials(adaEmail, factory.Password))

	require.Equal(t, http.StatusSeeOther, loggedIn.status)
	assert.Equal(t, route.TwoFactorChallenge, loggedIn.header.Get("Location"))

	guarded := running.get(t, route.Dashboard)
	assert.Equal(t, http.StatusSeeOther, guarded.status)
	assert.Equal(t, route.Login, guarded.header.Get("Location"))
}

func TestAWrongPasswordNeverReachesTheChallenge(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createAdaWithTwoFactor(t)

	refused := running.login(t, credentials(adaEmail, "wrong"))

	assert.Equal(t, http.StatusUnprocessableEntity, refused.status)
	assert.Equal(t, http.StatusSeeOther, running.get(t, route.TwoFactorChallenge).status)
	assert.Equal(t, route.Login, running.get(t, route.TwoFactorChallenge).header.Get("Location"))
}

func TestTheChallengePageAsksForTheAuthenticatorCodeAndOffersARecoveryCode(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)

	document := running.page(t, route.TwoFactorChallenge)

	form := document.Find(`main#public-main form[method="post"][action="` + route.TwoFactorChallenge + `"]`)
	require.Equal(t, 1, form.Length())
	assert.Equal(t, "false", form.AttrOr("hx-boost", ""))
	assert.Equal(t, 1, form.Find(`input[name="code"]`).Length())
	assert.Equal(t, 0, form.Find(`input[name="recovery_code"]`).Length())
	assert.Equal(t, 1, document.Find(`main#public-main a[href="`+route.TwoFactorChallenge+`?recovery=1"]`).Length())
}

func TestTheChallengePageAsksForARecoveryCodeOnRequest(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)

	document := running.page(t, route.TwoFactorChallenge+"?recovery=1")

	form := document.Find(`main#public-main form[action="` + route.TwoFactorChallenge + `"]`)
	assert.Equal(t, 1, form.Find(`input[name="recovery_code"]`).Length())
	assert.Equal(t, 0, form.Find(`input[name="code"]`).Length())
	assert.Equal(t, 1, document.Find(`main#public-main a[href="`+route.TwoFactorChallenge+`"]`).Length())
}

func TestAValidCodeCompletesTheLogin(t *testing.T) {
	t.Parallel()

	running, ada := startAppAtTheChallenge(t)

	passed := running.passWithTheCode(t)

	require.Equal(t, http.StatusSeeOther, passed.status)
	assert.Equal(t, route.Dashboard, passed.header.Get("Location"))
	assert.Equal(t, ada.Name, running.page(t, route.Dashboard).Find("#user-menu-name").Text())
}

func TestAValidCodeSendsTheUserToThePageTheyAskedForAsAGuest(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createAdaWithTwoFactor(t)
	require.Equal(t, route.Login, running.get(t, route.SettingsAppearance).header.Get("Location"))
	running.logInUpToTheChallenge(t, credentials(adaEmail, factory.Password))

	passed := running.passWithTheCode(t)

	assert.Equal(t, route.SettingsAppearance, passed.header.Get("Location"))
}

func TestAnInvalidCodeReRendersTheChallengeAndLeavesTheUserSignedOut(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)

	refused := running.challenge(t, url.Values{"code": {testtotp.CodeNotAcceptedNow(adasTwoFactorSecret())}})

	require.Equal(t, http.StatusUnprocessableEntity, refused.status)
	assert.Equal(t, invalidTwoFactorCode, refused.document(t).Find("#code-error").Text())
	assert.False(t, running.isSignedIn(t))
}

func TestACodeThatIsNotSixDigitsNamesTheField(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)

	refused := running.challenge(t, url.Values{"code": {"12"}})

	require.Equal(t, http.StatusUnprocessableEntity, refused.status)
	assert.Equal(t,
		"Enter the 6-digit code from your authenticator app.",
		refused.document(t).Find("#code-error").Text(),
	)
}

func TestAReplayedCodeFails(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)
	code := testtotp.CodeNow(adasTwoFactorSecret())
	require.Equal(t, http.StatusSeeOther, running.challenge(t, url.Values{"code": {code}}).status)
	require.Equal(t, http.StatusSeeOther, running.post(t, route.Logout, url.Values{}).status)
	running.logInUpToTheChallenge(t, credentials(adaEmail, factory.Password))

	replayed := running.challenge(t, url.Values{"code": {code}})

	require.Equal(t, http.StatusUnprocessableEntity, replayed.status)
	assert.Equal(t, invalidTwoFactorCode, replayed.document(t).Find("#code-error").Text())
	assert.False(t, running.isSignedIn(t))
}

func TestARecoveryCodeCompletesTheLoginOnce(t *testing.T) {
	t.Parallel()

	running, ada := startAppAtTheChallenge(t)
	form := url.Values{"recovery_code": {string(adasRecoveryCodes()[0])}}

	passed := running.challenge(t, form)

	require.Equal(t, http.StatusSeeOther, passed.status)
	assert.Equal(t, route.Dashboard, passed.header.Get("Location"))
	assert.True(t, running.isSignedIn(t))
	assert.Len(t, running.recoveryCodesOf(t, ada), len(adasRecoveryCodes())-1)

	require.Equal(t, http.StatusSeeOther, running.post(t, route.Logout, url.Values{}).status)
	running.logInUpToTheChallenge(t, credentials(adaEmail, factory.Password))

	reused := running.challenge(t, form)

	require.Equal(t, http.StatusUnprocessableEntity, reused.status)
	assert.Equal(t, invalidRecoveryCode, reused.document(t).Find("#recovery_code-error").Text())
	assert.False(t, running.isSignedIn(t))
}

func TestARecoveryCodeIsAcceptedInLowerCaseAndWithSurroundingSpaces(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)

	passed := running.challenge(t, url.Values{"recovery_code": {" cccccccccc-dddddddddd "}})

	assert.Equal(t, http.StatusSeeOther, passed.status)
	assert.True(t, running.isSignedIn(t))
}

func TestAnUnknownRecoveryCodeReRendersTheRecoveryForm(t *testing.T) {
	t.Parallel()

	running, ada := startAppAtTheChallenge(t)

	refused := running.challenge(t, url.Values{"recovery_code": {"ZZZZZZZZZZ-ZZZZZZZZZZ"}})

	require.Equal(t, http.StatusUnprocessableEntity, refused.status)
	document := refused.document(t)
	assert.Equal(t, 1, document.Find(`form input[name="recovery_code"]`).Length())
	assert.Equal(t, invalidRecoveryCode, document.Find("#recovery_code-error").Text())
	assert.Len(t, running.recoveryCodesOf(t, ada), len(adasRecoveryCodes()))
}

func TestThePendingLoginExpires(t *testing.T) {
	t.Parallel()

	config := liveConfig(t)
	config.Session.TwoFactorChallengeTimeout = pendingLoginTimeout
	running := startAppOn(t, config)
	running.createAdaWithTwoFactor(t)
	running.logInUpToTheChallenge(t, credentials(adaEmail, factory.Password))

	page := running.get(t, route.TwoFactorChallenge)
	assert.Equal(t, http.StatusSeeOther, page.status)
	assert.Equal(t, route.Login, page.header.Get("Location"))

	passed := running.passWithTheCode(t)
	assert.Equal(t, http.StatusSeeOther, passed.status)
	assert.Equal(t, route.Login, passed.header.Get("Location"))
	assert.False(t, running.isSignedIn(t))
	assert.Equal(t, loginExpiredStatus, running.page(t, route.Login).Find(statusSelector).Text())
}

func TestTheChallengeWithoutAPendingLoginSendsTheVisitorToTheLoginPage(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createAdaWithTwoFactor(t)

	for name, fetch := range map[string]func() response{
		"page": func() response { return running.get(t, route.TwoFactorChallenge) },
		"code": func() response { return running.passWithTheCode(t) },
	} {
		sent := fetch()

		assert.Equal(t, http.StatusSeeOther, sent.status, name)
		assert.Equal(t, route.Login, sent.header.Get("Location"), name)
	}
}

func TestSigningInEndsThePendingLogin(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)
	require.Equal(t, http.StatusSeeOther, running.passWithTheCode(t).status)
	require.Equal(t, http.StatusSeeOther, running.post(t, route.Logout, url.Values{}).status)

	assert.Equal(t, route.Login, running.get(t, route.TwoFactorChallenge).header.Get("Location"))
}

func TestTheChallengeSharesOneRateLimitBetweenCodesAndRecoveryCodes(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)
	wrongCode := testtotp.CodeNotAcceptedNow(adasTwoFactorSecret())

	for attempt := range testapp.RateLimitAttempts {
		form := url.Values{"code": {wrongCode}}
		if attempt%2 == 1 {
			form = url.Values{"recovery_code": {"ZZZZZZZZZZ-ZZZZZZZZZZ"}}
		}

		require.Equal(t, http.StatusUnprocessableEntity, running.challenge(t, form).status)
	}

	refused := running.passWithTheCode(t)

	assert.Equal(t, http.StatusTooManyRequests, refused.status)
	assert.NotEmpty(t, refused.header.Get("Retry-After"))
	assert.Equal(t, rateLimitedMessage, refused.document(t).Find(alertSelector).Text())
	assert.False(t, running.isSignedIn(t))
}

func TestTheChallengeRateLimitCountsPerPendingUser(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)
	wrongCode := testtotp.CodeNotAcceptedNow(adasTwoFactorSecret())

	for range testapp.RateLimitAttempts {
		require.Equal(t, http.StatusUnprocessableEntity, running.challenge(t, url.Values{"code": {wrongCode}}).status)
	}

	grace, err := running.factory().User().WithEmail("grace@example.com").Create(t.Context())
	require.NoError(t, err)
	require.NoError(t, running.TwoFactorSecrets.Save(t.Context(), grace.ID, adasTwoFactorSecret()))
	running.logInUpToTheChallenge(t, credentials("grace@example.com", factory.Password))

	assert.Equal(t, http.StatusUnprocessableEntity, running.challenge(t, url.Values{"code": {wrongCode}}).status)
}

func TestARememberedLoginIssuesNoRememberCookieBeforeTheChallengeIsPassed(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createAdaWithTwoFactor(t)
	running.logInUpToTheChallenge(t, adasRememberedCredentials())

	assert.Empty(t, running.rememberCookie(t))

	require.Equal(t, http.StatusSeeOther, running.passWithTheCode(t).status)

	assert.NotEmpty(t, running.rememberCookie(t))
}

func TestALoginThatDidNotAskToBeRememberedStaysUnremembered(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)

	require.Equal(t, http.StatusSeeOther, running.passWithTheCode(t).status)

	assert.Empty(t, running.rememberCookie(t))
}

func TestASignedInUserRequestingTheChallengeIsSentToTheDashboard(t *testing.T) {
	t.Parallel()

	running, _ := startAppAtTheChallenge(t)
	require.Equal(t, http.StatusSeeOther, running.passWithTheCode(t).status)

	fetched := running.get(t, route.TwoFactorChallenge)

	assert.Equal(t, http.StatusSeeOther, fetched.status)
	assert.Equal(t, route.Dashboard, fetched.header.Get("Location"))
}
