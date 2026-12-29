package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

//go:generate go tool mockgen -source=recovery_code_consumer.go -destination=mock_recovery_code_consumer_test.go -package=auth -mock_names=recoveryCodeConsumer=MockRecoveryCodeConsumer
type recoveryCodeConsumer interface {
	Consume(ctx context.Context, userID domain.UserID, code domain.RecoveryCode) (bool, error)
}
