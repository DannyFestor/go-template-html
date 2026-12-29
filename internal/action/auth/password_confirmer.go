package auth

import "context"

//go:generate go tool mockgen -source=password_confirmer.go -destination=mock_password_confirmer_test.go -package=auth -mock_names=passwordConfirmer=MockPasswordConfirmer

type passwordConfirmer interface {
	Run(ctx context.Context, in ConfirmPasswordIn) (ConfirmPasswordOut, error)
}
