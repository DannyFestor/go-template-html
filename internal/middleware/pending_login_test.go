package middleware_test

import (
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/DannyFestor/go-template-html/internal/domain"
	"github.com/DannyFestor/go-template-html/internal/middleware"
)

const pendingLoginTimeout = 5 * time.Minute

type pendingLoginApp struct {
	*sessionApp

	pending *middleware.PendingLogins
}

func newPendingLoginApp() *pendingLoginApp {
	sessions := newSessionApp()

	return &pendingLoginApp{
		sessionApp: sessions,
		pending:    middleware.NewPendingLogins(sessions.clock, pendingLoginTimeout),
	}
}

func (a *pendingLoginApp) begin(t *testing.T, remember bool, cookie *http.Cookie) *http.Cookie {
	t.Helper()

	return a.serve(t, func(w http.ResponseWriter, r *http.Request) {
		a.pending.Begin(r.Context(), domain.UserID(userID), remember)
		w.WriteHeader(http.StatusNoContent)
	}, cookie).cookie(t)
}

func (a *pendingLoginApp) current(t *testing.T, cookie *http.Cookie) string {
	t.Helper()

	return a.serve(t, func(w http.ResponseWriter, r *http.Request) {
		pending, found := a.pending.Current(r.Context())
		if !found {
			_, _ = io.WriteString(w, "none")

			return
		}

		_, _ = fmt.Fprintf(w, "%s remember=%t", pending.UserID, pending.Remember)
	}, cookie).body
}

func (a *pendingLoginApp) clear(t *testing.T, cookie *http.Cookie) {
	t.Helper()

	a.serve(t, func(w http.ResponseWriter, r *http.Request) {
		a.pending.Clear(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}, cookie)
}

func TestAPendingLoginNamesItsUserAndWhetherToRememberTheDevice(t *testing.T) {
	t.Parallel()

	app := newPendingLoginApp()

	assert.Equal(t, userID+" remember=true", app.current(t, app.begin(t, true, nil)))
	assert.Equal(t, userID+" remember=false", app.current(t, app.begin(t, false, nil)))
}

func TestAPendingLoginIsNotASignedInUser(t *testing.T) {
	t.Parallel()

	app := newPendingLoginApp()
	cookie := app.begin(t, false, nil)

	assert.Equal(t, "guest ", app.serve(t, showingTheUser, cookie).body)
}

func TestAGuestHasNoPendingLogin(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "none", newPendingLoginApp().current(t, nil))
}

func TestAPendingLoginLastsUntilItsTimeout(t *testing.T) {
	t.Parallel()

	app := newPendingLoginApp()
	cookie := app.begin(t, false, nil)

	app.clock.now = app.clock.now.Add(pendingLoginTimeout - time.Nanosecond)
	assert.Equal(t, userID+" remember=false", app.current(t, cookie))

	app.clock.now = app.clock.now.Add(time.Nanosecond)
	assert.Equal(t, "none", app.current(t, cookie))
}

func TestBeginningAPendingLoginReplacesTheSessionToken(t *testing.T) {
	t.Parallel()

	app := newPendingLoginApp()
	first := app.begin(t, false, nil)

	second := app.begin(t, false, first)

	assert.NotEqual(t, first.Value, second.Value)
	assert.Equal(t, "none", app.current(t, first))
}

func TestBeginningAPendingLoginAgainRestartsItsTimeout(t *testing.T) {
	t.Parallel()

	app := newPendingLoginApp()
	cookie := app.begin(t, false, nil)

	app.clock.now = app.clock.now.Add(pendingLoginTimeout - time.Minute)
	cookie = app.begin(t, false, cookie)

	app.clock.now = app.clock.now.Add(pendingLoginTimeout - time.Minute)
	assert.Equal(t, userID+" remember=false", app.current(t, cookie))
}

func TestSigningInEndsThePendingLogin(t *testing.T) {
	t.Parallel()

	app := newPendingLoginApp()
	pending := app.begin(t, false, nil)

	signedIn := app.serve(t, signingIn, pending).cookie(t)

	assert.Equal(t, "none", app.current(t, signedIn))
	assert.Equal(t, userID+" "+fingerprint, app.serve(t, showingTheUser, signedIn).body)
}

func TestClearingAPendingLoginEndsIt(t *testing.T) {
	t.Parallel()

	app := newPendingLoginApp()
	cookie := app.begin(t, false, nil)

	app.clear(t, cookie)

	assert.Equal(t, "none", app.current(t, cookie))
}
