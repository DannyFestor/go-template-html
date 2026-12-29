package auth

import "github.com/DannyFestor/go-template-html/internal/domain"

//go:generate go tool mockgen -source=recovery_code_generator.go -destination=mock_recovery_code_generator_test.go -package=auth -mock_names=recoveryCodeGenerator=MockRecoveryCodeGenerator

type recoveryCodeGenerator interface {
	NewSet() []domain.RecoveryCode
}
