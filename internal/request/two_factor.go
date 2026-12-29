package request

import (
	"net/url"
	"strings"

	"github.com/DannyFestor/go-template-html/internal/validate"
)

const (
	twoFactorCodeDigits       = 6
	enterTheAuthenticatorCode = "Enter the 6-digit code from your authenticator app."
)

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

	errors.Check(validate.Digits(c.Code, twoFactorCodeDigits), FieldCode, enterTheAuthenticatorCode)

	return errors
}

type TwoFactorChallenge struct {
	Code         string
	RecoveryCode string
	Recovery     bool
}

func ParseTwoFactorChallenge(form url.Values) TwoFactorChallenge {
	return TwoFactorChallenge{
		Code:         strings.ReplaceAll(Field(form, FieldCode), " ", ""),
		RecoveryCode: strings.ToUpper(Field(form, FieldRecoveryCode)),
		Recovery:     form.Has(FieldRecoveryCode),
	}
}

func (c TwoFactorChallenge) Validate() validate.Errors {
	errors := validate.Errors{}

	if c.Recovery {
		errors.Check(validate.NotBlank(c.RecoveryCode), FieldRecoveryCode, "Enter one of your recovery codes.")

		return errors
	}

	errors.Check(validate.Digits(c.Code, twoFactorCodeDigits), FieldCode, enterTheAuthenticatorCode)

	return errors
}
