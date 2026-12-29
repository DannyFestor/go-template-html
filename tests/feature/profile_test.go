//go:build feature

package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/testsupport"
)

const (
	graceEmail         = "grace@example.com"
	adasNewEmail       = "ada@new.example.com"
	profileUpdated     = "Profile updated."
	profileEmailMoved  = "Profile updated. A verification link has been sent to your new email address."
	emailAlreadyTaken  = "This email address is already registered."
	profileFormPattern = `main#app-main form[method="post"][action="/settings/profile"]`
)

func (a *app) updateProfile(t *testing.T, name, email string) response {
	t.Helper()

	return a.post(t, route.SettingsProfile, url.Values{"name": {name}, "email": {email}})
}

func startAppAsVerifiedAda(t *testing.T) *app {
	t.Helper()

	running := startApp(t)
	testsupport.Must(running.factory().User().WithName("Ada Lovelace").WithEmail(adaEmail).Create(t.Context()))(t)
	running.loginAs(t, adaEmail)

	return running
}

func assertAdaIsStillVerified(t *testing.T, running *app) {
	t.Helper()

	assert.Equal(t, http.StatusOK, running.get(t, route.Dashboard).status)
}

func profileFields(document *goquery.Document) map[string]string {
	fields := map[string]string{}

	document.Find(profileFormPattern + " input").Each(func(_ int, input *goquery.Selection) {
		fields[input.AttrOr("name", "")] = input.AttrOr("value", "")
	})

	return fields
}

func TestTheProfilePageShowsTheUsersNameAndEmail(t *testing.T) {
	t.Parallel()

	document := startAppAsVerifiedAda(t).page(t, route.SettingsProfile)

	assert.Equal(t, map[string]string{"name": "Ada Lovelace", "email": adaEmail}, profileFields(document))
	assert.Equal(t, 1, document.Find(profileFormPattern+" button[type=submit]").Length())
}

func TestUpdatingTheNamePersistsAndKeepsTheUserVerified(t *testing.T) {
	t.Parallel()

	running := startAppAsVerifiedAda(t)

	updated := running.updateProfile(t, "Ada King", adaEmail)

	require.Equal(t, http.StatusSeeOther, updated.status)
	assert.Equal(t, route.SettingsProfile, updated.header.Get("Location"))
	page := running.page(t, route.SettingsProfile)
	assert.Equal(t, profileUpdated, page.Find(`main [role="status"]`).Text())
	assert.Equal(t, map[string]string{"name": "Ada King", "email": adaEmail}, profileFields(page))
	assert.Equal(t, "Ada King", page.Find("#user-menu-name").Text())
	assertAdaIsStillVerified(t, running)
	assert.Empty(t, running.verificationMailsTo(t, adaEmail))
}

func TestChangingTheEmailMarksTheUserUnverifiedAndMailsTheNewAddress(t *testing.T) {
	t.Parallel()

	running := startAppAsVerifiedAda(t)

	updated := running.updateProfile(t, "Ada Lovelace", adasNewEmail)

	require.Equal(t, http.StatusSeeOther, updated.status)
	assert.Equal(t, route.SettingsProfile, updated.header.Get("Location"))
	page := running.page(t, route.SettingsProfile)
	assert.Equal(t, profileEmailMoved, page.Find(`main [role="status"]`).Text())
	assert.Equal(t, adasNewEmail, profileFields(page)["email"])
	assertSentToTheVerificationNotice(t, running)
	assert.Len(t, running.verificationMailsTo(t, adasNewEmail), 1)
	assert.Empty(t, running.verificationMailsTo(t, adaEmail))
}

func TestTheLinkMailedToTheNewEmailVerifiesIt(t *testing.T) {
	t.Parallel()

	running := startAppAsVerifiedAda(t)
	require.Equal(t, http.StatusSeeOther, running.updateProfile(t, "Ada Lovelace", adasNewEmail).status)

	verified := running.get(t, running.latestVerificationLinkTo(t, adasNewEmail).RequestURI())

	require.Equal(t, http.StatusSeeOther, verified.status)
	assertAdaIsStillVerified(t, running)
}

func TestAnUnverifiedUserCanChangeTheirEmailAndIsMailedANewLink(t *testing.T) {
	t.Parallel()

	running := startApp(t)
	running.createUnverifiedAda(t)
	running.loginAs(t, adaEmail)

	updated := running.updateProfile(t, "Ada Lovelace", adasNewEmail)

	require.Equal(t, http.StatusSeeOther, updated.status)
	assert.Equal(t, http.StatusOK, running.get(t, route.SettingsProfile).status)
	assert.Len(t, running.verificationMailsTo(t, adasNewEmail), 1)
}

func TestAnEmailAnotherUserHasTakenReRendersWithTheErrorAndChangesNothing(t *testing.T) {
	t.Parallel()

	running := startAppAsVerifiedAda(t)
	testsupport.Must(running.factory().User().WithEmail(graceEmail).Create(t.Context()))(t)

	refused := running.updateProfile(t, "Ada King", "GRACE@example.com")

	assert.Equal(t, http.StatusUnprocessableEntity, refused.status)
	document := refused.document(t)
	assert.Equal(t, emailAlreadyTaken, document.Find("#email-error").Text())
	assert.Equal(t, map[string]string{"name": "Ada King", "email": "GRACE@example.com"}, profileFields(document))
	assert.Equal(t, map[string]string{"name": "Ada Lovelace", "email": adaEmail},
		profileFields(running.page(t, route.SettingsProfile)))
	assertAdaIsStillVerified(t, running)
	assert.Empty(t, running.verificationMailsTo(t, "GRACE@example.com"))
}

func TestAnInvalidProfileReRendersWithTheErrorsAndChangesNothing(t *testing.T) {
	t.Parallel()

	running := startAppAsVerifiedAda(t)

	refused := running.updateProfile(t, " ", "not-an-email")

	assert.Equal(t, http.StatusUnprocessableEntity, refused.status)
	document := refused.document(t)
	assert.Equal(t, "Enter your name.", document.Find("#name-error").Text())
	assert.Equal(t, "Enter a valid email address.", document.Find("#email-error").Text())
	assert.Equal(t, map[string]string{"name": "Ada Lovelace", "email": adaEmail},
		profileFields(running.page(t, route.SettingsProfile)))
	assert.Empty(t, running.verificationMailsTo(t, "not-an-email"))
}

func TestAGuestRequestingTheProfileSettingsIsSentToLogin(t *testing.T) {
	t.Parallel()

	running := startApp(t)

	for name, fetched := range map[string]response{
		"page": running.get(t, route.SettingsProfile),
		"form": running.updateProfile(t, "Ada Lovelace", adaEmail),
	} {
		assert.Equal(t, http.StatusSeeOther, fetched.status, name)
		assert.Equal(t, route.Login, fetched.header.Get("Location"), name)
	}
}
