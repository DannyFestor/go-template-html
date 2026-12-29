package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

func rememberIfAsked(
	ctx context.Context,
	remember deviceRememberer,
	userID domain.UserID,
	asked bool,
) (domain.RememberToken, error) {
	var none domain.RememberToken

	if !asked {
		return none, nil
	}

	remembered, err := remember.Run(ctx, RememberDeviceIn{UserID: userID})
	if err != nil {
		return none, fmt.Errorf("remember the device: %w", err)
	}

	return remembered.Token, nil
}
