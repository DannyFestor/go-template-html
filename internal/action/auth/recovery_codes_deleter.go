package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=recovery_codes_deleter.go -destination=mock_recovery_codes_deleter_test.go -package=auth -mock_names=recoveryCodesDeleter=MockRecoveryCodesDeleter

type recoveryCodesDeleter interface {
	DeleteAll(ctx context.Context, userID domain.UserID) error
}
