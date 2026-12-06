package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/EdvinasTo/marketplace-backend/internal/auth/dto"
	"github.com/EdvinasTo/marketplace-backend/internal/user"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const middlewareUserID = "12345678-1234-1234-1234-123456789012"

func TestMeMiddleware(t *testing.T) {
	now := time.Now().UTC()
	validAccount := &user.User{ID: uuid.MustParse(middlewareUserID), Email: "person@example.com"}
	tests := []struct {
		name       string
		subject    string
		expiresAt  time.Time
		omitSub    bool
		noToken    bool
		account    *user.User
		statusCode int
	}{
		{name: "missing token", noToken: true, statusCode: http.StatusUnauthorized},
		{name: "missing sub", omitSub: true, expiresAt: now.Add(time.Hour), statusCode: http.StatusUnauthorized},
		{name: "invalid sub", subject: "not-a-uuid", expiresAt: now.Add(time.Hour), statusCode: http.StatusUnauthorized},
		{name: "expired sub", subject: middlewareUserID, expiresAt: now.Add(-time.Minute), statusCode: http.StatusUnauthorized},
		{name: "sub has no current user", subject: middlewareUserID, expiresAt: now.Add(time.Hour), statusCode: http.StatusNotFound},
		{name: "valid sub", subject: middlewareUserID, expiresAt: now.Add(time.Hour), account: validAccount, statusCode: http.StatusOK},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			repo := newMemoryUsers()
			if test.account != nil {
				repo.byEmail[test.account.Email] = test.account
			}
			router := gin.New()
			handler := NewHandler(NewService(repo, testJWTSecret))
			router.GET("/api/v1/auth/me", AuthMiddleware(testJWTSecret), handler.Me)

			request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
			if !test.noToken {
				token := signedMiddlewareToken(t, test.subject, test.expiresAt, test.omitSub)
				request.Header.Set("Authorization", "Bearer "+token)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != test.statusCode {
				t.Fatalf("status = %d, want %d; body=%q", response.Code, test.statusCode, response.Body.String())
			}
			if test.statusCode != http.StatusOK {
				if response.Body.Len() != 0 {
					t.Fatalf("error response body = %q, want empty", response.Body.String())
				}
				return
			}

			var result dto.MeResponse
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if result.UserID.String() != middlewareUserID || result.Email != "person@example.com" {
				t.Fatalf("unexpected current user response: %+v", result)
			}
			if result.DisplayName != "enebian_12345678-1234" {
				t.Fatalf("display_name = %q, want %q", result.DisplayName, "enebian_12345678-1234")
			}
		})
	}
}

func signedMiddlewareToken(t *testing.T, subject string, expiresAt time.Time, omitSubject bool) string {
	t.Helper()
	claims := jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expiresAt)}
	if !omitSubject {
		claims.Subject = subject
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims{RegisteredClaims: claims})
	signed, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}
	return signed
}
