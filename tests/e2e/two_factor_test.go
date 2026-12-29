//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/factory"
	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/testsupport/testtotp"
)

func TestAUserEnablesTwoFactorAuthenticationAndRevealsTheRecoveryCodes(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	ada := running.createAda(t)
	page := running.openSignedIn(t, ada, route.SettingsTwoFactor)

	require.NoError(t, page.Locator("#password").Fill(factory.Password))
	page.clickTo(t, `form button[type="submit"]`, route.SettingsTwoFactor)

	page.click(t, `form[action="`+route.SettingsTwoFactorEnable+`"] button`)
	require.NoError(t, expect.Locator(page.Locator("#two-factor-setup img")).ToBeVisible())

	require.NoError(t, expect.Page(page.Page).ToHaveURL(page.origin+route.SettingsTwoFactor))

	setupKey, err := page.Locator("[data-setup-key]").TextContent()
	require.NoError(t, err)

	require.NoError(t, page.Locator("#code").Fill(testtotp.CodeNow(testtotp.SecretOf(t, setupKey))))
	page.click(t, `form[action="`+route.SettingsTwoFactorConfirm+`"] button`)

	require.NoError(t, expect.Locator(page.Locator(`main [role="status"]`)).
		ToHaveText("Two-factor authentication is enabled."))
	require.NoError(t, expect.Locator(page.Locator("#recovery-code-list")).ToBeHidden())

	page.click(t, "#recovery-codes button[aria-controls]")

	require.NoError(t, expect.Locator(page.Locator("[data-recovery-code]")).ToHaveCount(domain.RecoveryCodeSetSize))
	require.NoError(t, expect.Locator(page.Locator("#recovery-code-list")).ToBeVisible())
	assert.Empty(t, page.errors.list())
}
