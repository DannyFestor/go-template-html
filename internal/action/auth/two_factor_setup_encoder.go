package auth

import "github.com/DannyFestor/go-template-html/internal/domain"

//go:generate go tool mockgen -source=two_factor_setup_encoder.go -destination=mock_two_factor_setup_encoder_test.go -package=auth -mock_names=twoFactorSetupEncoder=MockTwoFactorSetupEncoder

type twoFactorSetupEncoder interface {
	URI(issuer, account string, secret domain.TwoFactorSecret) string
	SetupKey(secret domain.TwoFactorSecret) string
}
