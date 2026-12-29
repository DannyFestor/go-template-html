package auth

import "errors"

var (
	ErrTwoFactorAlreadyEnabled = errors.New("two-factor authentication is already enabled")
	ErrTwoFactorNotEnabled     = errors.New("two-factor authentication is not enabled")
	ErrInvalidTwoFactorCode    = errors.New("the code does not match the secret being set up")
	ErrInvalidSetupToken       = errors.New("the setup token does not hold a secret")
)
