package auth_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
)

func TestDeleteAccountDeletesTheUser(t *testing.T) {
	t.Parallel()

	users := auth.NewMockUserDeleter(gomock.NewController(t))
	users.EXPECT().Delete(gomock.Any(), storedAda().ID)

	_, err := auth.NewDeleteAccount(users).Run(t.Context(), auth.DeleteAccountIn{UserID: storedAda().ID})

	require.NoError(t, err)
}

func TestDeleteAccountFailsWhenTheUserCannotBeDeleted(t *testing.T) {
	t.Parallel()

	users := auth.NewMockUserDeleter(gomock.NewController(t))
	users.EXPECT().Delete(gomock.Any(), storedAda().ID).Return(errStore)

	_, err := auth.NewDeleteAccount(users).Run(t.Context(), auth.DeleteAccountIn{UserID: storedAda().ID})

	require.ErrorIs(t, err, errStore)
}
