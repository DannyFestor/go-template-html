package auth

import "context"

//go:generate go tool mockgen -source=two_factor_enabler.go -destination=mock_two_factor_enabler_test.go -package=auth -mock_names=twoFactorEnabler=MockTwoFactorEnabler

type twoFactorEnabler interface {
	Run(ctx context.Context, in EnableTwoFactorIn) (EnableTwoFactorOut, error)
}
