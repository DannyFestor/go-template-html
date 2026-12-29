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

func TestParseTwoFactorChallengeReadsTheAuthenticatorCodeWithoutSpaces(t *testing.T) {
	t.Parallel()

	assert.Equal(t,
		request.TwoFactorChallenge{Code: "123456", RecoveryCode: "", Recovery: false},
		request.ParseTwoFactorChallenge(url.Values{"code": {" 123 456 "}}),
	)
}

func TestParseTwoFactorChallengeReadsARecoveryCodeInCapitals(t *testing.T) {
	t.Parallel()

	assert.Equal(t,
		request.TwoFactorChallenge{Code: "", RecoveryCode: "ABCDEFGHJK-LMNPQRSTUV", Recovery: true},
		request.ParseTwoFactorChallenge(url.Values{"recovery_code": {" abcdefghjk-lmnpqrstuv "}}),
	)
}

func TestAChallengeWithASixDigitCodeHasNoErrors(t *testing.T) {
	t.Parallel()

	assert.Empty(t, request.TwoFactorChallenge{Code: "123456", RecoveryCode: "", Recovery: false}.Validate())
}

func TestAChallengeWithoutASixDigitCodeNamesTheCodeField(t *testing.T) {
	t.Parallel()

	for _, code := range []string{"", "12345", "1234567", "12345a"} {
		assert.Equal(t,
			validate.Errors{"code": "Enter the 6-digit code from your authenticator app."},
			request.TwoFactorChallenge{Code: code, RecoveryCode: "", Recovery: false}.Validate(),
			"code %q", code,
		)
	}
}

func TestAChallengeWithARecoveryCodeNeedsOnlyThatCode(t *testing.T) {
	t.Parallel()

	assert.Empty(
		t,
		request.TwoFactorChallenge{Code: "", RecoveryCode: "ABCDEFGHJK-LMNPQRSTUV", Recovery: true}.Validate(),
	)
}

func TestAChallengeWithABlankRecoveryCodeNamesTheRecoveryField(t *testing.T) {
	t.Parallel()

	assert.Equal(t,
		validate.Errors{"recovery_code": "Enter one of your recovery codes."},
		request.TwoFactorChallenge{Code: "", RecoveryCode: "", Recovery: true}.Validate(),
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
