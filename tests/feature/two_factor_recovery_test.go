//go:build feature

package feature_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/route"
)

const (
	twoFactorDisabledStatus = "Two-factor authentication is disabled."
	codesRegeneratedStatus  = "Your recovery codes have been regenerated."
)

func shownRecoveryCodes(document *goquery.Document) []string {
	return document.Find("[data-recovery-code]").Map(func(_ int, code *goquery.Selection) string { return code.Text() })
}

func recoveryCodeTexts(codes []domain.RecoveryCode) []string {
	texts := make([]string, 0, len(codes))
	for _, code := range codes {
		texts = append(texts, string(code))
	}

	return texts
}

func TestTheTwoFactorPageListsTheRecoveryCodesAndHowManyAreLeft(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	running.enableTwoFactor(t)

	document := running.page(t, route.SettingsTwoFactor)

	stored := running.recoveryCodesOf(t, user)
	require.Len(t, stored, domain.RecoveryCodeSetSize)
	assert.ElementsMatch(t, recoveryCodeTexts(stored), shownRecoveryCodes(document))
	assert.Equal(t, "8 of 8 recovery codes remaining", document.Find("[data-recovery-codes-left]").Text())
}

func TestAUsedRecoveryCodeIsNotReplaced(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	running.enableTwoFactor(t)
	used := running.recoveryCodesOf(t, user)[0]

	consumed, err := running.RecoveryCodes.Consume(t.Context(), user.ID, used)
	require.NoError(t, err)
	require.True(t, consumed)

	document := running.page(t, route.SettingsTwoFactor)

	assert.Equal(t, "7 of 8 recovery codes remaining", document.Find("[data-recovery-codes-left]").Text())
	assert.NotContains(t, shownRecoveryCodes(document), string(used))
}

func TestRegeneratingReplacesEveryRecoveryCode(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	running.enableTwoFactor(t)
	before := recoveryCodeTexts(running.recoveryCodesOf(t, user))

	regenerated := running.post(t, route.SettingsTwoFactorRecoveryCodes, url.Values{})

	require.Equal(t, http.StatusSeeOther, regenerated.status)
	assert.Equal(t, route.SettingsTwoFactor, regenerated.header.Get("Location"))

	after := recoveryCodeTexts(running.recoveryCodesOf(t, user))
	assert.Len(t, after, domain.RecoveryCodeSetSize)

	for _, code := range after {
		assert.False(t, slices.Contains(before, code), "code %s survived", code)
	}

	assert.Equal(t, codesRegeneratedStatus, running.page(t, route.SettingsTwoFactor).Find(statusSelector).Text())
}

func TestRegeneratingTopsAnUsedUpSetBackUpToEightCodes(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	running.enableTwoFactor(t)

	for _, code := range running.recoveryCodesOf(t, user)[:3] {
		_, err := running.RecoveryCodes.Consume(t.Context(), user.ID, code)
		require.NoError(t, err)
	}

	running.post(t, route.SettingsTwoFactorRecoveryCodes, url.Values{})

	assert.Len(t, running.recoveryCodesOf(t, user), domain.RecoveryCodeSetSize)
}

func TestRegeneratingWithoutTwoFactorAuthenticationChangesNothing(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)

	regenerated := running.post(t, route.SettingsTwoFactorRecoveryCodes, url.Values{})

	assert.Equal(t, http.StatusSeeOther, regenerated.status)
	assert.Empty(t, running.recoveryCodesOf(t, user))
}

func TestDisablingRemovesTheSecretAndEveryRecoveryCode(t *testing.T) {
	t.Parallel()

	running, user := startAppAsAdaWhoConfirmedThePassword(t)
	running.enableTwoFactor(t)

	disabled := running.post(t, route.SettingsTwoFactorDisable, url.Values{})

	require.Equal(t, http.StatusSeeOther, disabled.status)
	assert.Equal(t, route.SettingsTwoFactor, disabled.header.Get("Location"))

	_, enabled := running.twoFactorSecretOf(t, user)
	assert.False(t, enabled)
	assert.Empty(t, running.recoveryCodesOf(t, user))

	page := running.page(t, route.SettingsTwoFactor)
	assert.Equal(t, twoFactorDisabledStatus, page.Find(statusSelector).Text())
	assert.Equal(t, "Disabled", page.Find(badgeSelector).Text())
}

func TestEnablingTwoFactorAuthenticationLeavesOtherUsersAlone(t *testing.T) {
	t.Parallel()

	running, _ := startAppAsAdaWhoConfirmedThePassword(t)
	running.enableTwoFactor(t)

	grace, err := running.factory().User().WithEmail("grace@example.com").Create(t.Context())
	require.NoError(t, err)

	_, enabled := running.twoFactorSecretOf(t, grace)

	assert.False(t, enabled)
	assert.Empty(t, running.recoveryCodesOf(t, grace))
}
