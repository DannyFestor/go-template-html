package totp

import (
	"crypto/rand"
	"encoding/base32"
	"net/url"
	"strings"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

const rfc4226RecommendedSecretBytes = 20

type Provisioner struct{}

func (Provisioner) NewSecret() domain.TwoFactorSecret {
	secret := make(domain.TwoFactorSecret, rfc4226RecommendedSecretBytes)
	_, _ = rand.Read(secret)

	return secret
}

func (p Provisioner) URI(issuer, account string, secret domain.TwoFactorSecret) string {
	return "otpauth://totp/" + url.PathEscape(issuer+":"+account) +
		"?secret=" + p.SetupKey(secret) +
		"&issuer=" + escapeForAppsReadingPlusLiterally(issuer)
}

func (Provisioner) SetupKey(secret domain.TwoFactorSecret) string {
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret)
}

func escapeForAppsReadingPlusLiterally(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}
