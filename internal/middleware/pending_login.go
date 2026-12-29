package middleware

import (
	"context"
	"time"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

type PendingLogin struct {
	UserID    domain.UserID
	Remember  bool
	StartedAt time.Time
}

type PendingLogins struct {
	clock   clock
	timeout time.Duration
	session Session
}

func NewPendingLogins(clock clock, timeout time.Duration) *PendingLogins {
	return &PendingLogins{clock: clock, timeout: timeout, session: Session{}}
}

func (p *PendingLogins) Begin(ctx context.Context, userID domain.UserID, remember bool) {
	p.session.BeginPendingLogin(ctx, userID, remember, p.clock.Now())
}

func (p *PendingLogins) Current(ctx context.Context) (PendingLogin, bool) {
	pending, found := p.session.PendingLogin(ctx)
	if !found || !p.clock.Now().Before(pending.StartedAt.Add(p.timeout)) {
		var none PendingLogin

		return none, false
	}

	return pending, true
}

func (p *PendingLogins) Clear(ctx context.Context) {
	p.session.ClearPendingLogin(ctx)
}
