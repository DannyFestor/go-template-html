package auth

import "github.com/DannyFestor/go-template-html/internal/domain"

//go:generate go tool mockgen -source=two_factor_secret_generator.go -destination=mock_two_factor_secret_generator_test.go -package=auth -mock_names=twoFactorSecretGenerator=MockTwoFactorSecretGenerator

type twoFactorSecretGenerator interface {
	NewSecret() domain.TwoFactorSecret
}
