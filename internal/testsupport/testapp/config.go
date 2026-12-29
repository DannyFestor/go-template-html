package testapp

import (
	"crypto/rand"
	"encoding/base64"
	"log/slog"
	"net/url"
	"time"

	"github.com/DannyFestor/go-template-html/internal/adapter/smtp"
	"github.com/DannyFestor/go-template-html/internal/bootstrap"
	"github.com/DannyFestor/go-template-html/internal/testsupport/testdb"
	"github.com/DannyFestor/go-template-html/internal/testsupport/testvalkey"
)

const (
	MaxBodyBytes      = 1 << 20
	RateLimitAttempts = 5
	maxConnsPerServer = 4
	jobConcurrency    = 1
	statementTimeout  = 5 * time.Second
	sessionLifetime   = time.Hour
	rememberLifetime  = 24 * time.Hour

	twoFactorChallengeTimeout = 5 * time.Minute
	argon2MinimumKiBPerLane   = 8
	appKeyBytes               = 32
	smtpSubmissionPort        = 587
)

func Config(name string, database testdb.Database, valkey testvalkey.Instance) bootstrap.Config {
	return bootstrap.Config{
		App: bootstrap.App{
			Name:            name,
			Env:             bootstrap.EnvironmentProduction,
			URL:             appURL(),
			Key:             randomAppKey(),
			ShutdownTimeout: time.Second,
		},
		HTTP: bootstrap.HTTP{
			Addr:               "",
			ReadHeaderTimeout:  time.Second,
			ReadTimeout:        time.Second,
			WriteTimeout:       time.Second,
			IdleTimeout:        time.Second,
			MaxBodyBytes:       MaxBodyBytes,
			ReadinessCacheTTL:  time.Second,
			CSRFTrustedOrigins: nil,
			TrustedProxies:     nil,
		},
		DB:     dbConfig(database),
		Valkey: valkeyConfig(valkey),
		Session: bootstrap.Session{
			IdleLifetime:                sessionLifetime,
			AbsoluteLifetime:            sessionLifetime,
			RememberLifetime:            rememberLifetime,
			PasswordConfirmationTimeout: sessionLifetime,
			TwoFactorChallengeTimeout:   twoFactorChallengeTimeout,
		},
		PasswordHashing: cheapestPasswordHashing(),
		SignedURL:       bootstrap.SignedURL{TTL: time.Hour, EmailVerificationTTL: time.Hour},
		PasswordReset:   bootstrap.PasswordReset{TTL: time.Hour},
		RateLimits:      rateLimits(),
		Queue: bootstrap.Queue{
			Concurrency:     jobConcurrency,
			PollInterval:    time.Second,
			FailedRetention: time.Hour,
		},
		Mail: unreachableMail(),
		Log:  bootstrap.Log{Level: slog.LevelInfo},
	}
}

func rateLimits() bootstrap.RateLimits {
	return bootstrap.RateLimits{
		Registration:         perMinute(RateLimitAttempts),
		Login:                perMinute(RateLimitAttempts),
		PasswordConfirmation: perMinute(RateLimitAttempts),
		ForgotPassword:       perMinute(RateLimitAttempts),
		ForgotPasswordEmail:  perMinute(1),
		ResetPassword:        perMinute(RateLimitAttempts),
		VerificationResend:   perMinute(RateLimitAttempts),
		VerificationLink:     perMinute(RateLimitAttempts),
		TwoFactorChallenge:   perMinute(RateLimitAttempts),
	}
}

func perMinute(attempts int) bootstrap.RateLimit {
	return bootstrap.RateLimit{MaxAttempts: attempts, Window: time.Minute}
}

func unreachableMail() bootstrap.Mail {
	return bootstrap.Mail{
		Host:        "mail.invalid",
		Port:        smtpSubmissionPort,
		Username:    "",
		Password:    bootstrap.Secret(""),
		Encryption:  smtp.EncryptionNone,
		FromAddress: "test@example.test",
	}
}

func cheapestPasswordHashing() bootstrap.PasswordHashing {
	return bootstrap.PasswordHashing{MemoryKiB: argon2MinimumKiBPerLane, Iterations: 1, Parallelism: 1}
}

func randomAppKey() bootstrap.AppKey {
	return bootstrap.AppKey{Secret: bootstrap.Secret(base64.StdEncoding.EncodeToString(randomBytes(appKeyBytes)))}
}

func randomBytes(size int) []byte {
	random := make([]byte, size)
	_, _ = rand.Read(random)

	return random
}

func appURL() url.URL {
	return url.URL{
		Scheme:      "http",
		Opaque:      "",
		User:        nil,
		Host:        "127.0.0.1",
		Path:        "",
		RawPath:     "",
		OmitHost:    false,
		ForceQuery:  false,
		RawQuery:    "",
		Fragment:    "",
		RawFragment: "",
	}
}

func dbConfig(database testdb.Database) bootstrap.DB {
	return bootstrap.DB{
		Host:                     database.Host,
		Port:                     database.Port,
		User:                     database.User,
		Password:                 bootstrap.Secret(database.Password),
		Name:                     database.Name,
		Schema:                   database.Schema,
		IdleInTransactionTimeout: time.Minute,
		MaxConnLifetime:          time.Hour,
		MaxConnLifetimeJitter:    time.Minute,
		MaxConnIdleTime:          time.Minute,
		ConnectTimeout:           time.Second,
		Web: bootstrap.WebDB{
			MaxConns:         maxConnsPerServer,
			MinConns:         0,
			StatementTimeout: statementTimeout,
		},
		Worker: bootstrap.WorkerDB{MaxConns: maxConnsPerServer},
	}
}

func valkeyConfig(valkey testvalkey.Instance) bootstrap.Valkey {
	return bootstrap.Valkey{
		Host:      valkey.Host,
		Port:      valkey.Port,
		Password:  bootstrap.Secret(""),
		KeyPrefix: valkey.KeyPrefix,
	}
}
