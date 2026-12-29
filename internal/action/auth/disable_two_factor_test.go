package auth_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
)

type disableDoubles struct {
	secrets *auth.MockTwoFactorSecretDeleter
	codes   *auth.MockRecoveryCodesDeleter
}

func newDisableDoubles(t *testing.T) disableDoubles {
	t.Helper()

	return disableDoubles{
		secrets: auth.NewMockTwoFactorSecretDeleter(gomock.NewController(t)),
		codes:   auth.NewMockRecoveryCodesDeleter(gomock.NewController(t)),
	}
}

func (d disableDoubles) disable(t *testing.T) *auth.DisableTwoFactor {
	t.Helper()

	transactor := auth.NewMockTransactor(gomock.NewController(t))
	transactor.EXPECT().
		WithinTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).
		AnyTimes()

	return auth.NewDisableTwoFactor(transactor, d.secrets, d.codes)
}

func TestDisableTwoFactorDeletesTheSecretAndEveryRecoveryCode(t *testing.T) {
	t.Parallel()

	doubles := newDisableDoubles(t)
	doubles.secrets.EXPECT().Delete(gomock.Any(), storedAda().ID).Return(nil)
	doubles.codes.EXPECT().DeleteAll(gomock.Any(), storedAda().ID).Return(nil)

	_, err := doubles.disable(t).Run(t.Context(), auth.DisableTwoFactorIn{UserID: storedAda().ID})

	require.NoError(t, err)
}

func TestDisableTwoFactorFailsWhenTheSecretCannotBeDeleted(t *testing.T) {
	t.Parallel()

	doubles := newDisableDoubles(t)
	doubles.secrets.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(errSecretsDown)

	_, err := doubles.disable(t).Run(t.Context(), auth.DisableTwoFactorIn{UserID: storedAda().ID})

	require.ErrorIs(t, err, errSecretsDown)
}

func TestDisableTwoFactorFailsWhenTheRecoveryCodesCannotBeDeleted(t *testing.T) {
	t.Parallel()

	doubles := newDisableDoubles(t)
	doubles.secrets.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(nil)
	doubles.codes.EXPECT().DeleteAll(gomock.Any(), gomock.Any()).Return(errCodesDown)

	_, err := doubles.disable(t).Run(t.Context(), auth.DisableTwoFactorIn{UserID: storedAda().ID})

	require.ErrorIs(t, err, errCodesDown)
}
