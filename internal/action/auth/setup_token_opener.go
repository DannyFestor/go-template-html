package auth

import "github.com/DannyFestor/go-template-html/internal/domain"

//go:generate go tool mockgen -source=setup_token_opener.go -destination=mock_setup_token_opener_test.go -package=auth -mock_names=setupTokenOpener=MockSetupTokenOpener

type setupTokenOpener interface {
	Open(token string) (domain.TwoFactorSecret, error)
}
