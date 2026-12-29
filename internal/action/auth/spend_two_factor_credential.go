package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type SpendTwoFactorCredential struct {
	secrets  twoFactorSecretFinder
	matcher  twoFactorCodeMatcher
	steps    twoFactorStepUser
	recovery recoveryCodeConsumer
}

type SpendTwoFactorCredentialIn struct {
	UserID       domain.UserID
	Code         string
	RecoveryCode string
}

type SpendTwoFactorCredentialOut struct{}

func NewSpendTwoFactorCredential(
	secrets twoFactorSecretFinder,
	matcher twoFactorCodeMatcher,
	steps twoFactorStepUser,
	recovery recoveryCodeConsumer,
) *SpendTwoFactorCredential {
	return &SpendTwoFactorCredential{secrets: secrets, matcher: matcher, steps: steps, recovery: recovery}
}

func (s *SpendTwoFactorCredential) Run(
	ctx context.Context,
	in SpendTwoFactorCredentialIn,
) (SpendTwoFactorCredentialOut, error) {
	secret, enabled, err := s.secrets.Find(ctx, in.UserID)
	if err != nil {
		return SpendTwoFactorCredentialOut{}, fmt.Errorf("look up the two-factor secret of user %s: %w", in.UserID, err)
	}

	if !enabled {
		return SpendTwoFactorCredentialOut{}, ErrTwoFactorNotEnabled
	}

	if in.RecoveryCode != "" {
		return SpendTwoFactorCredentialOut{}, s.spendRecoveryCode(ctx, in.UserID, domain.RecoveryCode(in.RecoveryCode))
	}

	return SpendTwoFactorCredentialOut{}, s.spendCode(ctx, in.UserID, secret, in.Code)
}

func (s *SpendTwoFactorCredential) spendCode(
	ctx context.Context,
	userID domain.UserID,
	secret domain.TwoFactorSecret,
	code string,
) error {
	step, matches := s.matcher.Match(secret, code)
	if !matches {
		return ErrInvalidTwoFactorCode
	}

	spent, err := s.steps.UseStep(ctx, userID, step)
	if err != nil {
		return fmt.Errorf("spend the time step of the code of user %s: %w", userID, err)
	}

	if !spent {
		return ErrInvalidTwoFactorCode
	}

	return nil
}

func (s *SpendTwoFactorCredential) spendRecoveryCode(
	ctx context.Context,
	userID domain.UserID,
	code domain.RecoveryCode,
) error {
	consumed, err := s.recovery.Consume(ctx, userID, code)
	if err != nil {
		return fmt.Errorf("consume the recovery code of user %s: %w", userID, err)
	}

	if !consumed {
		return ErrInvalidTwoFactorCode
	}

	return nil
}
