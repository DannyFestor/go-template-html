package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=two_factor_secret_deleter.go -destination=mock_two_factor_secret_deleter_test.go -package=auth -mock_names=twoFactorSecretDeleter=MockTwoFactorSecretDeleter

type twoFactorSecretDeleter interface {
	Delete(ctx context.Context, userID domain.UserID) error
}
