package prototype

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/config"
	"golang.org/x/crypto/bcrypt"
)

type server struct {
	mux  *http.ServeMux
	conf config.PrototypeConfig
	now  time.Time
}

func newServer(t *testing.T) *server {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("right"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	s := &server{
		mux:  http.NewServeMux(),
		conf: config.PrototypeConfig{Username: "admin", PasswordHash: string(hash)},
		now:  time.Date(2026, 2, 10, 12, 0, 0, 0, time.UTC),
	}
	h := NewPrototypeHandler(func() (config.PrototypeConfig, error) { return s.conf, nil }, true)
	h.now = func() time.Time { return s.now }
	g := handler.Group(s.mux, "/v1/prototype")
	g.Get("/", handler.Typed(h.HandleGet), h.RequireLogin)
	g.Post("/login", handler.TypedWithBody(h.HandleLogin), LimitLoginBody)
	g.Post("/logout", handler.Typed(h.HandleLogout))
	return s
}

func (s *server) do(method, path, body string, cookie *http.Cookie) *http.Response {
	req := httptest.NewRequest(method, "/v1/prototype"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, req)
	return rec.Result()
}

func (s *server) login(username, password string) *http.Response {
	return s.do("POST", "/login", `{"username":"`+username+`","password":"`+password+`"}`, nil)
}

func (s *server) wantGet(t *testing.T, name string, cookie *http.Cookie, want int) {
	t.Helper()
	if got := s.do("GET", "", "", cookie).StatusCode; got != want {
		t.Errorf("%s: got %d, want %d", name, got, want)
	}
}

func (s *server) mustLogin(t *testing.T) *http.Cookie {
	t.Helper()
	res := s.login("admin", "right")
	if res.StatusCode != http.StatusOK || len(res.Cookies()) != 1 {
		t.Fatalf("login: got %d with %d cookies", res.StatusCode, len(res.Cookies()))
	}
	return res.Cookies()[0]
}

func TestLogin(t *testing.T) {
	s := newServer(t)
	s.wantGet(t, "no cookie", nil, http.StatusUnauthorized)
	s.wantGet(t, "made-up cookie", &http.Cookie{Name: cookieName, Value: "x"}, http.StatusUnauthorized)
	for _, l := range [][2]string{{"admin", "wrong"}, {"other", "right"}, {"", ""}} {
		if res := s.login(l[0], l[1]); res.StatusCode != http.StatusUnauthorized || len(res.Cookies()) != 0 {
			t.Errorf("%v: got %d with %d cookies", l, res.StatusCode, len(res.Cookies()))
		}
	}

	cookie := s.mustLogin(t)
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("cookie isn't protected: %+v", cookie)
	}
	s.wantGet(t, "logged in", cookie, http.StatusOK)

	s.do("POST", "/logout", "", cookie)
	s.wantGet(t, "logged out", cookie, http.StatusUnauthorized)

	cookie = s.mustLogin(t)
	s.now = s.now.Add(sessionExpiry)
	s.wantGet(t, "expired", cookie, http.StatusUnauthorized)

	cookie = s.mustLogin(t)
	s.conf.Username = "new"
	s.wantGet(t, "login changed", cookie, http.StatusUnauthorized)
}

func TestLockedWithoutLogin(t *testing.T) {
	s := newServer(t)
	s.conf = config.PrototypeConfig{}
	s.wantGet(t, "not set", nil, http.StatusForbidden)
	if got := s.login("", "").StatusCode; got != http.StatusForbidden {
		t.Errorf("login: got %d, want 403", got)
	}
}

func TestFailedLoginsAreLimited(t *testing.T) {
	s := newServer(t)
	for range maxFailedLogins {
		s.login("admin", "wrong")
	}
	if got := s.login("admin", "right").StatusCode; got != http.StatusTooManyRequests {
		t.Errorf("got %d, want 429", got)
	}
	s.now = s.now.Add(failedLoginsWindow)
	s.mustLogin(t)
}

func TestLoginBodyIsLimited(t *testing.T) {
	s := newServer(t)
	if got := s.login("admin", strings.Repeat("a", maxLoginBodySize)).StatusCode; got != http.StatusBadRequest {
		t.Errorf("got %d, want 400", got)
	}
}

func TestDemoUsageCoversTheMonth(t *testing.T) {
	usage := demoUsage(time.Date(2026, 2, 10, 12, 0, 0, 0, time.UTC))
	if len(usage.Days) != 28 {
		t.Errorf("got %d days, want 28", len(usage.Days))
	}
	if usage.CreditsUsed > usage.CreditsPerMonth {
		t.Errorf("used %d of %d credits", usage.CreditsUsed, usage.CreditsPerMonth)
	}
}
