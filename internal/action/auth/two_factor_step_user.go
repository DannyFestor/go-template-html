package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=two_factor_step_user.go -destination=mock_two_factor_step_user_test.go -package=auth -mock_names=twoFactorStepUser=MockTwoFactorStepUser

type twoFactorStepUser interface {
	UseStep(ctx context.Context, userID domain.UserID, step domain.TimeStep) (bool, error)
}
