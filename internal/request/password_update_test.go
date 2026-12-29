package request_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/DannyFestor/go-template-html/internal/request"
	"github.com/DannyFestor/go-template-html/internal/validate"
)

func passwordUpdateForm() url.Values {
	return url.Values{
		"current_password":      {" current password "},
		"password":              {" new password "},
		"password_confirmation": {" new password "},
	}
}

func TestParsePasswordUpdateNeverTrimsAPassword(t *testing.T) {
	t.Parallel()

	assert.Equal(t, request.PasswordUpdate{
		CurrentPassword:      " current password ",
		Password:             " new password ",
		PasswordConfirmation: " new password ",
	}, request.ParsePasswordUpdate(passwordUpdateForm()))
}

func TestAValidPasswordUpdateHasNoErrors(t *testing.T) {
	t.Parallel()

	assert.Empty(t, request.ParsePasswordUpdate(passwordUpdateForm()).Validate())
}

func TestAPasswordUpdateWithoutTheCurrentPasswordNamesTheField(t *testing.T) {
	t.Parallel()

	form := passwordUpdateForm()
	form.Del("current_password")

	invalid := request.ParsePasswordUpdate(form).Validate()

	assert.Len(t, invalid, 1)
	assert.Equal(t, "Enter your current password.", invalid["current_password"])
}

func TestAPasswordUpdateWithANewPasswordUnderEightCharactersIsInvalid(t *testing.T) {
	t.Parallel()

	form := passwordUpdateForm()
	form.Set("password", "1234567")
	form.Set("password_confirmation", "1234567")

	assert.Equal(t, validate.Errors{"password": "The password must be at least 8 characters."},
		request.ParsePasswordUpdate(form).Validate())
}

func TestAPasswordUpdateWhoseConfirmationDiffersIsInvalid(t *testing.T) {
	t.Parallel()

	form := passwordUpdateForm()
	form.Set("password_confirmation", "another password")

	assert.Equal(t, validate.Errors{"password_confirmation": "The passwords do not match."},
		request.ParsePasswordUpdate(form).Validate())
}
