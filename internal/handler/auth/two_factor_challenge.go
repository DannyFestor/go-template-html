package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/middleware"
	"github.com/DannyFestor/go-template-html/internal/request"
	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/validate"
	"github.com/DannyFestor/go-template-html/internal/view/layout"
	"github.com/DannyFestor/go-template-html/internal/view/twofactorchallenge"
	"github.com/DannyFestor/go-template-html/internal/web"
)

const (
	invalidTwoFactorCodeMessage = "The provided code is invalid."
	invalidRecoveryCodeMessage  = "The provided recovery code is invalid."
	loginExpiredMessage         = "Your login has expired. Please log in again."
)

type twoFactorChallenger interface {
	Run(ctx context.Context, in auth.ChallengeTwoFactorIn) (auth.ChallengeTwoFactorOut, error)
}

type challengeSessions interface {
	SignIn(w http.ResponseWriter, r *http.Request, user domain.User, token domain.RememberToken)
	Intended(ctx context.Context) string
	PendingLogin(ctx context.Context) (middleware.PendingLogin, bool)
	ClearPendingLogin(ctx context.Context)
}

type TwoFactorChallenge struct {
	appName   string
	responder *web.Responder
	challenge twoFactorChallenger
	sessions  challengeSessions
	limit     rateLimit
}

func NewTwoFactorChallenge(
	appName string,
	responder *web.Responder,
	challenge twoFactorChallenger,
	sessions challengeSessions,
	limit rateLimit,
) *TwoFactorChallenge {
	return &TwoFactorChallenge{
		appName:   appName,
		responder: responder,
		challenge: challenge,
		sessions:  sessions,
		limit:     limit,
	}
}

func (h *TwoFactorChallenge) Show(w http.ResponseWriter, r *http.Request) error {
	_, pending := h.sessions.PendingLogin(r.Context())
	if !pending {
		h.responder.Redirect(w, r, route.Login)

		return nil
	}

	form := twofactorchallenge.Form{
		Recovery: r.URL.Query().Has(route.TwoFactorChallengeRecoveryKey),
		Errors:   nil,
		Alert:    "",
	}

	return h.render(w, r, http.StatusOK, form)
}

func (h *TwoFactorChallenge) Store(w http.ResponseWriter, r *http.Request) error {
	err := r.ParseForm()
	if err != nil {
		return fmt.Errorf("parse the two-factor challenge form: %w", err)
	}

	pending, found := h.sessions.PendingLogin(r.Context())
	if !found {
		h.sessions.ClearPendingLogin(r.Context())
		h.responder.RedirectWithStatus(w, r, route.Login, loginExpiredMessage)

		return nil
	}

	attempt := request.ParseTwoFactorChallenge(r.PostForm)

	err = h.limit.Hit(r.Context(), string(pending.UserID))
	if err != nil {
		return h.refuse(w, r, err, attempt)
	}

	invalid := attempt.Validate()
	if len(invalid) > 0 {
		return h.render(w, r, http.StatusUnprocessableEntity, twofactorchallenge.Form{
			Recovery: attempt.Recovery,
			Errors:   invalid,
			Alert:    "",
		})
	}

	return h.complete(w, r, pending, attempt)
}

func (h *TwoFactorChallenge) complete(
	w http.ResponseWriter,
	r *http.Request,
	pending middleware.PendingLogin,
	attempt request.TwoFactorChallenge,
) error {
	challenged, err := h.challenge.Run(r.Context(), auth.ChallengeTwoFactorIn{
		UserID:       pending.UserID,
		Code:         attempt.Code,
		RecoveryCode: attempt.RecoveryCode,
		Remember:     pending.Remember,
	})

	switch {
	case errors.Is(err, auth.ErrInvalidTwoFactorCode):
		return h.render(w, r, http.StatusUnprocessableEntity, rejectedChallenge(attempt))
	case errors.Is(err, auth.ErrTwoFactorNotEnabled):
		h.sessions.ClearPendingLogin(r.Context())
		h.responder.RedirectWithStatus(w, r, route.Login, loginExpiredMessage)

		return nil
	case err != nil:
		return fmt.Errorf("pass the two-factor challenge: %w", err)
	}

	h.sessions.SignIn(w, r, challenged.User, challenged.RememberToken)
	h.responder.Redirect(w, r, h.sessions.Intended(r.Context()))

	return nil
}

func (h *TwoFactorChallenge) refuse(
	w http.ResponseWriter,
	r *http.Request,
	refusal error,
	attempt request.TwoFactorChallenge,
) error {
	form := twofactorchallenge.Form{Recovery: attempt.Recovery, Errors: nil, Alert: rateLimitedMessage}

	err := h.responder.RateLimited(w, r, refusal, h.page(form))
	if err != nil {
		return fmt.Errorf("refuse the two-factor challenge: %w", err)
	}

	return nil
}

func (h *TwoFactorChallenge) render(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form twofactorchallenge.Form,
) error {
	err := h.responder.Page(w, r, status, h.page(form))
	if err != nil {
		return fmt.Errorf("show the two-factor challenge page: %w", err)
	}

	return nil
}

func (h *TwoFactorChallenge) page(form twofactorchallenge.Form) web.Page {
	return web.Page{Layout: layout.KindPublic, Body: twofactorchallenge.Page(h.appName, form), Fragment: nil}
}

func rejectedChallenge(attempt request.TwoFactorChallenge) twofactorchallenge.Form {
	if attempt.Recovery {
		return twofactorchallenge.Form{
			Recovery: true,
			Errors:   validate.Errors{request.FieldRecoveryCode: invalidRecoveryCodeMessage},
			Alert:    "",
		}
	}

	return twofactorchallenge.Form{
		Recovery: false,
		Errors:   validate.Errors{request.FieldCode: invalidTwoFactorCodeMessage},
		Alert:    "",
	}
}
