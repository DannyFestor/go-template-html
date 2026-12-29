package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type DeleteAccount struct {
	users userDeleter
}

type DeleteAccountIn struct {
	UserID domain.UserID
}

type DeleteAccountOut struct{}

func NewDeleteAccount(users userDeleter) *DeleteAccount {
	return &DeleteAccount{users: users}
}

func (d *DeleteAccount) Run(ctx context.Context, in DeleteAccountIn) (DeleteAccountOut, error) {
	err := d.users.Delete(ctx, in.UserID)
	if err != nil {
		return DeleteAccountOut{}, fmt.Errorf("delete the account of user %s: %w", in.UserID, err)
	}

	return DeleteAccountOut{}, nil
}
