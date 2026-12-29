package auth_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
)

type challengeDoubles struct {
	spender  *auth.MockTwoFactorCredentialSpender
	users    *auth.MockUserFinder
	remember *auth.MockDeviceRememberer
}

func newChallengeDoubles(t *testing.T) challengeDoubles {
	t.Helper()

	return challengeDoubles{
		spender:  auth.NewMockTwoFactorCredentialSpender(gomock.NewController(t)),
		users:    auth.NewMockUserFinder(gomock.NewController(t)),
		remember: auth.NewMockDeviceRememberer(gomock.NewController(t)),
	}
}

func (d challengeDoubles) challenge(t *testing.T) *auth.ChallengeTwoFactor {
	t.Helper()

	transactor := auth.NewMockTransactor(gomock.NewController(t))
	transactor.EXPECT().
		WithinTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).
		AnyTimes()

	return auth.NewChallengeTwoFactor(transactor, d.spender, d.users, d.remember)
}

func (d challengeDoubles) adaSpendsTheCode() {
	d.spender.EXPECT().
		Run(gomock.Any(), auth.SpendTwoFactorCredentialIn{UserID: storedAda().ID, Code: typedCode, RecoveryCode: ""}).
		Return(auth.SpendTwoFactorCredentialOut{}, nil)
}

func (d challengeDoubles) adaIsFound() {
	d.users.EXPECT().Find(gomock.Any(), storedAda().ID).Return(storedAda(), true, nil)
}

func adaChallengedWithTheCode(remember bool) auth.ChallengeTwoFactorIn {
	return auth.ChallengeTwoFactorIn{UserID: storedAda().ID, Code: typedCode, RecoveryCode: "", Remember: remember}
}

func TestChallengeTwoFactorReturnsTheUserOnceTheCredentialIsSpent(t *testing.T) {
	t.Parallel()

	doubles := newChallengeDoubles(t)
	doubles.adaSpendsTheCode()
	doubles.adaIsFound()

	challenged, err := doubles.challenge(t).Run(t.Context(), adaChallengedWithTheCode(false))

	require.NoError(t, err)
	assert.Equal(t, storedAda(), challenged.User)
	assert.Zero(t, challenged.RememberToken)
}

func TestChallengeTwoFactorPassesARecoveryCodeOn(t *testing.T) {
	t.Parallel()

	doubles := newChallengeDoubles(t)
	doubles.spender.EXPECT().
		Run(
			gomock.Any(),
			auth.SpendTwoFactorCredentialIn{UserID: storedAda().ID, Code: "", RecoveryCode: string(recoveryCodeOfAda)},
		).
		Return(auth.SpendTwoFactorCredentialOut{}, nil)
	doubles.adaIsFound()

	challenge := auth.ChallengeTwoFactorIn{
		UserID:       storedAda().ID,
		Code:         "",
		RecoveryCode: string(recoveryCodeOfAda),
		Remember:     false,
	}

	_, err := doubles.challenge(t).Run(t.Context(), challenge)

	require.NoError(t, err)
}

func TestChallengeTwoFactorRemembersTheDeviceWhenTheLoginAskedForIt(t *testing.T) {
	t.Parallel()

	doubles := newChallengeDoubles(t)
	doubles.adaSpendsTheCode()
	doubles.adaIsFound()
	doubles.remember.EXPECT().
		Run(gomock.Any(), auth.RememberDeviceIn{UserID: storedAda().ID}).
		Return(auth.RememberDeviceOut{Token: issuedToken()}, nil)

	challenged, err := doubles.challenge(t).Run(t.Context(), adaChallengedWithTheCode(true))

	require.NoError(t, err)
	assert.Equal(t, issuedToken(), challenged.RememberToken)
}

func TestChallengeTwoFactorRefusesWhenTheCredentialCannotBeSpent(t *testing.T) {
	t.Parallel()

	doubles := newChallengeDoubles(t)
	doubles.spender.EXPECT().
		Run(gomock.Any(), gomock.Any()).
		Return(auth.SpendTwoFactorCredentialOut{}, auth.ErrInvalidTwoFactorCode)

	_, err := doubles.challenge(t).Run(t.Context(), adaChallengedWithTheCode(true))

	require.ErrorIs(t, err, auth.ErrInvalidTwoFactorCode)
}

func TestChallengeTwoFactorFailsWhenTheDeviceCannotBeRemembered(t *testing.T) {
	t.Parallel()

	var nothingRemembered auth.RememberDeviceOut

	doubles := newChallengeDoubles(t)
	doubles.adaSpendsTheCode()
	doubles.adaIsFound()
	doubles.remember.EXPECT().
		Run(gomock.Any(), gomock.Any()).
		Return(nothingRemembered, errCodesDown)

	_, err := doubles.challenge(t).Run(t.Context(), adaChallengedWithTheCode(true))

	require.ErrorIs(t, err, errCodesDown)
}
