package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=recovery_code_adder.go -destination=mock_recovery_code_adder_test.go -package=auth -mock_names=recoveryCodeAdder=MockRecoveryCodeAdder

type recoveryCodeAdder interface {
	Add(ctx context.Context, userID domain.UserID, codes []domain.RecoveryCode) error
}
