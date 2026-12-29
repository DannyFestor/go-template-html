package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type DisableTwoFactor struct {
	transactor transactor
	secrets    twoFactorSecretDeleter
	codes      recoveryCodesDeleter
}

type DisableTwoFactorIn struct {
	UserID domain.UserID
}

type DisableTwoFactorOut struct{}

func NewDisableTwoFactor(
	transactor transactor,
	secrets twoFactorSecretDeleter,
	codes recoveryCodesDeleter,
) *DisableTwoFactor {
	return &DisableTwoFactor{transactor: transactor, secrets: secrets, codes: codes}
}

func (d *DisableTwoFactor) Run(ctx context.Context, in DisableTwoFactorIn) (DisableTwoFactorOut, error) {
	err := d.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		return d.disable(ctx, in.UserID)
	})
	if err != nil {
		return DisableTwoFactorOut{}, fmt.Errorf("disable two-factor authentication for user %s: %w", in.UserID, err)
	}

	return DisableTwoFactorOut{}, nil
}

func (d *DisableTwoFactor) disable(ctx context.Context, userID domain.UserID) error {
	err := d.secrets.Delete(ctx, userID)
	if err != nil {
		return fmt.Errorf("delete the secret: %w", err)
	}

	err = d.codes.DeleteAll(ctx, userID)
	if err != nil {
		return fmt.Errorf("delete the recovery codes: %w", err)
	}

	return nil
}
