package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type EnableTwoFactor struct {
	transactor  transactor
	saver       twoFactorSecretSaver
	steps       twoFactorStepUser
	regenerator recoveryCodeRegenerator
}

type EnableTwoFactorIn struct {
	UserID domain.UserID
	Secret domain.TwoFactorSecret
	Step   domain.TimeStep
}

type EnableTwoFactorOut struct{}

func NewEnableTwoFactor(
	transactor transactor,
	saver twoFactorSecretSaver,
	steps twoFactorStepUser,
	regenerator recoveryCodeRegenerator,
) *EnableTwoFactor {
	return &EnableTwoFactor{transactor: transactor, saver: saver, steps: steps, regenerator: regenerator}
}

func (e *EnableTwoFactor) Run(ctx context.Context, in EnableTwoFactorIn) (EnableTwoFactorOut, error) {
	err := e.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		return e.enable(ctx, in)
	})
	if err != nil {
		return EnableTwoFactorOut{}, fmt.Errorf("enable two-factor authentication for user %s: %w", in.UserID, err)
	}

	return EnableTwoFactorOut{}, nil
}

func (e *EnableTwoFactor) enable(ctx context.Context, in EnableTwoFactorIn) error {
	err := e.saver.Save(ctx, in.UserID, in.Secret)
	if err != nil {
		return fmt.Errorf("save the secret: %w", err)
	}

	_, err = e.steps.UseStep(ctx, in.UserID, in.Step)
	if err != nil {
		return fmt.Errorf("record the confirming code as used: %w", err)
	}

	_, err = e.regenerator.Run(ctx, RegenerateRecoveryCodesIn{UserID: in.UserID})
	if err != nil {
		return fmt.Errorf("issue the recovery codes: %w", err)
	}

	return nil
}
