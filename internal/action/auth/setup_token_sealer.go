package auth

import "github.com/DannyFestor/go-template-html/internal/domain"

//go:generate go tool mockgen -source=setup_token_sealer.go -destination=mock_setup_token_sealer_test.go -package=auth -mock_names=setupTokenSealer=MockSetupTokenSealer

type setupTokenSealer interface {
	Seal(secret domain.TwoFactorSecret) string
}
