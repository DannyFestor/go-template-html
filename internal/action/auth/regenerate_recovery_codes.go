package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type RegenerateRecoveryCodes struct {
	transactor transactor
	secrets    twoFactorSecretFinder
	deleter    recoveryCodesDeleter
	codes      recoveryCodeGenerator
	adder      recoveryCodeAdder
}

type RegenerateRecoveryCodesIn struct {
	UserID domain.UserID
}

type RegenerateRecoveryCodesOut struct{}

func NewRegenerateRecoveryCodes(
	transactor transactor,
	secrets twoFactorSecretFinder,
	deleter recoveryCodesDeleter,
	codes recoveryCodeGenerator,
	adder recoveryCodeAdder,
) *RegenerateRecoveryCodes {
	return &RegenerateRecoveryCodes{
		transactor: transactor,
		secrets:    secrets,
		deleter:    deleter,
		codes:      codes,
		adder:      adder,
	}
}

func (r *RegenerateRecoveryCodes) Run(
	ctx context.Context,
	in RegenerateRecoveryCodesIn,
) (RegenerateRecoveryCodesOut, error) {
	err := r.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		return r.replace(ctx, in.UserID)
	})
	if err != nil {
		return RegenerateRecoveryCodesOut{}, fmt.Errorf("regenerate the recovery codes of user %s: %w", in.UserID, err)
	}

	return RegenerateRecoveryCodesOut{}, nil
}

func (r *RegenerateRecoveryCodes) replace(ctx context.Context, userID domain.UserID) error {
	_, enabled, err := r.secrets.Find(ctx, userID)
	if err != nil {
		return fmt.Errorf("look up the two-factor secret: %w", err)
	}

	if !enabled {
		return ErrTwoFactorNotEnabled
	}

	err = r.deleter.DeleteAll(ctx, userID)
	if err != nil {
		return fmt.Errorf("delete the old codes: %w", err)
	}

	err = r.adder.Add(ctx, userID, r.codes.NewSet())
	if err != nil {
		return fmt.Errorf("store the fresh codes: %w", err)
	}

	return nil
}
