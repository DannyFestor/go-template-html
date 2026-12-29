package totp

import (
	"encoding/base64"
	"errors"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

var ErrInvalidSetupToken = errors.New("the setup token is malformed, tampered with or sealed under another key")

type encrypter interface {
	Encrypt(plaintext []byte) []byte
	Decrypt(ciphertext []byte) ([]byte, error)
}

type SetupTokens struct {
	encrypter encrypter
}

func NewSetupTokens(encrypter encrypter) SetupTokens {
	return SetupTokens{encrypter: encrypter}
}

func (t SetupTokens) Seal(secret domain.TwoFactorSecret) string {
	return base64.RawURLEncoding.EncodeToString(t.encrypter.Encrypt(secret))
}

func (t SetupTokens) Open(token string) (domain.TwoFactorSecret, error) {
	sealed, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, ErrInvalidSetupToken
	}

	secret, err := t.encrypter.Decrypt(sealed)
	if err != nil {
		return nil, ErrInvalidSetupToken
	}

	return secret, nil
}
