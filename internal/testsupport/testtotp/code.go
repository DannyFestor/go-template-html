package testtotp

import (
	"encoding/base32"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/adapter/totp"
	"github.com/DannyFestor/go-template-html/internal/domain"
)

const (
	period     = 30 * time.Second
	codeFormat = "%06d"
	codeSpace  = 1_000_000
)

func SecretOf(t *testing.T, setupKey string) domain.TwoFactorSecret {
	t.Helper()

	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(setupKey)
	require.NoError(t, err)

	return domain.TwoFactorSecret(secret)
}

func CodeNow(secret domain.TwoFactorSecret) string {
	return totp.Code(secret, time.Now())
}

func CodeNotAcceptedNow(secret domain.TwoFactorSecret) string {
	now := time.Now()
	accepted := map[string]bool{
		totp.Code(secret, now.Add(-period)): true,
		totp.Code(secret, now):              true,
		totp.Code(secret, now.Add(period)):  true,
	}

	for candidate := range codeSpace {
		code := fmt.Sprintf(codeFormat, candidate)
		if !accepted[code] {
			return code
		}
	}

	return ""
}
