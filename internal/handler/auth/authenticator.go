package auth

import (
	"context"

	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/middleware"
)

type pendingLogins interface {
	BeginPendingLogin(ctx context.Context, user domain.User, remember bool)
	PendingLogin(ctx context.Context) (middleware.PendingLogin, bool)
	ClearPendingLogin(ctx context.Context)
}

type authenticator interface {
	pendingLogins

	SignIn(ctx context.Context, user domain.User)
	SignOut(ctx context.Context)
	SignedIn(ctx context.Context) bool
	Intended(ctx context.Context) string
}
