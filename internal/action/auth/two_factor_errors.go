package auth

import "errors"

var (
	ErrTwoFactorAlreadyEnabled = errors.New("two-factor authentication is already enabled")
	ErrTwoFactorNotEnabled     = errors.New("two-factor authentication is not enabled")
	ErrInvalidTwoFactorCode    = errors.New("the two-factor code is not valid")
	ErrInvalidSetupToken       = errors.New("the setup token does not hold a secret")
)
