//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/factory"
	"github.com/DannyFestor/go-template-html/internal/route"
)

const (
	deleteAccountDialog  = "#delete-account"
	deleteAccountTrigger = `button[aria-controls="delete-account"]`
)

func TestAUserDeletesTheirAccountFromTheConfirmationDialogAndIsSignedOut(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	ada := running.createAda(t)
	page := running.openSignedIn(t, ada, route.ConfirmPassword)
	require.NoError(t, page.Locator("#password").Fill(factory.Password))
	page.clickTo(t, `form button[type="submit"]`, route.Dashboard)
	_, err := page.Goto(page.origin + route.SettingsProfile)
	require.NoError(t, err)
	require.NoError(t, expect.Locator(page.Locator(deleteAccountDialog)).ToBeHidden())

	page.click(t, deleteAccountTrigger)
	require.NoError(t, expect.Locator(page.Locator(deleteAccountDialog)).ToBeVisible())
	page.clickTo(t, deleteAccountDialog+` form button[type="submit"]`, route.Home)

	require.NoError(t, expect.Locator(page.Locator("main h1")).ToHaveText("Let's get started"))
	_, err = page.Goto(page.origin + route.Dashboard)
	require.NoError(t, err)
	require.NoError(t, expect.Page(page.Page).ToHaveURL(page.origin+route.Login))
	_, found, err := running.Users.FindByEmail(t.Context(), ada.Email)
	require.NoError(t, err)
	assert.False(t, found, "account")
	assert.Empty(t, page.errors.list())
}

func TestTheDeleteAccountDialogClosesWithoutDeletingAnything(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	ada := running.createAda(t)
	page := running.openSignedIn(t, ada, route.SettingsProfile)

	page.click(t, deleteAccountTrigger)
	require.NoError(t, expect.Locator(page.Locator(deleteAccountDialog)).ToBeVisible())
	page.click(t, deleteAccountDialog+` button[type="button"]`)
	require.NoError(t, expect.Locator(page.Locator(deleteAccountDialog)).ToBeHidden())

	page.click(t, deleteAccountTrigger)
	require.NoError(t, expect.Locator(page.Locator(deleteAccountDialog)).ToBeVisible())
	require.NoError(t, page.Keyboard().Press("Escape"))
	require.NoError(t, expect.Locator(page.Locator(deleteAccountDialog)).ToBeHidden())

	_, found, err := running.Users.FindByEmail(t.Context(), ada.Email)
	require.NoError(t, err)
	assert.True(t, found, "account")
	assert.Empty(t, page.errors.list())
}
