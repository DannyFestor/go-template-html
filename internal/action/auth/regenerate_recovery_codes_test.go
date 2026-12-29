package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
)

var errCodesDown = errors.New("recovery codes store down")

type regenerateDoubles struct {
	secrets *auth.MockTwoFactorSecretFinder
	deleter *auth.MockRecoveryCodesDeleter
	codes   *auth.MockRecoveryCodeGenerator
	adder   *auth.MockRecoveryCodeAdder
}

func newRegenerateDoubles(t *testing.T) regenerateDoubles {
	t.Helper()

	return regenerateDoubles{
		secrets: auth.NewMockTwoFactorSecretFinder(gomock.NewController(t)),
		deleter: auth.NewMockRecoveryCodesDeleter(gomock.NewController(t)),
		codes:   auth.NewMockRecoveryCodeGenerator(gomock.NewController(t)),
		adder:   auth.NewMockRecoveryCodeAdder(gomock.NewController(t)),
	}
}

func (d regenerateDoubles) regenerate(t *testing.T) *auth.RegenerateRecoveryCodes {
	t.Helper()

	transactor := auth.NewMockTransactor(gomock.NewController(t))
	transactor.EXPECT().
		WithinTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).
		AnyTimes()

	return auth.NewRegenerateRecoveryCodes(transactor, d.secrets, d.deleter, d.codes, d.adder)
}

func adaRegenerates() auth.RegenerateRecoveryCodesIn {
	return auth.RegenerateRecoveryCodesIn{UserID: storedAda().ID}
}

func TestRegenerateRecoveryCodesReplacesEveryCodeWithAFreshSet(t *testing.T) {
	t.Parallel()

	fresh := []domain.RecoveryCode{"AAAAAAAAAA-BBBBBBBBBB", "CCCCCCCCCC-DDDDDDDDDD"}
	doubles := newRegenerateDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(pendingSecret(), true, nil)
	gomock.InOrder(
		doubles.deleter.EXPECT().DeleteAll(gomock.Any(), storedAda().ID).Return(nil),
		doubles.codes.EXPECT().NewSet().Return(fresh),
		doubles.adder.EXPECT().Add(gomock.Any(), storedAda().ID, fresh).Return(nil),
	)

	_, err := doubles.regenerate(t).Run(t.Context(), adaRegenerates())

	require.NoError(t, err)
}

func TestRegenerateRecoveryCodesRefusesAUserWithoutTwoFactorAuthentication(t *testing.T) {
	t.Parallel()

	doubles := newRegenerateDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(nil, false, nil)

	_, err := doubles.regenerate(t).Run(t.Context(), adaRegenerates())

	require.ErrorIs(t, err, auth.ErrTwoFactorNotEnabled)
}

func TestRegenerateRecoveryCodesFailsWhenTheOldCodesCannotBeDeleted(t *testing.T) {
	t.Parallel()

	doubles := newRegenerateDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), gomock.Any()).Return(pendingSecret(), true, nil)
	doubles.deleter.EXPECT().DeleteAll(gomock.Any(), gomock.Any()).Return(errCodesDown)

	_, err := doubles.regenerate(t).Run(t.Context(), adaRegenerates())

	require.ErrorIs(t, err, errCodesDown)
}

func TestRegenerateRecoveryCodesFailsWhenTheFreshCodesCannotBeStored(t *testing.T) {
	t.Parallel()

	doubles := newRegenerateDoubles(t)
	doubles.secrets.EXPECT().Find(gomock.Any(), gomock.Any()).Return(pendingSecret(), true, nil)
	doubles.deleter.EXPECT().DeleteAll(gomock.Any(), gomock.Any()).Return(nil)
	doubles.codes.EXPECT().NewSet().Return(nil)
	doubles.adder.EXPECT().Add(gomock.Any(), gomock.Any(), gomock.Any()).Return(errCodesDown)

	_, err := doubles.regenerate(t).Run(t.Context(), adaRegenerates())

	require.ErrorIs(t, err, errCodesDown)
}
