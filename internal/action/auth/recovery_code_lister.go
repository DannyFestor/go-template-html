package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=recovery_code_lister.go -destination=mock_recovery_code_lister_test.go -package=auth -mock_names=recoveryCodeLister=MockRecoveryCodeLister

type recoveryCodeLister interface {
	List(ctx context.Context, userID domain.UserID) ([]domain.RecoveryCode, error)
}
