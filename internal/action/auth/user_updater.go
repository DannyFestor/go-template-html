package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=user_updater.go -destination=mock_user_updater_test.go -package=auth -mock_names=userUpdater=MockUserUpdater

type userUpdater interface {
	Update(ctx context.Context, user domain.User) error
}
