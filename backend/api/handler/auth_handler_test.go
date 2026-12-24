package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const testCredentials = `{"email":"member@example.org","password":"test-password"}`

func authTestRouter(t *testing.T, secret string) (*AuthHandler, *gin.Engine) {
	t.Helper()
	t.Setenv("JWT_SECRET", secret)
	h := NewAuthHandler(nil)
	hash, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	h.users["member@example.org"] = hash
	r := gin.New()
	r.POST("/login", h.Login)
	r.POST("/register", h.Register)
	r.GET("/profile", h.Authenticate, h.Profile)
	r.POST("/logout", h.Authenticate, h.Logout)
	return h, r
}

func call(r http.Handler, path, body, token string) *httptest.ResponseRecorder {
	method := http.MethodPost
	if path == "/profile" {
		method = http.MethodGet
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func signIn(t *testing.T, r http.Handler) string {
	t.Helper()
	w := call(r, "/login", testCredentials, "")
	var result struct{ Token string }
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Token == "" {
		t.Fatalf("login failed with status %d", w.Code)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("token response must not be cached")
	}
	return result.Token
}

func TestLoginRequiresAConfiguredKey(t *testing.T) {
	for _, key := range []string{"", "short-key", strings.Repeat(" ", 32)} {
		_, r := authTestRouter(t, key)
		if w := call(r, "/login", testCredentials, ""); w.Code != http.StatusServiceUnavailable {
			t.Errorf("unconfigured login returned %d", w.Code)
		}
	}
}

func TestLogoutRevokesOnlyTheCurrentSession(t *testing.T) {
	_, r := authTestRouter(t, strings.Repeat("a", 32))
	first, second := signIn(t, r), signIn(t, r)
	if first == second {
		t.Fatal("logins must issue independent sessions")
	}
	for _, check := range []struct {
		path, token string
		want        int
	}{
		{"/profile", "", 401},
		{"/profile", first, 200},
		{"/logout", first, 200},
		{"/profile", first, 401},
		{"/logout", first, 401},
		{"/profile", second, 200},
	} {
		if got := call(r, check.path, "", check.token).Code; got != check.want {
			t.Errorf("%s returned %d, want %d", check.path, got, check.want)
		}
	}
}

func TestOnlyLiveHS256SessionsAreAccepted(t *testing.T) {
	h, r := authTestRouter(t, strings.Repeat("b", 32))
	future := time.Now().Add(time.Minute)
	h.sessions["active"] = future
	for _, c := range []struct {
		id      string
		expires *jwt.NumericDate
		method  jwt.SigningMethod
	}{
		{"active", nil, jwt.SigningMethodHS256},
		{"active", jwt.NewNumericDate(time.Now().Add(-time.Minute)), jwt.SigningMethodHS256},
		{"active", jwt.NewNumericDate(future), jwt.SigningMethodHS512},
		{"unregistered", jwt.NewNumericDate(future), jwt.SigningMethodHS256},
	} {
		claims := Claims{Username: "member@example.org", RegisteredClaims: jwt.RegisteredClaims{ID: c.id, ExpiresAt: c.expires}}
		signed, err := jwt.NewWithClaims(c.method, claims).SignedString(h.key)
		if err != nil {
			t.Fatal(err)
		}
		if got := call(r, "/profile", "", signed).Code; got != http.StatusUnauthorized {
			t.Errorf("unexpected profile status %d", got)
		}
	}
}

func TestInvalidRegistrationStopsBeforeDatabaseAccess(t *testing.T) {
	_, r := authTestRouter(t, strings.Repeat("c", 32))
	for _, body := range []string{
		`{}`,
		`{"email":"member@example.org","password":"short"}`,
		`{"email":"member@example.org","password":"` + strings.Repeat("a", 73) + `"}`,
		strings.Repeat(" ", 16384) + testCredentials,
	} {
		if got := call(r, "/register", body, "").Code; got != http.StatusBadRequest {
			t.Errorf("invalid registration returned %d", got)
		}
	}
}

func TestConcurrentLogouts(t *testing.T) {
	_, r := authTestRouter(t, strings.Repeat("d", 32))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		token := signIn(t, r)
		wg.Add(1)
		go func() {
			defer wg.Done()
			if call(r, "/logout", "", token).Code != 200 || call(r, "/profile", "", token).Code != 401 {
				t.Error("logout did not revoke session")
			}
		}()
	}
	wg.Wait()
}
