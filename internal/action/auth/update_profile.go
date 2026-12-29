package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type UpdateProfile struct {
	transactor   transactor
	users        userUpdater
	verification verificationSender
}

type UpdateProfileIn struct {
	User  domain.User
	Name  string
	Email string
}

type UpdateProfileOut struct {
	User         domain.User
	EmailChanged bool
}

func NewUpdateProfile(transactor transactor, users userUpdater, verification verificationSender) *UpdateProfile {
	return &UpdateProfile{transactor: transactor, users: users, verification: verification}
}

func (u *UpdateProfile) Run(ctx context.Context, in UpdateProfileIn) (UpdateProfileOut, error) {
	updated := in.User
	updated.Name = in.Name

	emailChanged := in.Email != in.User.Email
	if emailChanged {
		updated.Email = in.Email
		updated.EmailVerifiedAt = time.Time{}
	}

	err := u.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		return u.store(ctx, updated, emailChanged)
	})
	if err != nil {
		return UpdateProfileOut{}, fmt.Errorf("update the profile of user %s: %w", in.User.ID, err)
	}

	return UpdateProfileOut{User: updated, EmailChanged: emailChanged}, nil
}

func (u *UpdateProfile) store(ctx context.Context, user domain.User, emailChanged bool) error {
	err := u.users.Update(ctx, user)
	if err != nil {
		return fmt.Errorf("store the profile: %w", err)
	}

	if !emailChanged {
		return nil
	}

	_, err = u.verification.Run(ctx, SendVerificationMailIn{User: user})
	if err != nil {
		return fmt.Errorf("mail the verification link: %w", err)
	}

	return nil
}
