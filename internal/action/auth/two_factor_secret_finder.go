package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=two_factor_secret_finder.go -destination=mock_two_factor_secret_finder_test.go -package=auth -mock_names=twoFactorSecretFinder=MockTwoFactorSecretFinder

type twoFactorSecretFinder interface {
	Find(ctx context.Context, userID domain.UserID) (domain.TwoFactorSecret, bool, error)
}
