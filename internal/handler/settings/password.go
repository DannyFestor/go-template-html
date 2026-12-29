package settings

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
	"github.com/DannyFestor/go-template-html/internal/view/settings"
	"github.com/DannyFestor/go-template-html/internal/web"
)

const (
	passwordUpdatedMessage     = "Your password has been updated."
	incorrectCurrentPassword   = "The current password is incorrect."
	passwordRateLimitedMessage = "Too many attempts. Please try again later."
)

var errNoAuthenticatedUser = errors.New("no authenticated user, the auth middleware must wrap the handler")

type passwordUpdater interface {
	Run(ctx context.Context, in auth.UpdatePasswordIn) (auth.UpdatePasswordOut, error)
}

type sessionRenewer interface {
	SignIn(ctx context.Context, user domain.User)
}

type rateLimit interface {
	Hit(ctx context.Context, key string) error
}

type Password struct {
	responder *web.Responder
	update    passwordUpdater
	session   sessionRenewer
	limit     rateLimit
}

func NewPassword(responder *web.Responder, update passwordUpdater, session sessionRenewer, limit rateLimit) *Password {
	return &Password{responder: responder, update: update, session: session, limit: limit}
}

func (h *Password) Show(w http.ResponseWriter, r *http.Request) error {
	return h.render(w, r, http.StatusOK, settings.PasswordForm{Errors: nil, Alert: ""})
}

func (h *Password) Update(w http.ResponseWriter, r *http.Request) error {
	err := r.ParseForm()
	if err != nil {
		return fmt.Errorf("parse the password form: %w", err)
	}

	user, signedIn := middleware.AuthenticatedUser{}.CurrentUser(r.Context())
	if !signedIn {
		return errNoAuthenticatedUser
	}

	err = h.limit.Hit(r.Context(), string(user.ID))
	if err != nil {
		return h.refuse(w, r, err)
	}

	attempt := request.ParsePasswordUpdate(r.PostForm)

	invalid := attempt.Validate()
	if len(invalid) > 0 {
		return h.render(w, r, http.StatusUnprocessableEntity, settings.PasswordForm{Errors: invalid, Alert: ""})
	}

	return h.updateAndRenewSession(w, r, user, attempt)
}

func (h *Password) updateAndRenewSession(
	w http.ResponseWriter,
	r *http.Request,
	user domain.User,
	attempt request.PasswordUpdate,
) error {
	out, err := h.update.Run(r.Context(), auth.UpdatePasswordIn{
		User:            user,
		CurrentPassword: attempt.CurrentPassword,
		NewPassword:     attempt.Password,
	})
	if errors.Is(err, auth.ErrIncorrectPassword) {
		incorrect := validate.Errors{request.FieldCurrentPassword: incorrectCurrentPassword}

		return h.render(w, r, http.StatusUnprocessableEntity, settings.PasswordForm{Errors: incorrect, Alert: ""})
	}

	if err != nil {
		return fmt.Errorf("update the password: %w", err)
	}

	h.session.SignIn(r.Context(), out.User)
	h.responder.RedirectWithStatus(w, r, route.SettingsPassword, passwordUpdatedMessage)

	return nil
}

func (h *Password) refuse(w http.ResponseWriter, r *http.Request, refusal error) error {
	form := settings.PasswordForm{Errors: nil, Alert: passwordRateLimitedMessage}

	err := h.responder.RateLimited(w, r, refusal, h.page(form))
	if err != nil {
		return fmt.Errorf("refuse the password update: %w", err)
	}

	return nil
}

func (h *Password) render(w http.ResponseWriter, r *http.Request, status int, form settings.PasswordForm) error {
	err := h.responder.Page(w, r, status, h.page(form))
	if err != nil {
		return fmt.Errorf("show the password settings: %w", err)
	}

	return nil
}

func (h *Password) page(form settings.PasswordForm) web.Page {
	return web.Page{Layout: layout.KindApp, Body: settings.Password(form), Fragment: nil}
}
