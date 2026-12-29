package auth

import "context"

//go:generate go tool mockgen -source=two_factor_credential_spender.go -destination=mock_two_factor_credential_spender_test.go -package=auth -mock_names=twoFactorCredentialSpender=MockTwoFactorCredentialSpender
type twoFactorCredentialSpender interface {
	Run(ctx context.Context, in SpendTwoFactorCredentialIn) (SpendTwoFactorCredentialOut, error)
}
