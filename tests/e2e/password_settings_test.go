//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/factory"
	"github.com/DannyFestor/go-template-html/internal/route"
)

const passwordForm = `form[action="` + route.SettingsPassword + `"]`

func (p browserPage) submitPasswordForm(t *testing.T, current, password string) {
	t.Helper()

	require.NoError(t, p.Locator("#current_password").Fill(current))
	require.NoError(t, p.Locator("#password").Fill(password))
	require.NoError(t, p.Locator("#password_confirmation").Fill(password))
	p.clickTo(t, passwordForm+` button[type="submit"]`, route.SettingsPassword)
}

func TestAUserChangesTheirPasswordThroughTheBrowserAndLogsInWithTheNewOne(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	ada := running.createAda(t)
	page := running.openSignedIn(t, ada, route.SettingsPassword)

	page.submitPasswordForm(t, factory.Password, newPassword)

	require.NoError(
		t,
		expect.Locator(page.Locator(`main [role="status"]`)).ToHaveText("Your password has been updated."),
	)

	page.click(t, "#user-menu-name")
	page.clickTo(t, `form[action="/logout"] button`, route.Home)
	_, err := page.Goto(running.server.URL + route.Login)
	require.NoError(t, err)
	page.logInWith(t, ada.Email, newPassword)

	assert.Empty(t, page.errors.list())
}

func TestAWrongCurrentPasswordShowsItsErrorInPlaceInTheBrowser(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	page := running.openSignedIn(t, running.createAda(t), route.SettingsPassword)

	page.submitPasswordForm(t, "not the password", newPassword)

	require.NoError(t, expect.Locator(page.Locator("#current_password-error")).
		ToHaveText("The current password is incorrect."))
	require.NoError(t, expect.Locator(page.Locator("#user-menu-name")).ToBeVisible())
}
