package totp_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/adapter/aesgcm"
	"github.com/DannyFestor/go-template-html/internal/adapter/totp"
)

func newSetupTokens(t *testing.T, keyFill byte) totp.SetupTokens {
	t.Helper()

	encrypter, err := aesgcm.NewEncrypter(bytes.Repeat([]byte{keyFill}, 32))
	require.NoError(t, err)

	return totp.NewSetupTokens(encrypter)
}

func TestASealedSecretComesBackFromItsToken(t *testing.T) {
	t.Parallel()

	tokens := newSetupTokens(t, 1)

	opened, err := tokens.Open(tokens.Seal(seed()))

	require.NoError(t, err)
	assert.Equal(t, seed(), opened)
}

func TestATokenHoldsNoRawSecretAndIsSafeInAFormField(t *testing.T) {
	t.Parallel()

	token := newSetupTokens(t, 1).Seal(seed())

	assert.Regexp(t, `^[A-Za-z0-9_-]+$`, token)
	assert.NotContains(t, token, string(seed()))
}

func TestATokenSealedOnAnotherKeyIsRefused(t *testing.T) {
	t.Parallel()

	token := newSetupTokens(t, 1).Seal(seed())

	_, err := newSetupTokens(t, 2).Open(token)

	require.ErrorIs(t, err, totp.ErrInvalidSetupToken)
}

func TestATamperedOrMalformedTokenIsRefused(t *testing.T) {
	t.Parallel()

	tokens := newSetupTokens(t, 1)
	sealed := tokens.Seal(seed())

	for _, token := range []string{"", "not base64 !", sealed[:len(sealed)-2], sealed + "AA"} {
		_, err := tokens.Open(token)

		require.ErrorIs(t, err, totp.ErrInvalidSetupToken, "token %q", token)
	}
}
