package auth

import "context"

//go:generate go tool mockgen -source=recovery_code_regenerator.go -destination=mock_recovery_code_regenerator_test.go -package=auth -mock_names=recoveryCodeRegenerator=MockRecoveryCodeRegenerator

type recoveryCodeRegenerator interface {
	Run(ctx context.Context, in RegenerateRecoveryCodesIn) (RegenerateRecoveryCodesOut, error)
}
