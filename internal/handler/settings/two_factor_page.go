package settings

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/middleware"
	"github.com/DannyFestor/go-template-html/internal/view/layout"
	"github.com/DannyFestor/go-template-html/internal/view/settings"
	"github.com/DannyFestor/go-template-html/internal/web"
)

var errTwoFactorWithoutUser = errors.New("no authenticated user, the auth middleware must wrap the handler")

func twoFactorUser(r *http.Request) (domain.User, error) {
	user, signedIn := middleware.AuthenticatedUser{}.CurrentUser(r.Context())
	if !signedIn {
		return domain.User{}, errTwoFactorWithoutUser
	}

	return user, nil
}

func renderTwoFactor(
	responder *web.Responder,
	w http.ResponseWriter,
	r *http.Request,
	status int,
	page settings.TwoFactor,
) error {
	web.SkipCompression(w)

	err := responder.Page(
		w,
		r,
		status,
		web.Page{Layout: layout.KindApp, Body: settings.TwoFactorPage(page), Fragment: nil},
	)
	if err != nil {
		return fmt.Errorf("show the two-factor authentication settings: %w", err)
	}

	return nil
}

func recoveryCodeTexts(codes []domain.RecoveryCode) []string {
	texts := make([]string, 0, len(codes))
	for _, code := range codes {
		texts = append(texts, string(code))
	}

	return texts
}
