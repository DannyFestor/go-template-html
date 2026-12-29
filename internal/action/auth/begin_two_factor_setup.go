package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type BeginTwoFactorSetup struct {
	secrets   twoFactorSecretFinder
	generator twoFactorSecretGenerator
	tokens    setupTokenSealer
	presenter twoFactorSetupPresenter
}

type BeginTwoFactorSetupIn struct {
	User domain.User
}

type BeginTwoFactorSetupOut struct {
	Token    string
	SetupKey string
	QRCode   string
}

func NewBeginTwoFactorSetup(
	secrets twoFactorSecretFinder,
	generator twoFactorSecretGenerator,
	tokens setupTokenSealer,
	presenter twoFactorSetupPresenter,
) *BeginTwoFactorSetup {
	return &BeginTwoFactorSetup{secrets: secrets, generator: generator, tokens: tokens, presenter: presenter}
}

func (b *BeginTwoFactorSetup) Run(ctx context.Context, in BeginTwoFactorSetupIn) (BeginTwoFactorSetupOut, error) {
	_, enabled, err := b.secrets.Find(ctx, in.User.ID)
	if err != nil {
		return BeginTwoFactorSetupOut{}, fmt.Errorf("look up the two-factor secret of user %s: %w", in.User.ID, err)
	}

	if enabled {
		return BeginTwoFactorSetupOut{}, ErrTwoFactorAlreadyEnabled
	}

	presented, err := b.presenter.Run(ctx, PresentTwoFactorSetupIn{
		Account: in.User.Email,
		Token:   b.tokens.Seal(b.generator.NewSecret()),
	})
	if err != nil {
		return BeginTwoFactorSetupOut{}, fmt.Errorf("present the setup to user %s: %w", in.User.ID, err)
	}

	return BeginTwoFactorSetupOut(presented), nil
}
