package settings

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/view/settings"
	"github.com/DannyFestor/go-template-html/internal/web"
)

const (
	twoFactorDisabledMessage        = "Two-factor authentication is disabled."
	recoveryCodesRegeneratedMessage = "Your recovery codes have been regenerated."
)

type twoFactorSettingsLoader interface {
	Run(ctx context.Context, in auth.LoadTwoFactorSettingsIn) (auth.LoadTwoFactorSettingsOut, error)
}

type twoFactorDisabler interface {
	Run(ctx context.Context, in auth.DisableTwoFactorIn) (auth.DisableTwoFactorOut, error)
}

type recoveryCodesRegenerator interface {
	Run(ctx context.Context, in auth.RegenerateRecoveryCodesIn) (auth.RegenerateRecoveryCodesOut, error)
}

type TwoFactorSettings struct {
	responder  *web.Responder
	load       twoFactorSettingsLoader
	disable    twoFactorDisabler
	regenerate recoveryCodesRegenerator
}

func NewTwoFactorSettings(
	responder *web.Responder,
	load twoFactorSettingsLoader,
	disable twoFactorDisabler,
	regenerate recoveryCodesRegenerator,
) *TwoFactorSettings {
	return &TwoFactorSettings{responder: responder, load: load, disable: disable, regenerate: regenerate}
}

func (h *TwoFactorSettings) Show(w http.ResponseWriter, r *http.Request) error {
	user, err := twoFactorUser(r)
	if err != nil {
		return err
	}

	loaded, err := h.load.Run(r.Context(), auth.LoadTwoFactorSettingsIn{UserID: user.ID})
	if err != nil {
		return fmt.Errorf("load the two-factor authentication settings: %w", err)
	}

	return renderTwoFactor(h.responder, w, r, http.StatusOK, settings.TwoFactor{
		Enabled:           loaded.Enabled,
		Setup:             nil,
		RecoveryCodes:     recoveryCodeTexts(loaded.RecoveryCodes),
		RecoveryCodeTotal: domain.RecoveryCodeSetSize,
		Errors:            nil,
	})
}

func (h *TwoFactorSettings) Disable(w http.ResponseWriter, r *http.Request) error {
	user, err := twoFactorUser(r)
	if err != nil {
		return err
	}

	_, err = h.disable.Run(r.Context(), auth.DisableTwoFactorIn{UserID: user.ID})
	if err != nil {
		return fmt.Errorf("disable two-factor authentication: %w", err)
	}

	h.responder.RedirectWithStatus(w, r, route.SettingsTwoFactor, twoFactorDisabledMessage)

	return nil
}

func (h *TwoFactorSettings) RegenerateRecoveryCodes(w http.ResponseWriter, r *http.Request) error {
	user, err := twoFactorUser(r)
	if err != nil {
		return err
	}

	_, err = h.regenerate.Run(r.Context(), auth.RegenerateRecoveryCodesIn{UserID: user.ID})
	if errors.Is(err, auth.ErrTwoFactorNotEnabled) {
		h.responder.Redirect(w, r, route.SettingsTwoFactor)

		return nil
	}

	if err != nil {
		return fmt.Errorf("regenerate the recovery codes: %w", err)
	}

	h.responder.RedirectWithStatus(w, r, route.SettingsTwoFactor, recoveryCodesRegeneratedMessage)

	return nil
}
