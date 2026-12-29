package auth

import (
	"context"
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type LoadTwoFactorSettings struct {
	secrets twoFactorSecretFinder
	codes   recoveryCodeLister
}

type LoadTwoFactorSettingsIn struct {
	UserID domain.UserID
}

type LoadTwoFactorSettingsOut struct {
	Enabled       bool
	RecoveryCodes []domain.RecoveryCode
}

func NewLoadTwoFactorSettings(secrets twoFactorSecretFinder, codes recoveryCodeLister) *LoadTwoFactorSettings {
	return &LoadTwoFactorSettings{secrets: secrets, codes: codes}
}

func (l *LoadTwoFactorSettings) Run(ctx context.Context, in LoadTwoFactorSettingsIn) (LoadTwoFactorSettingsOut, error) {
	_, enabled, err := l.secrets.Find(ctx, in.UserID)
	if err != nil {
		return LoadTwoFactorSettingsOut{}, fmt.Errorf("look up the two-factor secret of user %s: %w", in.UserID, err)
	}

	if !enabled {
		return LoadTwoFactorSettingsOut{Enabled: false, RecoveryCodes: nil}, nil
	}

	codes, err := l.codes.List(ctx, in.UserID)
	if err != nil {
		return LoadTwoFactorSettingsOut{}, fmt.Errorf("list the recovery codes of user %s: %w", in.UserID, err)
	}

	return LoadTwoFactorSettingsOut{Enabled: true, RecoveryCodes: codes}, nil
}
