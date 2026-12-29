package bootstrap

import (
	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/adapter/clock"
	"github.com/DannyFestor/go-template-html/internal/adapter/postgres"
	"github.com/DannyFestor/go-template-html/internal/adapter/totp"
	authhandler "github.com/DannyFestor/go-template-html/internal/handler/auth"
	"github.com/DannyFestor/go-template-html/internal/web"
)

const twoFactorChallengeLimitName = "two-factor-challenge"

func (a *WebApp) newTwoFactorChallenge(config Config, services authServices) *authhandler.TwoFactorChallenge {
	spender := auth.NewSpendTwoFactorCredential(
		a.TwoFactorSecrets,
		totp.NewAuthenticator(clock.System{}),
		a.TwoFactorSecrets,
		a.RecoveryCodes,
	)

	return authhandler.NewTwoFactorChallenge(
		config.App.Name,
		a.Responder,
		auth.NewChallengeTwoFactor(postgres.NewTransactor(a.pool), spender, a.Users, services.rememberDevice),
		services.sessions,
		web.NewRateLimit(services.limiter, webLimit(twoFactorChallengeLimitName, config.RateLimits.TwoFactorChallenge)),
	)
}
