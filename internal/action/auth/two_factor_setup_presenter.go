package auth

import "context"

//go:generate go tool mockgen -source=two_factor_setup_presenter.go -destination=mock_two_factor_setup_presenter_test.go -package=auth -mock_names=twoFactorSetupPresenter=MockTwoFactorSetupPresenter

type twoFactorSetupPresenter interface {
	Run(ctx context.Context, in PresentTwoFactorSetupIn) (PresentTwoFactorSetupOut, error)
}
