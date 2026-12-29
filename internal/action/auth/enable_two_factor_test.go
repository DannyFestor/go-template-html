package auth_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
)

const confirmedStep = domain.TimeStep(37037037)

type enableDoubles struct {
	saver       *auth.MockTwoFactorSecretSaver
	steps       *auth.MockTwoFactorStepUser
	regenerator *auth.MockRecoveryCodeRegenerator
}

func newEnableDoubles(t *testing.T) enableDoubles {
	t.Helper()

	return enableDoubles{
		saver:       auth.NewMockTwoFactorSecretSaver(gomock.NewController(t)),
		steps:       auth.NewMockTwoFactorStepUser(gomock.NewController(t)),
		regenerator: auth.NewMockRecoveryCodeRegenerator(gomock.NewController(t)),
	}
}

func (d enableDoubles) enable(t *testing.T) *auth.EnableTwoFactor {
	t.Helper()

	transactor := auth.NewMockTransactor(gomock.NewController(t))
	transactor.EXPECT().
		WithinTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).
		AnyTimes()

	return auth.NewEnableTwoFactor(transactor, d.saver, d.steps, d.regenerator)
}

func adaEnablesWithTheConfirmedSecret() auth.EnableTwoFactorIn {
	return auth.EnableTwoFactorIn{UserID: storedAda().ID, Secret: pendingSecret(), Step: confirmedStep}
}

func TestEnableTwoFactorStoresTheSecretSpendsTheConfirmingCodeAndIssuesRecoveryCodes(t *testing.T) {
	t.Parallel()

	doubles := newEnableDoubles(t)
	gomock.InOrder(
		doubles.saver.EXPECT().Save(gomock.Any(), storedAda().ID, pendingSecret()).Return(nil),
		doubles.steps.EXPECT().UseStep(gomock.Any(), storedAda().ID, confirmedStep).Return(true, nil),
		doubles.regenerator.EXPECT().
			Run(gomock.Any(), auth.RegenerateRecoveryCodesIn{UserID: storedAda().ID}).
			Return(auth.RegenerateRecoveryCodesOut{}, nil),
	)

	_, err := doubles.enable(t).Run(t.Context(), adaEnablesWithTheConfirmedSecret())

	require.NoError(t, err)
}

func TestEnableTwoFactorFailsWhenTheSecretCannotBeSaved(t *testing.T) {
	t.Parallel()

	doubles := newEnableDoubles(t)
	doubles.saver.EXPECT().Save(gomock.Any(), gomock.Any(), gomock.Any()).Return(errSavingSecret)

	_, err := doubles.enable(t).Run(t.Context(), adaEnablesWithTheConfirmedSecret())

	require.ErrorIs(t, err, errSavingSecret)
}

func TestEnableTwoFactorFailsWhenTheRecoveryCodesCannotBeIssued(t *testing.T) {
	t.Parallel()

	doubles := newEnableDoubles(t)
	doubles.saver.EXPECT().Save(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
	doubles.steps.EXPECT().UseStep(gomock.Any(), gomock.Any(), gomock.Any()).Return(true, nil)
	doubles.regenerator.EXPECT().
		Run(gomock.Any(), gomock.Any()).
		Return(auth.RegenerateRecoveryCodesOut{}, errCodesDown)

	_, err := doubles.enable(t).Run(t.Context(), adaEnablesWithTheConfirmedSecret())

	require.ErrorIs(t, err, errCodesDown)
}
