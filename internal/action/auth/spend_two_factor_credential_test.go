package auth_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
)

const (
	recoveryCodeOfAda = domain.RecoveryCode("ABCDEFGHJK-LMNPQRSTUV")
	spentStep         = domain.TimeStep(37037037)
)

type spendDoubles struct {
	secrets  *auth.MockTwoFactorSecretFinder
	matcher  *auth.MockTwoFactorCodeMatcher
	steps    *auth.MockTwoFactorStepUser
	recovery *auth.MockRecoveryCodeConsumer
}

func newSpendDoubles(t *testing.T) spendDoubles {
	t.Helper()

	return spendDoubles{
		secrets:  auth.NewMockTwoFactorSecretFinder(gomock.NewController(t)),
		matcher:  auth.NewMockTwoFactorCodeMatcher(gomock.NewController(t)),
		steps:    auth.NewMockTwoFactorStepUser(gomock.NewController(t)),
		recovery: auth.NewMockRecoveryCodeConsumer(gomock.NewController(t)),
	}
}

func (d spendDoubles) spend() *auth.SpendTwoFactorCredential {
	return auth.NewSpendTwoFactorCredential(d.secrets, d.matcher, d.steps, d.recovery)
}

func (d spendDoubles) adaHasTwoFactorEnabled() {
	d.secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(pendingSecret(), true, nil)
}

func adaSpendsTheCode() auth.SpendTwoFactorCredentialIn {
	return auth.SpendTwoFactorCredentialIn{UserID: storedAda().ID, Code: typedCode, RecoveryCode: ""}
}

func adaSpendsTheRecoveryCode() auth.SpendTwoFactorCredentialIn {
	return auth.SpendTwoFactorCredentialIn{
		UserID:       storedAda().ID,
		Code:         "",
		RecoveryCode: string(recoveryCodeOfAda),
	}
}

func TestSpendTwoFactorCredentialSpendsTheTimeStepOfAMatchingCode(t *testing.T) {
	t.Parallel()

	doubles := newSpendDoubles(t)
	doubles.adaHasTwoFactorEnabled()
	doubles.matcher.EXPECT().Match(pendingSecret(), typedCode).Return(spentStep, true)
	doubles.steps.EXPECT().UseStep(gomock.Any(), storedAda().ID, spentStep).Return(true, nil)

	_, err := doubles.spend().Run(t.Context(), adaSpendsTheCode())

	require.NoError(t, err)
}

func TestSpendTwoFactorCredentialRefusesACodeThatDoesNotMatchTheSecret(t *testing.T) {
	t.Parallel()

	doubles := newSpendDoubles(t)
	doubles.adaHasTwoFactorEnabled()
	doubles.matcher.EXPECT().Match(pendingSecret(), typedCode).Return(domain.TimeStep(0), false)

	_, err := doubles.spend().Run(t.Context(), adaSpendsTheCode())

	require.ErrorIs(t, err, auth.ErrInvalidTwoFactorCode)
}

func TestSpendTwoFactorCredentialRefusesAReplayedCode(t *testing.T) {
	t.Parallel()

	doubles := newSpendDoubles(t)
	doubles.adaHasTwoFactorEnabled()
	doubles.matcher.EXPECT().Match(pendingSecret(), typedCode).Return(spentStep, true)
	doubles.steps.EXPECT().UseStep(gomock.Any(), storedAda().ID, spentStep).Return(false, nil)

	_, err := doubles.spend().Run(t.Context(), adaSpendsTheCode())

	require.ErrorIs(t, err, auth.ErrInvalidTwoFactorCode)
}

func TestSpendTwoFactorCredentialConsumesARecoveryCodeWithoutCheckingTheSecret(t *testing.T) {
	t.Parallel()

	doubles := newSpendDoubles(t)
	doubles.adaHasTwoFactorEnabled()
	doubles.recovery.EXPECT().Consume(gomock.Any(), storedAda().ID, recoveryCodeOfAda).Return(true, nil)

	_, err := doubles.spend().Run(t.Context(), adaSpendsTheRecoveryCode())

	require.NoError(t, err)
}

func TestSpendTwoFactorCredentialRefusesARecoveryCodeThatIsUnknownOrUsed(t *testing.T) {
	t.Parallel()

	doubles := newSpendDoubles(t)
	doubles.adaHasTwoFactorEnabled()
	doubles.recovery.EXPECT().Consume(gomock.Any(), storedAda().ID, recoveryCodeOfAda).Return(false, nil)

	_, err := doubles.spend().Run(t.Context(), adaSpendsTheRecoveryCode())

	require.ErrorIs(t, err, auth.ErrInvalidTwoFactorCode)
}

func TestSpendTwoFactorCredentialRefusesAUserWithoutTwoFactorAuthentication(t *testing.T) {
	t.Parallel()

	doubles := newSpendDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(nil, false, nil)

	_, err := doubles.spend().Run(t.Context(), adaSpendsTheCode())

	require.ErrorIs(t, err, auth.ErrTwoFactorNotEnabled)
}

func TestSpendTwoFactorCredentialFailsWhenTheStepCannotBeRecorded(t *testing.T) {
	t.Parallel()

	doubles := newSpendDoubles(t)
	doubles.adaHasTwoFactorEnabled()
	doubles.matcher.EXPECT().Match(pendingSecret(), typedCode).Return(spentStep, true)
	doubles.steps.EXPECT().UseStep(gomock.Any(), storedAda().ID, spentStep).Return(false, errSavingSecret)

	_, err := doubles.spend().Run(t.Context(), adaSpendsTheCode())

	require.ErrorIs(t, err, errSavingSecret)
	require.NotErrorIs(t, err, auth.ErrInvalidTwoFactorCode)
}

func TestSpendTwoFactorCredentialFailsWhenTheRecoveryCodeCannotBeConsumed(t *testing.T) {
	t.Parallel()

	doubles := newSpendDoubles(t)
	doubles.adaHasTwoFactorEnabled()
	doubles.recovery.EXPECT().Consume(gomock.Any(), gomock.Any(), gomock.Any()).Return(false, errCodesDown)

	_, err := doubles.spend().Run(t.Context(), adaSpendsTheRecoveryCode())

	require.ErrorIs(t, err, errCodesDown)
	require.NotErrorIs(t, err, auth.ErrInvalidTwoFactorCode)
}
