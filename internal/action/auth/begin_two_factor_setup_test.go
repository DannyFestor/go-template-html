package auth_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
)

var errSecretsDown = errors.New("secrets store down")

func pendingSecret() domain.TwoFactorSecret {
	return domain.TwoFactorSecret("12345678901234567890")
}

type beginSetupDoubles struct {
	secrets   *auth.MockTwoFactorSecretFinder
	generator *auth.MockTwoFactorSecretGenerator
	tokens    *auth.MockSetupTokenSealer
	presenter *auth.MockTwoFactorSetupPresenter
}

func newBeginSetupDoubles(t *testing.T) beginSetupDoubles {
	t.Helper()

	return beginSetupDoubles{
		secrets:   auth.NewMockTwoFactorSecretFinder(gomock.NewController(t)),
		generator: auth.NewMockTwoFactorSecretGenerator(gomock.NewController(t)),
		tokens:    auth.NewMockSetupTokenSealer(gomock.NewController(t)),
		presenter: auth.NewMockTwoFactorSetupPresenter(gomock.NewController(t)),
	}
}

func (d beginSetupDoubles) begin() *auth.BeginTwoFactorSetup {
	return auth.NewBeginTwoFactorSetup(d.secrets, d.generator, d.tokens, d.presenter)
}

func TestBeginTwoFactorSetupPresentsAFreshSecretSealedIntoAToken(t *testing.T) {
	t.Parallel()

	doubles := newBeginSetupDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(nil, false, nil)
	doubles.generator.EXPECT().NewSecret().Return(pendingSecret())
	doubles.tokens.EXPECT().Seal(pendingSecret()).Return(setupToken)
	doubles.presenter.EXPECT().
		Run(gomock.Any(), auth.PresentTwoFactorSetupIn{Account: "ada@example.com", Token: setupToken}).
		Return(auth.PresentTwoFactorSetupOut{Token: setupToken, SetupKey: setupKey, QRCode: qrDataURI}, nil)

	out, err := doubles.begin().Run(t.Context(), auth.BeginTwoFactorSetupIn{User: storedAda()})

	require.NoError(t, err)
	assert.Equal(t, auth.BeginTwoFactorSetupOut{Token: setupToken, SetupKey: setupKey, QRCode: qrDataURI}, out)
}

func TestBeginTwoFactorSetupRefusesAUserWhoseTwoFactorAuthenticationIsOn(t *testing.T) {
	t.Parallel()

	doubles := newBeginSetupDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(pendingSecret(), true, nil)

	_, err := doubles.begin().Run(t.Context(), auth.BeginTwoFactorSetupIn{User: storedAda()})

	require.ErrorIs(t, err, auth.ErrTwoFactorAlreadyEnabled)
}

func TestBeginTwoFactorSetupFailsWhenTheSecretCannotBeLookedUp(t *testing.T) {
	t.Parallel()

	doubles := newBeginSetupDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil, false, errSecretsDown)

	_, err := doubles.begin().Run(t.Context(), auth.BeginTwoFactorSetupIn{User: storedAda()})

	require.ErrorIs(t, err, errSecretsDown)
}

func TestBeginTwoFactorSetupFailsWhenTheSetupCannotBePresented(t *testing.T) {
	t.Parallel()

	doubles := newBeginSetupDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil, false, nil)
	doubles.generator.EXPECT().NewSecret().Return(pendingSecret())
	doubles.tokens.EXPECT().Seal(gomock.Any()).Return(setupToken)
	doubles.presenter.EXPECT().
		Run(gomock.Any(), gomock.Any()).
		Return(auth.PresentTwoFactorSetupOut{Token: "", SetupKey: "", QRCode: ""}, errEncoding)

	_, err := doubles.begin().Run(t.Context(), auth.BeginTwoFactorSetupIn{User: storedAda()})

	require.ErrorIs(t, err, errEncoding)
}
