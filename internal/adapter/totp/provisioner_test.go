package totp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/DannyFestor/go-template-html/internal/adapter/totp"
)

func TestNewSecretHas160RandomBits(t *testing.T) {
	t.Parallel()

	provisioner := totp.Provisioner{}
	first, second := provisioner.NewSecret(), provisioner.NewSecret()

	assert.Len(t, first, 20)
	assert.NotEqual(t, first, second)
}

func TestURIEncodesTheSecretInBase32ForAuthenticatorApps(t *testing.T) {
	t.Parallel()

	uri := totp.Provisioner{}.URI("Acme Shop & Co", "alice@example.com", seed())

	assert.Equal(t,
		"otpauth://totp/Acme%20Shop%20&%20Co:alice@example.com"+
			"?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Acme%20Shop%20%26%20Co",
		uri,
	)
}

func TestSetupKeyIsTheUnpaddedBase32SecretToTypeIntoAnAuthenticatorApp(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", totp.Provisioner{}.SetupKey(seed()))
}
