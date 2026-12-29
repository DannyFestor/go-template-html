package auth_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
)

type updatePasswordDoubles struct {
	confirm  *auth.MockPasswordConfirmer
	password *auth.MockPasswordChanger
}

func newUpdatePasswordDoubles(t *testing.T) updatePasswordDoubles {
	t.Helper()

	return updatePasswordDoubles{
		confirm:  auth.NewMockPasswordConfirmer(gomock.NewController(t)),
		password: auth.NewMockPasswordChanger(gomock.NewController(t)),
	}
}

func (d updatePasswordDoubles) updatePassword(t *testing.T) *auth.UpdatePassword {
	t.Helper()

	return auth.NewUpdatePassword(inTransaction(t), d.confirm, d.password)
}

func adaUpdatesHerPassword() auth.UpdatePasswordIn {
	return auth.UpdatePasswordIn{User: storedAda(), CurrentPassword: rightSecret, NewPassword: "new password"}
}

func TestUpdatePasswordChangesThePasswordOfTheUserWhoKnowsTheCurrentOne(t *testing.T) {
	t.Parallel()

	doubles := newUpdatePasswordDoubles(t)
	doubles.confirm.EXPECT().
		Run(gomock.Any(), auth.ConfirmPasswordIn{User: storedAda(), Password: rightSecret}).
		Return(auth.ConfirmPasswordOut{}, nil)
	doubles.password.EXPECT().
		Run(gomock.Any(), adasNewPassword()).
		Return(auth.ChangePasswordOut{PasswordHash: newHash}, nil)

	out, err := doubles.updatePassword(t).Run(t.Context(), adaUpdatesHerPassword())

	require.NoError(t, err)
	assert.Equal(t, newHash, out.User.PasswordHash)
	assert.Equal(t, storedAda().ID, out.User.ID)
	assert.Equal(t, storedAda().Email, out.User.Email)
}

func TestUpdatePasswordRefusesAWrongCurrentPasswordWithoutChangingAnything(t *testing.T) {
	t.Parallel()

	doubles := newUpdatePasswordDoubles(t)
	doubles.confirm.EXPECT().
		Run(gomock.Any(), gomock.Any()).
		Return(auth.ConfirmPasswordOut{}, auth.ErrIncorrectPassword)

	_, err := doubles.updatePassword(t).Run(t.Context(), adaUpdatesHerPassword())

	require.ErrorIs(t, err, auth.ErrIncorrectPassword)
}

func TestUpdatePasswordFailsWhenTheCurrentPasswordCannotBeChecked(t *testing.T) {
	t.Parallel()

	doubles := newUpdatePasswordDoubles(t)
	doubles.confirm.EXPECT().Run(gomock.Any(), gomock.Any()).Return(auth.ConfirmPasswordOut{}, errStore)

	_, err := doubles.updatePassword(t).Run(t.Context(), adaUpdatesHerPassword())

	require.ErrorIs(t, err, errStore)
	assert.NotErrorIs(t, err, auth.ErrIncorrectPassword)
}

func TestUpdatePasswordFailsWhenThePasswordCannotBeChanged(t *testing.T) {
	t.Parallel()

	doubles := newUpdatePasswordDoubles(t)
	doubles.confirm.EXPECT().Run(gomock.Any(), gomock.Any()).Return(auth.ConfirmPasswordOut{}, nil)
	doubles.password.EXPECT().Run(gomock.Any(), gomock.Any()).Return(auth.ChangePasswordOut{PasswordHash: ""}, errStore)

	_, err := doubles.updatePassword(t).Run(t.Context(), adaUpdatesHerPassword())

	require.ErrorIs(t, err, errStore)
}
