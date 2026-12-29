package bootstrap

import (
	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/adapter/postgres"
	settingshandler "github.com/DannyFestor/go-template-html/internal/handler/settings"
	"github.com/DannyFestor/go-template-html/internal/web"
)

const passwordUpdateLimitName = "password-update"

func (a *WebApp) newPasswordSettings(config Config, services authServices) *settingshandler.Password {
	return settingshandler.NewPassword(
		a.Responder,
		auth.NewUpdatePassword(
			postgres.NewTransactor(a.pool),
			auth.NewConfirmPassword(a.Passwords),
			auth.NewChangePassword(a.Passwords, a.Users, a.RememberTokens),
		),
		services.authenticator,
		web.NewRateLimit(services.limiter, webLimit(passwordUpdateLimitName, config.RateLimits.PasswordUpdate)),
	)
}
