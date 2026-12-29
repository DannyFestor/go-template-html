package request

import (
	"net/url"

	"github.com/DannyFestor/go-template-html/internal/validate"
)

type PasswordUpdate struct {
	CurrentPassword      string
	Password             string
	PasswordConfirmation string
}

func ParsePasswordUpdate(form url.Values) PasswordUpdate {
	return PasswordUpdate{
		CurrentPassword:      SecretField(form, FieldCurrentPassword),
		Password:             SecretField(form, FieldPassword),
		PasswordConfirmation: SecretField(form, FieldPasswordConfirmation),
	}
}

func (p PasswordUpdate) Validate() validate.Errors {
	errors := validate.Errors{}

	errors.Check(p.CurrentPassword != "", FieldCurrentPassword, "Enter your current password.")
	checkNewPassword(errors, p.Password, p.PasswordConfirmation)

	return errors
}
