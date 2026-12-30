// Package prototype serves the data of the website's /prototype page, which
// has a login of its own.
package prototype

import (
	"crypto/subtle"
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/config"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"golang.org/x/crypto/bcrypt"
)

const (
	cookieName    = "voidlink-prototype"
	cookiePath    = "/v1/prototype"
	sessionExpiry = 12 * time.Hour

	// Wrong logins are counted for everyone together. The server only sees the
	// address of the proxy in front of it, and headers with others can be made up.
	maxFailedLogins    = 5
	failedLoginsWindow = 15 * time.Minute
	maxLoginBodySize   = 4 * 1024
)

type login struct {
	config.PrototypeConfig
	expiresAt time.Time
}

type PrototypeHandler struct {
	loadConfig    func() (config.PrototypeConfig, error)
	secureCookies bool
	now           func() time.Time

	mu           sync.Mutex
	failedLogins []time.Time
	// By the hash of the key in the cookie. A restart logs everyone out.
	logins map[string]login
}

func NewPrototypeHandler(loadConfig func() (config.PrototypeConfig, error), secureCookies bool) *PrototypeHandler {
	return &PrototypeHandler{
		loadConfig:    loadConfig,
		secureCookies: secureCookies,
		now:           time.Now,
		logins:        map[string]login{},
	}
}

// LimitLoginBody goes in front of HandleLogin, as anyone can call it.
func LimitLoginBody(next handler.HandlerFunc) handler.HandlerFunc {
	return func(c *handler.Context) error {
		c.LimitBody(maxLoginBodySize)
		return next(c)
	}
}

func (h *PrototypeHandler) HandleLogin(c *handler.Context, req wire.PrototypeLoginRequest) (*wire.PrototypeLoginResponse, error) {
	conf, err := h.config()
	if err != nil {
		return nil, err
	}

	// Checking passwords is slow on purpose, so only one is checked at a time.
	h.mu.Lock()
	defer h.mu.Unlock()

	now := h.now()
	for len(h.failedLogins) > 0 && now.Sub(h.failedLogins[0]) >= failedLoginsWindow {
		h.failedLogins = h.failedLogins[1:]
	}
	if len(h.failedLogins) >= maxFailedLogins {
		return nil, handler.ErrRateLimit("Too many wrong logins. Try again in 15 minutes.")
	}

	// Both are always checked, so the time it takes doesn't tell which is wrong.
	passwordErr := bcrypt.CompareHashAndPassword([]byte(conf.PasswordHash), []byte(req.Password))
	usernameOK := subtle.ConstantTimeCompare([]byte(conf.Username), []byte(req.Username)) == 1
	if passwordErr != nil || !usernameOK {
		h.failedLogins = append(h.failedLogins, now)
		return nil, handler.ErrUnauthorized("wrong_login", "The username or password is wrong.")
	}
	h.failedLogins = nil

	for keyHash, l := range h.logins {
		if !now.Before(l.expiresAt) {
			delete(h.logins, keyHash)
		}
	}
	key := util.SecureKey()
	h.logins[util.HashKey(key)] = login{PrototypeConfig: conf, expiresAt: now.Add(sessionExpiry)}
	c.SetCookie(h.cookie(key, int(sessionExpiry.Seconds())))
	return &wire.PrototypeLoginResponse{}, nil
}

func (h *PrototypeHandler) HandleLogout(c *handler.Context) (*wire.PrototypeLogoutResponse, error) {
	h.mu.Lock()
	delete(h.logins, util.HashKey(c.Cookie(cookieName)))
	h.mu.Unlock()

	c.SetCookie(h.cookie("", -1))
	return &wire.PrototypeLogoutResponse{}, nil
}

// RequireLogin has to be in front of everything the page shows. The page's own
// code is public, like that of the whole website.
func (h *PrototypeHandler) RequireLogin(next handler.HandlerFunc) handler.HandlerFunc {
	return func(c *handler.Context) error {
		c.SetHeader("Cache-Control", "no-store")

		conf, err := h.config()
		if err != nil {
			return err
		}

		h.mu.Lock()
		l, ok := h.logins[util.HashKey(c.Cookie(cookieName))]
		h.mu.Unlock()
		// A new username or password ends the logins with the old one.
		if !ok || !h.now().Before(l.expiresAt) || l.PrototypeConfig != conf {
			return handler.ErrUnauthorized("login_required", "Log in to see this page.")
		}
		return next(c)
	}
}

func (h *PrototypeHandler) HandleGet(c *handler.Context) (*wire.PrototypeGetResponse, error) {
	return demoUsage(h.now()), nil
}

func (h *PrototypeHandler) config() (config.PrototypeConfig, error) {
	conf, err := h.loadConfig()
	if err != nil {
		return conf, fmt.Errorf("failed to load the prototype login: %w", err)
	}
	if !conf.IsSet() {
		return conf, handler.ErrForbidden("login_not_set", "This page is locked until its login is set on the server.")
	}
	return conf, nil
}

func (h *PrototypeHandler) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     cookiePath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteStrictMode,
	}
}

// demoUsage is made-up usage for every day of the month, as two waves.
func demoUsage(now time.Time) *wire.PrototypeGetResponse {
	now = now.UTC()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	days := start.AddDate(0, 1, -1).Day()

	res := &wire.PrototypeGetResponse{CreditsPerMonth: 25_000}
	for i := range days {
		wave := math.Sin(2 * math.Pi * 2 * float64(i) / float64(days))
		credits := int(math.Round(500 + 400*wave))
		res.CreditsUsed += credits
		res.Days = append(res.Days, &wire.UsageByDayEntry{
			Date:        start.AddDate(0, 0, i),
			CreditsUsed: credits,
		})
	}
	return res
}
