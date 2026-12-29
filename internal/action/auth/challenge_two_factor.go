package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type ChallengeTwoFactor struct {
	transactor transactor
	spender    twoFactorCredentialSpender
	users      userFinder
	remember   deviceRememberer
}

type ChallengeTwoFactorIn struct {
	UserID       domain.UserID
	Code         string
	RecoveryCode string
	Remember     bool
}

type ChallengeTwoFactorOut struct {
	User          domain.User
	RememberToken domain.RememberToken
}

func NewChallengeTwoFactor(
	transactor transactor,
	spender twoFactorCredentialSpender,
	users userFinder,
	remember deviceRememberer,
) *ChallengeTwoFactor {
	return &ChallengeTwoFactor{transactor: transactor, spender: spender, users: users, remember: remember}
}

func (c *ChallengeTwoFactor) Run(ctx context.Context, in ChallengeTwoFactorIn) (ChallengeTwoFactorOut, error) {
	var challenged ChallengeTwoFactorOut

	err := c.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error

		challenged, err = c.challenge(ctx, in)

		return err
	})
	if err != nil {
		return ChallengeTwoFactorOut{}, fmt.Errorf(
			"challenge user %s with two-factor authentication: %w",
			in.UserID,
			err,
		)
	}

	return challenged, nil
}

func (c *ChallengeTwoFactor) challenge(ctx context.Context, in ChallengeTwoFactorIn) (ChallengeTwoFactorOut, error) {
	_, err := c.spender.Run(ctx, SpendTwoFactorCredentialIn{
		UserID:       in.UserID,
		Code:         in.Code,
		RecoveryCode: in.RecoveryCode,
	})
	if err != nil {
		return ChallengeTwoFactorOut{}, fmt.Errorf("spend the credential: %w", err)
	}

	user, found, err := c.users.Find(ctx, in.UserID)
	if err != nil {
		return ChallengeTwoFactorOut{}, fmt.Errorf("find the user: %w", err)
	}

	if !found {
		return ChallengeTwoFactorOut{}, ErrTwoFactorNotEnabled
	}

	token, err := c.rememberIfAsked(ctx, user, in.Remember)
	if err != nil {
		return ChallengeTwoFactorOut{}, err
	}

	return ChallengeTwoFactorOut{User: user, RememberToken: token}, nil
}

func (c *ChallengeTwoFactor) rememberIfAsked(
	ctx context.Context,
	user domain.User,
	asked bool,
) (domain.RememberToken, error) {
	var none domain.RememberToken

	if !asked {
		return none, nil
	}

	remembered, err := c.remember.Run(ctx, RememberDeviceIn{UserID: user.ID})
	if err != nil {
		return none, fmt.Errorf("remember the device: %w", err)
	}

	return remembered.Token, nil
}
