package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type UpdatePassword struct {
	transactor transactor
	confirm    passwordConfirmer
	password   passwordChanger
}

type UpdatePasswordIn struct {
	User            domain.User
	CurrentPassword string
	NewPassword     string
}

type UpdatePasswordOut struct {
	User domain.User
}

func NewUpdatePassword(transactor transactor, confirm passwordConfirmer, password passwordChanger) *UpdatePassword {
	return &UpdatePassword{transactor: transactor, confirm: confirm, password: password}
}

func (u *UpdatePassword) Run(ctx context.Context, in UpdatePasswordIn) (UpdatePasswordOut, error) {
	_, err := u.confirm.Run(ctx, ConfirmPasswordIn{User: in.User, Password: in.CurrentPassword})
	if err != nil {
		return UpdatePasswordOut{User: in.User}, fmt.Errorf("check the current password: %w", err)
	}

	updated := in.User

	err = u.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		changed, err := u.password.Run(ctx, ChangePasswordIn{UserID: in.User.ID, Password: in.NewPassword})
		if err != nil {
			return fmt.Errorf("change the password: %w", err)
		}

		updated.PasswordHash = changed.PasswordHash

		return nil
	})
	if err != nil {
		return UpdatePasswordOut{User: in.User}, fmt.Errorf("update the password: %w", err)
	}

	return UpdatePasswordOut{User: updated}, nil
}
