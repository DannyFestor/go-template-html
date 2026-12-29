package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type ConfirmTwoFactor struct {
	secrets twoFactorSecretFinder
	tokens  setupTokenOpener
	matcher twoFactorCodeMatcher
	enabler twoFactorEnabler
}

type ConfirmTwoFactorIn struct {
	UserID domain.UserID
	Token  string
	Code   string
}

type ConfirmTwoFactorOut struct{}

func NewConfirmTwoFactor(
	secrets twoFactorSecretFinder,
	tokens setupTokenOpener,
	matcher twoFactorCodeMatcher,
	enabler twoFactorEnabler,
) *ConfirmTwoFactor {
	return &ConfirmTwoFactor{secrets: secrets, tokens: tokens, matcher: matcher, enabler: enabler}
}

func (c *ConfirmTwoFactor) Run(ctx context.Context, in ConfirmTwoFactorIn) (ConfirmTwoFactorOut, error) {
	_, enabled, err := c.secrets.Find(ctx, in.UserID)
	if err != nil {
		return ConfirmTwoFactorOut{}, fmt.Errorf("look up the two-factor secret of user %s: %w", in.UserID, err)
	}

	if enabled {
		return ConfirmTwoFactorOut{}, ErrTwoFactorAlreadyEnabled
	}

	secret, err := c.tokens.Open(in.Token)
	if err != nil {
		return ConfirmTwoFactorOut{}, ErrInvalidSetupToken
	}

	step, matches := c.matcher.Match(secret, in.Code)
	if !matches {
		return ConfirmTwoFactorOut{}, ErrInvalidTwoFactorCode
	}

	_, err = c.enabler.Run(ctx, EnableTwoFactorIn{UserID: in.UserID, Secret: secret, Step: step})
	if err != nil {
		return ConfirmTwoFactorOut{}, fmt.Errorf("confirm two-factor authentication: %w", err)
	}

	return ConfirmTwoFactorOut{}, nil
}
