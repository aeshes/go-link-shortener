package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go/adv-demo/configs"
	"go/adv-demo/pkg/jwt"
	"go/adv-demo/pkg/middleware"

	jwtpkg "github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-secret"

func newConfig() *configs.Config {
	return &configs.Config{
		Auth: configs.AuthConfig{
			Secret: testSecret,
		},
	}
}

func TestIsAuthorized(t *testing.T) {
	validToken, err := jwt.NewJWT(testSecret).Create(jwt.JWTData{Email: "user@example.com"})
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}
	// токен с корректной подписью, но без claim email
	noEmailToken, err := jwtpkg.NewWithClaims(jwtpkg.SigningMethodHS256, jwtpkg.MapClaims{"sub": "1"}).
		SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	tests := []struct {
		name       string
		header     string
		wantStatus int
		wantEmail  string // "" означает, что внутренний обработчик вызван быть не должен
	}{
		{name: "нет заголовка Authorization", header: "", wantStatus: http.StatusUnauthorized},
		{name: "пустой токен", header: "Bearer ", wantStatus: http.StatusUnauthorized},
		{name: "мусорный токен", header: "Bearer not-a-jwt", wantStatus: http.StatusUnauthorized},
		{name: "не схема Bearer", header: "Basic dXNlcjpwYXNz", wantStatus: http.StatusUnauthorized},
		{name: "подписан, но без email claim", header: "Bearer " + noEmailToken, wantStatus: http.StatusUnauthorized},
		{name: "валидный токен", header: "Bearer " + validToken, wantStatus: http.StatusOK, wantEmail: "user@example.com"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			innerCalled := false
			inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				innerCalled = true
				email, _ := r.Context().Value(middleware.ContextEmailKey).(string)
				if email != tc.wantEmail {
					t.Errorf("email из контекста = %q, хотим %q", email, tc.wantEmail)
				}
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/link", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()

			middleware.IsAuthorized(inner, newConfig()).ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, хотим %d", rec.Code, tc.wantStatus)
			}
			if tc.wantEmail == "" && innerCalled {
				t.Error("внутренний обработчик вызван для невалидного токена")
			}
		})
	}
}

func TestIsAuthorizedPassesOriginalRequestFields(t *testing.T) {
	validToken, err := jwt.NewJWT(testSecret).Create(jwt.JWTData{Email: "user@example.com"})
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	var gotPath string
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
	})

	req := httptest.NewRequest(http.MethodGet, "/link/123", nil)
	req.Header.Set("Authorization", "Bearer "+validToken)
	middleware.IsAuthorized(inner, newConfig()).ServeHTTP(httptest.NewRecorder(), req)

	if gotPath != "/link/123" {
		t.Errorf("path = %q, хотим %q", gotPath, "/link/123")
	}
}
