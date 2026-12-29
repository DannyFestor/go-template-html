package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
)

type updateProfileDoubles struct {
	users        *auth.MockUserUpdater
	verification *auth.MockVerificationSender
}

func newUpdateProfileDoubles(t *testing.T) updateProfileDoubles {
	t.Helper()

	return updateProfileDoubles{
		users:        auth.NewMockUserUpdater(gomock.NewController(t)),
		verification: auth.NewMockVerificationSender(gomock.NewController(t)),
	}
}

func (d updateProfileDoubles) updateProfile(t *testing.T) *auth.UpdateProfile {
	t.Helper()

	transactor := auth.NewMockTransactor(gomock.NewController(t))
	transactor.EXPECT().
		WithinTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })

	return auth.NewUpdateProfile(transactor, d.users, d.verification)
}

func verifiedAda() domain.User {
	ada := storedAda()
	ada.EmailVerifiedAt = time.Date(2026, 10, 20, 9, 30, 0, 0, time.UTC)

	return ada
}

func TestUpdateProfileStoresTheNewNameAndKeepsTheEmailVerified(t *testing.T) {
	t.Parallel()

	doubles := newUpdateProfileDoubles(t)
	renamed := verifiedAda()
	renamed.Name = "Ada King"
	doubles.users.EXPECT().Update(gomock.Any(), renamed)

	out, err := doubles.updateProfile(t).
		Run(t.Context(), auth.UpdateProfileIn{User: verifiedAda(), Name: "Ada King", Email: "ada@example.com"})

	require.NoError(t, err)
	assert.Equal(t, auth.UpdateProfileOut{User: renamed, EmailChanged: false}, out)
}

func TestUpdateProfileMarksAChangedEmailUnverifiedAndMailsTheNewAddress(t *testing.T) {
	t.Parallel()

	doubles := newUpdateProfileDoubles(t)
	moved := verifiedAda()
	moved.Email = "ada@new.example.com"
	moved.EmailVerifiedAt = time.Time{}
	gomock.InOrder(
		doubles.users.EXPECT().Update(gomock.Any(), moved),
		doubles.verification.EXPECT().Run(gomock.Any(), auth.SendVerificationMailIn{User: moved}),
	)

	out, err := doubles.updateProfile(t).
		Run(t.Context(), auth.UpdateProfileIn{User: verifiedAda(), Name: "Ada Lovelace", Email: "ada@new.example.com"})

	require.NoError(t, err)
	assert.Equal(t, auth.UpdateProfileOut{User: moved, EmailChanged: true}, out)
}

func TestUpdateProfileSendsNoMailWhenTheStoreRefusesTheEmail(t *testing.T) {
	t.Parallel()

	doubles := newUpdateProfileDoubles(t)
	doubles.users.EXPECT().Update(gomock.Any(), gomock.Any()).Return(domain.ErrEmailTaken)

	_, err := doubles.updateProfile(t).
		Run(t.Context(), auth.UpdateProfileIn{User: verifiedAda(), Name: "Ada Lovelace", Email: "grace@example.com"})

	require.ErrorIs(t, err, domain.ErrEmailTaken)
}

func TestUpdateProfileFailsWhenTheVerificationMailCannotBeQueued(t *testing.T) {
	t.Parallel()

	doubles := newUpdateProfileDoubles(t)
	doubles.users.EXPECT().Update(gomock.Any(), gomock.Any())
	doubles.verification.EXPECT().
		Run(gomock.Any(), gomock.Any()).
		Return(auth.SendVerificationMailOut{}, errQueueDown)

	_, err := doubles.updateProfile(t).
		Run(t.Context(), auth.UpdateProfileIn{User: verifiedAda(), Name: "Ada Lovelace", Email: "ada@new.example.com"})

	require.ErrorIs(t, err, errQueueDown)
}
