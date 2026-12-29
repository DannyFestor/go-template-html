package bootstrap

import (
	"fmt"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/adapter/aesgcm"
	"github.com/DannyFestor/go-template-html/internal/adapter/appkey"
	"github.com/DannyFestor/go-template-html/internal/adapter/clock"
	"github.com/DannyFestor/go-template-html/internal/adapter/hmacdigest"
	"github.com/DannyFestor/go-template-html/internal/adapter/postgres"
	"github.com/DannyFestor/go-template-html/internal/adapter/qrcode"
	"github.com/DannyFestor/go-template-html/internal/adapter/recoverycode"
	"github.com/DannyFestor/go-template-html/internal/adapter/totp"
	settingshandler "github.com/DannyFestor/go-template-html/internal/handler/settings"
)

type twoFactorRoutes struct {
	settings *settingshandler.TwoFactorSettings
	setup    *settingshandler.TwoFactorSetup
}

func newTwoFactorSecretStore(pool *postgres.Pool, key AppKey) (*postgres.TwoFactorSecretStore, error) {
	encrypter, err := newEncrypter(key, appkey.PurposeTOTPSecret)
	if err != nil {
		return nil, err
	}

	return postgres.NewTwoFactorSecretStore(pool, encrypter), nil
}

func newRecoveryCodeStore(pool *postgres.Pool, key AppKey) (*postgres.RecoveryCodeStore, error) {
	encrypter, err := newEncrypter(key, appkey.PurposeRecoveryCode)
	if err != nil {
		return nil, err
	}

	digestKey, err := subkeyFor(key, appkey.PurposeRecoveryCodeDigest)
	if err != nil {
		return nil, err
	}

	return postgres.NewRecoveryCodeStore(pool, encrypter, hmacdigest.NewDigester(digestKey)), nil
}

func newEncrypter(key AppKey, purpose appkey.Purpose) (*aesgcm.Encrypter, error) {
	subkey, err := subkeyFor(key, purpose)
	if err != nil {
		return nil, err
	}

	encrypter, err := aesgcm.NewEncrypter(subkey)
	if err != nil {
		return nil, fmt.Errorf("encrypt for %s: %w", purpose, err)
	}

	return encrypter, nil
}

func (a *WebApp) newTwoFactorRoutes(config Config) (twoFactorRoutes, error) {
	var none twoFactorRoutes

	secretKey, err := newEncrypter(config.App.Key, appkey.PurposeTOTPSecret)
	if err != nil {
		return none, err
	}

	tokens := totp.NewSetupTokens(secretKey)
	transactor := postgres.NewTransactor(a.pool)
	regenerate := auth.NewRegenerateRecoveryCodes(
		transactor, a.TwoFactorSecrets, a.RecoveryCodes, recoverycode.Generator{}, a.RecoveryCodes,
	)
	present := auth.NewPresentTwoFactorSetup(config.App.Name, tokens, totp.Provisioner{}, qrcode.Encoder{})
	enable := auth.NewEnableTwoFactor(transactor, a.TwoFactorSecrets, a.TwoFactorSecrets, regenerate)

	return twoFactorRoutes{
		settings: settingshandler.NewTwoFactorSettings(
			a.Responder,
			auth.NewLoadTwoFactorSettings(a.TwoFactorSecrets, a.RecoveryCodes),
			auth.NewDisableTwoFactor(transactor, a.TwoFactorSecrets, a.RecoveryCodes),
			regenerate,
		),
		setup: settingshandler.NewTwoFactorSetup(
			a.Responder,
			auth.NewBeginTwoFactorSetup(a.TwoFactorSecrets, totp.Provisioner{}, tokens, present),
			present,
			auth.NewConfirmTwoFactor(
				a.TwoFactorSecrets, tokens, totp.NewAuthenticator(clock.System{}), enable,
			),
		),
	}, nil
}
