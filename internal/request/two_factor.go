package request

import (
	"net/url"
	"strings"

	"github.com/DannyFestor/go-template-html/internal/validate"
)

const twoFactorCodeDigits = 6

type ConfirmTwoFactor struct {
	Token string
	Code  string
}

func ParseConfirmTwoFactor(form url.Values) ConfirmTwoFactor {
	return ConfirmTwoFactor{
		Token: Field(form, FieldToken),
		Code:  strings.ReplaceAll(Field(form, FieldCode), " ", ""),
	}
}

func (c ConfirmTwoFactor) Validate() validate.Errors {
	errors := validate.Errors{}

	errors.Check(validate.Digits(c.Code, twoFactorCodeDigits), FieldCode,
		"Enter the 6-digit code from your authenticator app.")

	return errors
}
