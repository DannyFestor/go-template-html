package auth_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
)

const (
	typedCode     = "123456"
	matchedStep   = domain.TimeStep(37037037)
	sealedByUs    = "sealed-secret"
	tamperedToken = "tampered"
)

var (
	errOpeningToken = errors.New("cannot open")
	errSavingSecret = errors.New("cannot save")
)

type confirmDoubles struct {
	secrets *auth.MockTwoFactorSecretFinder
	tokens  *auth.MockSetupTokenOpener
	matcher *auth.MockTwoFactorCodeMatcher
	enabler *auth.MockTwoFactorEnabler
}

func newConfirmDoubles(t *testing.T) confirmDoubles {
	t.Helper()

	return confirmDoubles{
		secrets: auth.NewMockTwoFactorSecretFinder(gomock.NewController(t)),
		tokens:  auth.NewMockSetupTokenOpener(gomock.NewController(t)),
		matcher: auth.NewMockTwoFactorCodeMatcher(gomock.NewController(t)),
		enabler: auth.NewMockTwoFactorEnabler(gomock.NewController(t)),
	}
}

func (d confirmDoubles) confirm() *auth.ConfirmTwoFactor {
	return auth.NewConfirmTwoFactor(d.secrets, d.tokens, d.matcher, d.enabler)
}

func (d confirmDoubles) expectNotEnabledYet() {
	d.secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(nil, false, nil)
}

func adaConfirmsTwoFactor(token string) auth.ConfirmTwoFactorIn {
	return auth.ConfirmTwoFactorIn{UserID: storedAda().ID, Token: token, Code: typedCode}
}

func TestConfirmTwoFactorEnablesItWithTheSecretOfTheTokenAndTheStepOfTheCode(t *testing.T) {
	t.Parallel()

	doubles := newConfirmDoubles(t)
	doubles.expectNotEnabledYet()
	doubles.tokens.EXPECT().Open(sealedByUs).Return(pendingSecret(), nil)
	doubles.matcher.EXPECT().Match(pendingSecret(), typedCode).Return(matchedStep, true)
	doubles.enabler.EXPECT().
		Run(gomock.Any(), auth.EnableTwoFactorIn{UserID: storedAda().ID, Secret: pendingSecret(), Step: matchedStep}).
		Return(auth.EnableTwoFactorOut{}, nil)

	_, err := doubles.confirm().Run(t.Context(), adaConfirmsTwoFactor(sealedByUs))

	require.NoError(t, err)
}

func TestConfirmTwoFactorRefusesACodeThatDoesNotMatchTheSecretAndEnablesNothing(t *testing.T) {
	t.Parallel()

	doubles := newConfirmDoubles(t)
	doubles.expectNotEnabledYet()
	doubles.tokens.EXPECT().Open(sealedByUs).Return(pendingSecret(), nil)
	doubles.matcher.EXPECT().Match(pendingSecret(), typedCode).Return(domain.TimeStep(0), false)

	_, err := doubles.confirm().Run(t.Context(), adaConfirmsTwoFactor(sealedByUs))

	require.ErrorIs(t, err, auth.ErrInvalidTwoFactorCode)
}

func TestConfirmTwoFactorRefusesATokenThatHoldsNoSecret(t *testing.T) {
	t.Parallel()

	doubles := newConfirmDoubles(t)
	doubles.expectNotEnabledYet()
	doubles.tokens.EXPECT().Open(tamperedToken).Return(nil, errOpeningToken)

	_, err := doubles.confirm().Run(t.Context(), adaConfirmsTwoFactor(tamperedToken))

	require.ErrorIs(t, err, auth.ErrInvalidSetupToken)
}

func TestConfirmTwoFactorRefusesAUserWhoseTwoFactorAuthenticationIsOnAlready(t *testing.T) {
	t.Parallel()

	doubles := newConfirmDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(pendingSecret(), true, nil)

	_, err := doubles.confirm().Run(t.Context(), adaConfirmsTwoFactor(sealedByUs))

	require.ErrorIs(t, err, auth.ErrTwoFactorAlreadyEnabled)
}

func TestConfirmTwoFactorFailsWhenTheSecretCannotBeLookedUp(t *testing.T) {
	t.Parallel()

	doubles := newConfirmDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil, false, errSecretsDown)

	_, err := doubles.confirm().Run(t.Context(), adaConfirmsTwoFactor(sealedByUs))

	require.ErrorIs(t, err, errSecretsDown)
}

func TestConfirmTwoFactorFailsWhenEnablingFails(t *testing.T) {
	t.Parallel()

	doubles := newConfirmDoubles(t)
	doubles.expectNotEnabledYet()
	doubles.tokens.EXPECT().Open(sealedByUs).Return(pendingSecret(), nil)
	doubles.matcher.EXPECT().Match(gomock.Any(), gomock.Any()).Return(matchedStep, true)
	doubles.enabler.EXPECT().Run(gomock.Any(), gomock.Any()).Return(auth.EnableTwoFactorOut{}, errSavingSecret)

	_, err := doubles.confirm().Run(t.Context(), adaConfirmsTwoFactor(sealedByUs))

	require.ErrorIs(t, err, errSavingSecret)
}
