package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=two_factor_secret_saver.go -destination=mock_two_factor_secret_saver_test.go -package=auth -mock_names=twoFactorSecretSaver=MockTwoFactorSecretSaver

type twoFactorSecretSaver interface {
	Save(ctx context.Context, userID domain.UserID, secret domain.TwoFactorSecret) error
}
