package auth_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
)

const (
	appIssuer       = "Acme"
	provisioningURI = "otpauth://totp/Acme:ada@example.com?secret=KEY"
	setupKey        = "KEY"
	qrDataURI       = "data:image/png;base64,QR"
	setupToken      = "sealed-secret"
)

var errEncoding = errors.New("cannot encode")

type presentSetupDoubles struct {
	tokens  *auth.MockSetupTokenOpener
	encoder *auth.MockTwoFactorSetupEncoder
	qr      *auth.MockQREncoder
}

func newPresentSetupDoubles(t *testing.T) presentSetupDoubles {
	t.Helper()

	return presentSetupDoubles{
		tokens:  auth.NewMockSetupTokenOpener(gomock.NewController(t)),
		encoder: auth.NewMockTwoFactorSetupEncoder(gomock.NewController(t)),
		qr:      auth.NewMockQREncoder(gomock.NewController(t)),
	}
}

func (d presentSetupDoubles) present() *auth.PresentTwoFactorSetup {
	return auth.NewPresentTwoFactorSetup(appIssuer, d.tokens, d.encoder, d.qr)
}

func adaViewsTheSetup(token string) auth.PresentTwoFactorSetupIn {
	return auth.PresentTwoFactorSetupIn{Account: "ada@example.com", Token: token}
}

func TestPresentTwoFactorSetupShowsTheSecretOfTheTokenAsQRCodeAndSetupKey(t *testing.T) {
	t.Parallel()

	doubles := newPresentSetupDoubles(t)
	doubles.tokens.EXPECT().Open(setupToken).Return(pendingSecret(), nil)
	doubles.encoder.EXPECT().URI(appIssuer, "ada@example.com", pendingSecret()).Return(provisioningURI)
	doubles.encoder.EXPECT().SetupKey(pendingSecret()).Return(setupKey)
	doubles.qr.EXPECT().DataURI(provisioningURI).Return(qrDataURI, nil)

	out, err := doubles.present().Run(t.Context(), adaViewsTheSetup(setupToken))

	require.NoError(t, err)
	assert.Equal(t, auth.PresentTwoFactorSetupOut{Token: setupToken, SetupKey: setupKey, QRCode: qrDataURI}, out)
}

func TestPresentTwoFactorSetupRefusesATokenThatHoldsNoSecret(t *testing.T) {
	t.Parallel()

	doubles := newPresentSetupDoubles(t)
	doubles.tokens.EXPECT().Open(tamperedToken).Return(nil, errOpeningToken)

	_, err := doubles.present().Run(t.Context(), adaViewsTheSetup(tamperedToken))

	require.ErrorIs(t, err, auth.ErrInvalidSetupToken)
}

func TestPresentTwoFactorSetupFailsWhenTheQRCodeCannotBeDrawn(t *testing.T) {
	t.Parallel()

	doubles := newPresentSetupDoubles(t)
	doubles.tokens.EXPECT().Open(setupToken).Return(pendingSecret(), nil)
	doubles.encoder.EXPECT().URI(gomock.Any(), gomock.Any(), gomock.Any()).Return(provisioningURI)
	doubles.qr.EXPECT().DataURI(provisioningURI).Return("", errEncoding)

	_, err := doubles.present().Run(t.Context(), adaViewsTheSetup(setupToken))

	require.ErrorIs(t, err, errEncoding)
}
