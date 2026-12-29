package settings

import (
	"context"
	"fmt"
	"net/http"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/web"
)

type accountDeleter interface {
	Run(ctx context.Context, in auth.DeleteAccountIn) (auth.DeleteAccountOut, error)
}

type sessionEnder interface {
	SignOut(w http.ResponseWriter, r *http.Request) error
}

type DeleteAccount struct {
	responder *web.Responder
	deleter   accountDeleter
	sessions  sessionEnder
}

func NewDeleteAccount(responder *web.Responder, deleter accountDeleter, sessions sessionEnder) *DeleteAccount {
	return &DeleteAccount{responder: responder, deleter: deleter, sessions: sessions}
}

func (h *DeleteAccount) Serve(w http.ResponseWriter, r *http.Request) error {
	_, err := h.deleter.Run(r.Context(), auth.DeleteAccountIn{UserID: signedInUser(r).ID})
	if err != nil {
		return fmt.Errorf("delete the account: %w", err)
	}

	err = h.sessions.SignOut(w, r)
	if err != nil {
		return fmt.Errorf("sign the deleted user out: %w", err)
	}

	h.responder.Redirect(w, r, route.Home)

	return nil
}
