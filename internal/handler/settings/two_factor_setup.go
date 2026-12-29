package settings

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/request"
	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/validate"
	"github.com/DannyFestor/go-template-html/internal/view/settings"
	"github.com/DannyFestor/go-template-html/internal/web"
)

const (
	twoFactorEnabledMessage      = "Two-factor authentication is enabled."
	twoFactorSetupExpiredMessage = "The setup could not be completed. Start again."
	invalidTwoFactorCodeMessage  = "The provided code is invalid."
)

type twoFactorSetupBeginner interface {
	Run(ctx context.Context, in auth.BeginTwoFactorSetupIn) (auth.BeginTwoFactorSetupOut, error)
}

type twoFactorSetupPresenter interface {
	Run(ctx context.Context, in auth.PresentTwoFactorSetupIn) (auth.PresentTwoFactorSetupOut, error)
}

type twoFactorConfirmer interface {
	Run(ctx context.Context, in auth.ConfirmTwoFactorIn) (auth.ConfirmTwoFactorOut, error)
}

type TwoFactorSetup struct {
	responder *web.Responder
	begin     twoFactorSetupBeginner
	present   twoFactorSetupPresenter
	confirm   twoFactorConfirmer
}

func NewTwoFactorSetup(
	responder *web.Responder,
	begin twoFactorSetupBeginner,
	present twoFactorSetupPresenter,
	confirm twoFactorConfirmer,
) *TwoFactorSetup {
	return &TwoFactorSetup{responder: responder, begin: begin, present: present, confirm: confirm}
}

func (h *TwoFactorSetup) Enable(w http.ResponseWriter, r *http.Request) error {
	user, err := twoFactorUser(r)
	if err != nil {
		return err
	}

	begun, err := h.begin.Run(r.Context(), auth.BeginTwoFactorSetupIn{User: user})
	if errors.Is(err, auth.ErrTwoFactorAlreadyEnabled) {
		h.responder.Redirect(w, r, route.SettingsTwoFactor)

		return nil
	}

	if err != nil {
		return fmt.Errorf("begin the two-factor authentication setup: %w", err)
	}

	return h.renderSetup(w, r, http.StatusOK, setupView(begun), nil)
}

func (h *TwoFactorSetup) Confirm(w http.ResponseWriter, r *http.Request) error {
	err := r.ParseForm()
	if err != nil {
		return fmt.Errorf("parse the two-factor confirmation form: %w", err)
	}

	user, err := twoFactorUser(r)
	if err != nil {
		return err
	}

	attempt := request.ParseConfirmTwoFactor(r.PostForm)

	invalid := attempt.Validate()
	if len(invalid) > 0 {
		return h.retry(w, r, user, attempt.Token, invalid)
	}

	_, err = h.confirm.Run(
		r.Context(),
		auth.ConfirmTwoFactorIn{UserID: user.ID, Token: attempt.Token, Code: attempt.Code},
	)

	return h.afterConfirm(w, r, user, attempt.Token, err)
}

func (h *TwoFactorSetup) afterConfirm(
	w http.ResponseWriter,
	r *http.Request,
	user domain.User,
	token string,
	confirmErr error,
) error {
	switch {
	case confirmErr == nil:
		h.responder.RedirectWithStatus(w, r, route.SettingsTwoFactor, twoFactorEnabledMessage)

		return nil
	case errors.Is(confirmErr, auth.ErrInvalidTwoFactorCode):
		return h.retry(w, r, user, token, validate.Errors{request.FieldCode: invalidTwoFactorCodeMessage})
	case errors.Is(confirmErr, auth.ErrInvalidSetupToken):
		h.responder.RedirectWithStatus(w, r, route.SettingsTwoFactor, twoFactorSetupExpiredMessage)

		return nil
	case errors.Is(confirmErr, auth.ErrTwoFactorAlreadyEnabled):
		h.responder.Redirect(w, r, route.SettingsTwoFactor)

		return nil
	}

	return fmt.Errorf("confirm two-factor authentication: %w", confirmErr)
}

func (h *TwoFactorSetup) retry(
	w http.ResponseWriter,
	r *http.Request,
	user domain.User,
	token string,
	invalid validate.Errors,
) error {
	presented, err := h.present.Run(r.Context(), auth.PresentTwoFactorSetupIn{Account: user.Email, Token: token})
	if errors.Is(err, auth.ErrInvalidSetupToken) {
		h.responder.RedirectWithStatus(w, r, route.SettingsTwoFactor, twoFactorSetupExpiredMessage)

		return nil
	}

	if err != nil {
		return fmt.Errorf("present the two-factor authentication setup again: %w", err)
	}

	return h.renderSetup(
		w,
		r,
		http.StatusUnprocessableEntity,
		setupView(auth.BeginTwoFactorSetupOut(presented)),
		invalid,
	)
}

func (h *TwoFactorSetup) renderSetup(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	setup settings.TwoFactorSetup,
	errs validate.Errors,
) error {
	return renderTwoFactor(h.responder, w, r, status, settings.TwoFactor{
		Enabled:           false,
		Setup:             &setup,
		RecoveryCodes:     nil,
		RecoveryCodeTotal: domain.RecoveryCodeSetSize,
		Errors:            errs,
	})
}

func setupView(begun auth.BeginTwoFactorSetupOut) settings.TwoFactorSetup {
	return settings.TwoFactorSetup{Token: begun.Token, SetupKey: begun.SetupKey, QRCode: begun.QRCode}
}
