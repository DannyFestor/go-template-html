//go:build feature

package feature_test

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/factory"
	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/testsupport"
	"github.com/DannyFestor/go-template-html/internal/testsupport/testapp"
)

const (
	passwordUpdated          = "Your password has been updated."
	incorrectCurrentPassword = "The current password is incorrect."
	sessionCookieName        = "session"
)

func (a *app) updatePassword(t *testing.T, current, password, confirmation string) response {
	t.Helper()

	return a.post(t, route.SettingsPassword, url.Values{
		"current_password":      {current},
		"password":              {password},
		"password_confirmation": {confirmation},
	})
}

func (a *app) changePassword(t *testing.T) response {
	t.Helper()

	return a.updatePassword(t, factory.Password, newPassword, newPassword)
}

func (a *app) sessionCookie(t *testing.T) string {
	t.Helper()

	for _, cookie := range a.cookies(t) {
		if cookie.Name == sessionCookieName {
			return cookie.Value
		}
	}

	return ""
}

func (a *app) logOutAndLogInWith(t *testing.T, password string) response {
	t.Helper()

	require.Equal(t, http.StatusSeeOther, a.post(t, route.Logout, url.Values{}).status)

	return a.login(t, credentials(adaEmail, password))
}

func (a *app) signedInFromAnotherDevice(t *testing.T) *http.Client {
	t.Helper()

	jar, err := cookiejar.New(nil)
	require.NoError(t, err)

	device := *a.server.Client()
	device.Jar = jar

	loggedIn := a.sendThrough(t, &device, outgoing{
		method:  http.MethodPost,
		path:    route.Login,
		headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"},
		body:    strings.NewReader(credentials(adaEmail, factory.Password).Encode()),
	})
	require.Equal(t, http.StatusSeeOther, loggedIn.status)

	return &device
}

func (a *app) dashboardFrom(t *testing.T, device *http.Client) response {
	t.Helper()

	return a.sendThrough(t, device, outgoing{method: http.MethodGet, path: route.Dashboard, headers: nil, body: nil})
}

func TestThePasswordSettingsPageShowsTheForm(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.signInAsAda(t)

	document := running.page(t, route.SettingsPassword)

	form := document.Find(`main#app-main form[method="post"][action="/settings/password"]`)
	require.Equal(t, 1, form.Length())
	assert.Equal(
		t,
		"current-password",
		form.Find(`input[type="password"][name="current_password"]`).AttrOr("autocomplete", ""),
	)
	assert.Equal(t, "new-password", form.Find(`input[type="password"][name="password"]`).AttrOr("autocomplete", ""))
	assert.Equal(
		t,
		"new-password",
		form.Find(`input[type="password"][name="password_confirmation"]`).AttrOr("autocomplete", ""),
	)
}

func TestTheRightCurrentPasswordChangesThePasswordAndKeepsTheSessionSignedIn(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.signInAsAda(t)

	changed := running.changePassword(t)

	require.Equal(t, http.StatusSeeOther, changed.status)
	require.Equal(t, route.SettingsPassword, changed.header.Get("Location"))
	assert.Equal(
		t,
		passwordUpdated,
		running.page(t, route.SettingsPassword).Find(`main#app-main [role="status"]`).Text(),
	)
	assert.Equal(t, http.StatusOK, running.get(t, route.Dashboard).status)
	assert.Equal(t, http.StatusSeeOther, running.logOutAndLogInWith(t, newPassword).status)
}

func TestTheOldPasswordNoLongerLogsIn(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.signInAsAda(t)
	require.Equal(t, http.StatusSeeOther, running.changePassword(t).status)

	assert.Equal(t, http.StatusUnprocessableEntity, running.logOutAndLogInWith(t, factory.Password).status)
}

func TestChangingThePasswordRenewsTheSessionToken(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.signInAsAda(t)
	before := running.sessionCookie(t)
	require.NotEmpty(t, before)

	require.Equal(t, http.StatusSeeOther, running.changePassword(t).status)

	assert.NotEmpty(t, running.sessionCookie(t))
	assert.NotEqual(t, before, running.sessionCookie(t))
}

func TestAWrongCurrentPasswordReRendersWithAnErrorAndChangesNothing(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.signInAsAda(t)

	refused := running.updatePassword(t, "not the password", newPassword, newPassword)

	assert.Equal(t, http.StatusUnprocessableEntity, refused.status)
	document := refused.document(t)
	assert.Equal(t, incorrectCurrentPassword, document.Find("#current_password-error").Text())
	assertNoPasswordIsRefilled(t, document)
	assert.Equal(t, http.StatusSeeOther, running.logOutAndLogInWith(t, factory.Password).status)
}

func TestAnInvalidNewPasswordReRendersWithAnErrorAndChangesNothing(t *testing.T) {
	t.Parallel()

	for name, attempt := range map[string]struct {
		password, confirmation, field, message string
	}{
		"too short": {
			"short", "short", "password",
			"The password must be at least 8 characters.",
		},
		"not confirmed": {
			newPassword, "another password", "password_confirmation",
			"The passwords do not match.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			running := startApp(t)
			running.signInAsAda(t)

			refused := running.updatePassword(t, factory.Password, attempt.password, attempt.confirmation)

			assert.Equal(t, http.StatusUnprocessableEntity, refused.status)
			document := refused.document(t)
			assert.Equal(t, attempt.message, document.Find("#"+attempt.field+"-error").Text())
			assertNoPasswordIsRefilled(t, document)
			assert.Equal(t, http.StatusSeeOther, running.logOutAndLogInWith(t, factory.Password).status)
		})
	}
}

func TestAMissingCurrentPasswordNamesTheField(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.signInAsAda(t)

	refused := running.updatePassword(t, "", newPassword, newPassword)

	assert.Equal(t, http.StatusUnprocessableEntity, refused.status)
	assert.Equal(t, "Enter your current password.", refused.document(t).Find("#current_password-error").Text())
}

func TestChangingThePasswordSignsOutTheOtherSessionsAndForgetsTheRememberedDevices(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createAda(t)
	otherDevice := running.signedInFromAnotherDevice(t)
	require.Equal(t, http.StatusOK, running.dashboardFrom(t, otherDevice).status)
	require.Equal(t, http.StatusSeeOther, running.login(t, adasRememberedCredentials()).status)
	remembered := running.rememberCookie(t)
	require.NotEmpty(t, remembered)

	require.Equal(t, http.StatusSeeOther, running.changePassword(t).status)

	signedOut := running.dashboardFrom(t, otherDevice)
	assert.Equal(t, http.StatusSeeOther, signedOut.status)
	assert.Equal(t, route.Login, signedOut.header.Get("Location"))
	running.post(t, route.Logout, url.Values{})
	running.replayRememberCookie(t, remembered)
	assertStillAGuest(t, running)
}

func TestAnUnverifiedUserCanChangeTheirPassword(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	testsupport.Must(running.factory().User().WithEmail(adaEmail).Unverified().Create(t.Context()))(t)
	require.Equal(t, http.StatusSeeOther, running.login(t, credentials(adaEmail, factory.Password)).status)

	changed := running.changePassword(t)

	assert.Equal(t, http.StatusSeeOther, changed.status)
	assert.Equal(t, route.SettingsPassword, changed.header.Get("Location"))
}

func TestChangingThePasswordIsRateLimitedPerUser(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.signInAsAda(t)

	for range testapp.RateLimitAttempts {
		require.Equal(
			t,
			http.StatusUnprocessableEntity,
			running.updatePassword(t, "wrong", newPassword, newPassword).status,
		)
	}

	refused := running.changePassword(t)

	assert.Equal(t, http.StatusTooManyRequests, refused.status)
	assert.NotEmpty(t, refused.header.Get("Retry-After"))
	assert.Equal(t, rateLimitedMessage, refused.document(t).Find(`main#app-main form [role="alert"]`).Text())
	assert.Equal(t, http.StatusSeeOther, running.logOutAndLogInWith(t, factory.Password).status)
}

func TestAGuestRequestingThePasswordSettingsIsSentToLogin(t *testing.T) {
	t.Parallel()

	running := startApp(t)

	for name, fetched := range map[string]response{
		"page": running.get(t, route.SettingsPassword),
		"form": running.changePassword(t),
	} {
		assert.Equal(t, http.StatusSeeOther, fetched.status, name)
		assert.Equal(t, route.Login, fetched.header.Get("Location"), name)
	}
}

func assertNoPasswordIsRefilled(t *testing.T, document *goquery.Document) {
	t.Helper()

	document.Find(`main#app-main form input[type="password"]`).Each(func(_ int, input *goquery.Selection) {
		assert.Empty(t, input.AttrOr("value", ""), input.AttrOr("name", ""))
	})
}
