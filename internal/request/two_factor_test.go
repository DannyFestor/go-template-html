package request_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/DannyFestor/go-template-html/internal/request"
	"github.com/DannyFestor/go-template-html/internal/validate"
)

func TestParseConfirmTwoFactorDropsTheSpacesAuthenticatorAppsPutInACode(t *testing.T) {
	t.Parallel()

	assert.Equal(t,
		request.ConfirmTwoFactor{Token: "sealed", Code: "123456"},
		request.ParseConfirmTwoFactor(url.Values{"token": {" sealed "}, "code": {" 123 456 "}}),
	)
}

func TestAConfirmationWithASixDigitCodeHasNoErrors(t *testing.T) {
	t.Parallel()

	assert.Empty(t, request.ConfirmTwoFactor{Token: "sealed", Code: "123456"}.Validate())
}

func TestAConfirmationWithoutASixDigitCodeNamesTheField(t *testing.T) {
	t.Parallel()

	for _, code := range []string{"", "12345", "1234567", "12345a"} {
		assert.Equal(t,
			validate.Errors{"code": "Enter the 6-digit code from your authenticator app."},
			request.ConfirmTwoFactor{Token: "sealed", Code: code}.Validate(),
			"code %q", code,
		)
	}
}
