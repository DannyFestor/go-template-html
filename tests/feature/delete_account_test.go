//go:build feature

package feature_test

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/factory"
	"github.com/DannyFestor/go-template-html/internal/route"
)

const deleteAccountFormPattern = `form[method="post"][action="/settings/profile/delete"]`

type device struct {
	app    *app
	client *http.Client
}

func (a *app) deleteAccount(t *testing.T) response {
	t.Helper()

	return a.post(t, route.SettingsDeleteAccount, url.Values{})
}

func (a *app) newDevice(t *testing.T) *device {
	t.Helper()

	jar, err := cookiejar.New(nil)
	require.NoError(t, err)

	client := *a.server.Client()
	client.Jar = jar

	return &device{app: a, client: &client}
}

func (d *device) login(t *testing.T, form url.Values) response {
	t.Helper()

	return d.app.sendThrough(t, d.client, outgoing{
		method:  http.MethodPost,
		path:    route.Login,
		headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"},
		body:    strings.NewReader(form.Encode()),
	})
}

func (d *device) get(t *testing.T, path string) response {
	t.Helper()

	return d.app.sendThrough(t, d.client, outgoing{method: http.MethodGet, path: path, headers: nil, body: nil})
}

func startAppAsAdaWhoConfirmedHerPassword(t *testing.T) *app {
	t.Helper()

	running := startAppAsVerifiedAda(t)
	require.Equal(t, http.StatusSeeOther, running.confirmPassword(t, factory.Password).status)

	return running
}

func assertAdaHasNoAccount(t *testing.T, running *app) {
	t.Helper()

	_, found, err := running.Users.FindByEmail(t.Context(), adaEmail)
	require.NoError(t, err)
	assert.False(t, found, "account")
}

func assertAdaStillHasHerAccount(t *testing.T, running *app) {
	t.Helper()

	_, found, err := running.Users.FindByEmail(t.Context(), adaEmail)
	require.NoError(t, err)
	assert.True(t, found, "account")
}

func TestTheProfilePageOffersToDeleteTheAccountInAConfirmationDialog(t *testing.T) {
	t.Parallel()

	document := startAppAsVerifiedAda(t).page(t, route.SettingsProfile)

	form := document.Find(`main#app-main [role="dialog"] ` + deleteAccountFormPattern)
	require.Equal(t, 1, form.Length())
	assert.Equal(t, "false", form.AttrOr("hx-boost", ""))
	assert.Equal(t, 1, form.Find("button[type=submit]").Length())
}

func TestDeletingTheAccountSignsTheUserOutRemovesTheAccountAndGoesHome(t *testing.T) {
	t.Parallel()

	running := startAppAsAdaWhoConfirmedHerPassword(t)

	deleted := running.deleteAccount(t)

	require.Equal(t, http.StatusSeeOther, deleted.status)
	assert.Equal(t, route.Home, deleted.header.Get("Location"))
	assertAdaHasNoAccount(t, running)
	assertStillAGuest(t, running)
	assert.Equal(t, http.StatusUnprocessableEntity, running.login(t, credentials(adaEmail, factory.Password)).status)
}

func TestDeletingTheAccountEndsItsOtherSessions(t *testing.T) {
	t.Parallel()

	running := startAppAsAdaWhoConfirmedHerPassword(t)
	otherDevice := running.newDevice(t)
	require.Equal(t, http.StatusSeeOther, otherDevice.login(t, credentials(adaEmail, factory.Password)).status)
	require.Equal(t, http.StatusOK, otherDevice.get(t, route.Dashboard).status)

	require.Equal(t, http.StatusSeeOther, running.deleteAccount(t).status)

	signedOut := otherDevice.get(t, route.Dashboard)
	assert.Equal(t, http.StatusSeeOther, signedOut.status)
	assert.Equal(t, route.Login, signedOut.header.Get("Location"))
}

func TestDeletingTheAccountRemovesItsRememberTokens(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createAda(t)
	require.Equal(t, http.StatusSeeOther, running.login(t, adasRememberedCredentials()).status)
	remembered := running.rememberCookie(t)
	require.NotEmpty(t, remembered)
	require.Equal(t, http.StatusSeeOther, running.confirmPassword(t, factory.Password).status)

	require.Equal(t, http.StatusSeeOther, running.deleteAccount(t).status)

	assert.Empty(t, running.rememberCookie(t), "the device's cookie")
	running.replayRememberCookie(t, remembered)
	replayed := running.get(t, route.Dashboard)
	assert.Equal(t, http.StatusSeeOther, replayed.status)
	assert.Equal(t, route.Login, replayed.header.Get("Location"))
}

func TestDeletingTheAccountWithoutARecentPasswordConfirmationRedirectsToConfirmAndKeepsTheAccount(t *testing.T) {
	t.Parallel()

	running := startAppAsVerifiedAda(t)

	refused := running.deleteAccount(t)

	assert.Equal(t, http.StatusSeeOther, refused.status)
	assert.Equal(t, route.ConfirmPassword, refused.header.Get("Location"))
	assertAdaStillHasHerAccount(t, running)
	assert.Equal(t, http.StatusOK, running.get(t, route.Dashboard).status, "still signed in")
}

func TestAnUnverifiedUserCanDeleteTheirAccount(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createUnverifiedAda(t)
	running.loginAs(t, adaEmail)
	require.Equal(t, http.StatusSeeOther, running.confirmPassword(t, factory.Password).status)

	deleted := running.deleteAccount(t)

	require.Equal(t, http.StatusSeeOther, deleted.status)
	assert.Equal(t, route.Home, deleted.header.Get("Location"))
	assertAdaHasNoAccount(t, running)
}

func TestAGuestDeletingAnAccountIsSentToLogin(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createAda(t)

	refused := running.deleteAccount(t)

	assert.Equal(t, http.StatusSeeOther, refused.status)
	assert.Equal(t, route.Login, refused.header.Get("Location"))
	assertAdaStillHasHerAccount(t, running)
}
