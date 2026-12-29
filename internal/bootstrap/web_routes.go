package bootstrap

import (
	"net/http"

	"github.com/DannyFestor/go-template-html/internal/adapter/websocket"
	"github.com/DannyFestor/go-template-html/internal/asset"
	dashboardhandler "github.com/DannyFestor/go-template-html/internal/handler/dashboard"
	healthhandler "github.com/DannyFestor/go-template-html/internal/handler/health"
	homehandler "github.com/DannyFestor/go-template-html/internal/handler/home"
	realtimehandler "github.com/DannyFestor/go-template-html/internal/handler/realtime"
	settingshandler "github.com/DannyFestor/go-template-html/internal/handler/settings"
	"github.com/DannyFestor/go-template-html/internal/middleware"
	"github.com/DannyFestor/go-template-html/internal/route"
	"github.com/DannyFestor/go-template-html/internal/web"
)

type webRoutes struct {
	assets     *asset.Server
	responder  *web.Responder
	readiness  *healthhandler.Readiness
	auth       authRoutes
	appearance *settingshandler.Appearance
	twoFactor  twoFactorRoutes
	realtime   *realtimehandler.Socket[*websocket.Conn]
}

func newWebMux(routes webRoutes) *http.ServeMux {
	responder := routes.responder

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+route.Healthz, healthhandler.Liveness)
	mux.Handle("GET "+route.Readyz, routes.readiness)
	mux.Handle("GET "+route.Assets, routes.assets)
	mux.Handle("GET "+route.Realtime, responder.Handle(routes.realtime.Serve))
	mux.Handle("GET "+route.Home+"{$}", responder.Handle(homehandler.NewShow(responder).Serve))
	mountGuest(mux, routes)
	mux.Handle("POST "+route.Logout, routes.auth.requireUser(responder.Handle(routes.auth.logout.Serve)))
	mux.Handle("GET "+route.ConfirmPassword,
		routes.auth.requireUser(responder.Handle(routes.auth.confirmPassword.Show)))
	mux.Handle("POST "+route.ConfirmPassword,
		routes.auth.requireUser(responder.Handle(routes.auth.confirmPassword.Store)))
	mux.Handle("GET "+route.VerifyEmail,
		routes.auth.requireUser(responder.Handle(routes.auth.verificationNotice.Show)))
	mux.Handle("POST "+route.VerifyEmail,
		routes.auth.requireUser(responder.Handle(routes.auth.verificationNotice.Store)))
	mux.Handle("GET "+route.VerifyEmailLink,
		routes.auth.requireSignedLink(responder.Handle(routes.auth.verifyEmail.Serve)))
	mux.Handle("GET "+route.Dashboard,
		routes.auth.requireVerified(responder.Handle(dashboardhandler.NewShow(responder).Serve)))
	mountSettings(mux, routes)

	return mux
}

func mountGuest(mux *http.ServeMux, routes webRoutes) {
	responder := routes.responder
	guest := routes.auth.requireGuest

	mux.Handle("GET "+route.Register, guest(responder.Handle(routes.auth.register.Show)))
	mux.Handle("POST "+route.Register, guest(responder.Handle(routes.auth.register.Store)))
	mux.Handle("GET "+route.Login, guest(responder.Handle(routes.auth.login.Show)))
	mux.Handle("POST "+route.Login, guest(responder.Handle(routes.auth.login.Store)))
	mux.Handle("GET "+route.TwoFactorChallenge, guest(responder.Handle(routes.auth.twoFactorChallenge.Show)))
	mux.Handle("POST "+route.TwoFactorChallenge, guest(responder.Handle(routes.auth.twoFactorChallenge.Store)))
	mux.Handle("GET "+route.ForgotPassword, guest(responder.Handle(routes.auth.forgotPassword.Show)))
	mux.Handle("POST "+route.ForgotPassword, guest(responder.Handle(routes.auth.forgotPassword.Store)))
	mux.Handle("GET "+route.ResetPassword,
		middleware.NoReferrer(guest(responder.Handle(routes.auth.resetPassword.Show))))
	mux.Handle("POST "+route.ResetPassword, guest(responder.Handle(routes.auth.resetPassword.Store)))
}

func mountSettings(mux *http.ServeMux, routes webRoutes) {
	responder := routes.responder
	confirmed := routes.auth.requirePasswordConfirmation

	mux.Handle("GET "+route.SettingsAppearance, routes.auth.requireUser(responder.Handle(routes.appearance.Show)))
	mux.Handle("POST "+route.SettingsAppearance, routes.auth.requireUser(responder.Handle(routes.appearance.Update)))
	mux.Handle("GET "+route.SettingsTwoFactor, confirmed(responder.Handle(routes.twoFactor.settings.Show)))
	mux.Handle("POST "+route.SettingsTwoFactorEnable, confirmed(responder.Handle(routes.twoFactor.setup.Enable)))
	mux.Handle("POST "+route.SettingsTwoFactorConfirm, confirmed(responder.Handle(routes.twoFactor.setup.Confirm)))
	mux.Handle("POST "+route.SettingsTwoFactorDisable, confirmed(responder.Handle(routes.twoFactor.settings.Disable)))
	mux.Handle("POST "+route.SettingsTwoFactorRecoveryCodes,
		confirmed(responder.Handle(routes.twoFactor.settings.RegenerateRecoveryCodes)))
}
