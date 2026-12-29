package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=user_deleter.go -destination=mock_user_deleter_test.go -package=auth -mock_names=userDeleter=MockUserDeleter

type userDeleter interface {
	Delete(ctx context.Context, id domain.UserID) error
}
