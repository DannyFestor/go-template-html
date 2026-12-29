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
	profileUpdatedMessage = "Profile updated."
	profileEmailMessage   = "Profile updated. A verification link has been sent to your new email address."
)

type profileUpdater interface {
	Run(ctx context.Context, in auth.UpdateProfileIn) (auth.UpdateProfileOut, error)
}

type Profile struct {
	responder *web.Responder
	updater   profileUpdater
}

func NewProfile(responder *web.Responder, updater profileUpdater) *Profile {
	return &Profile{responder: responder, updater: updater}
}

func (h *Profile) Show(w http.ResponseWriter, r *http.Request) error {
	user := signedInUser(r)

	return h.render(w, r, http.StatusOK, settings.ProfileForm{Name: user.Name, Email: user.Email, Errors: nil})
}

func (h *Profile) Update(w http.ResponseWriter, r *http.Request) error {
	err := r.ParseForm()
	if err != nil {
		return fmt.Errorf("parse the profile form: %w", err)
	}

	profile := request.ParseProfile(r.PostForm)

	invalid := profile.Validate()
	if len(invalid) > 0 {
		return h.render(w, r, http.StatusUnprocessableEntity, refilled(profile, invalid))
	}

	return h.save(w, r, profile)
}

func (h *Profile) save(w http.ResponseWriter, r *http.Request, profile request.Profile) error {
	updated, err := h.updater.Run(r.Context(), auth.UpdateProfileIn{
		User:  signedInUser(r),
		Name:  profile.Name,
		Email: profile.Email,
	})
	if errors.Is(err, domain.ErrEmailTaken) {
		taken := validate.Errors{request.FieldEmail: request.EmailTakenMessage}

		return h.render(w, r, http.StatusUnprocessableEntity, refilled(profile, taken))
	}

	if err != nil {
		return fmt.Errorf("update the profile: %w", err)
	}

	h.responder.RedirectWithStatus(w, r, route.SettingsProfile, statusFor(updated))

	return nil
}

func (h *Profile) render(w http.ResponseWriter, r *http.Request, status int, form settings.ProfileForm) error {
	page := web.Page{Layout: layout.KindApp, Body: settings.Profile(form), Fragment: nil}

	err := h.responder.Page(w, r, status, page)
	if err != nil {
		return fmt.Errorf("show the profile settings: %w", err)
	}

	return nil
}

func signedInUser(r *http.Request) domain.User {
	user, _ := middleware.AuthenticatedUser{}.CurrentUser(r.Context())

	return user
}

func refilled(profile request.Profile, invalid validate.Errors) settings.ProfileForm {
	return settings.ProfileForm{Name: profile.Name, Email: profile.Email, Errors: invalid}
}

func statusFor(updated auth.UpdateProfileOut) string {
	if updated.EmailChanged {
		return profileEmailMessage
	}

	return profileUpdatedMessage
}
