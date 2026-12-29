package route

const (
	Home               = "/"
	Healthz            = "/healthz"
	Readyz             = "/readyz"
	Assets             = "/assets/"
	Realtime           = "/ws"
	Login              = "/login"
	ForgotPassword     = "/forgot-password"
	ResetPassword      = "/reset-password"
	Register           = "/register"
	TwoFactorChallenge = "/two-factor-challenge"
	Logout             = "/logout"
	ConfirmPassword    = "/confirm-password"
	VerifyEmail        = "/verify-email"
	VerifyEmailLink    = VerifyEmail + "/{" + VerifyEmailUserID + "}/{" + VerifyEmailHash + "}"
	VerifyEmailUserID  = "id"
	VerifyEmailHash    = "hash"
	Dashboard          = "/dashboard"
	Settings           = "/settings"
	SettingsProfile    = Settings + "/profile"
	SettingsPassword   = Settings + "/password"
	SettingsTwoFactor  = Settings + "/two-factor"
	SettingsAppearance = Settings + "/appearance"
)

const (
	SettingsTwoFactorEnable        = SettingsTwoFactor + "/enable"
	SettingsTwoFactorConfirm       = SettingsTwoFactor + "/confirm"
	SettingsTwoFactorDisable       = SettingsTwoFactor + "/disable"
	SettingsTwoFactorRecoveryCodes = SettingsTwoFactor + "/recovery-codes"
)

const (
	ResetPasswordTokenParam       = "token"
	TwoFactorChallengeRecoveryKey = "recovery"
)
