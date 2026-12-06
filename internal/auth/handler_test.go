package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/EdvinasTo/marketplace-backend/internal/auth/dto"
	"github.com/EdvinasTo/marketplace-backend/internal/user"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	registerEndpoint = "/api/v1/auth/register"
	loginEndpoint    = "/api/v1/auth/login"
	contentTypeJSON  = "application/json"
	testJWTSecret    = "test-jwt-secret-with-at-least-32-bytes"
	validPassword    = "Secur3!Pass"
	testUserID       = "12345678-1234-1234-1234-123456789012"
)

func newRouter(repo *memoryUsers) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(NewService(repo, testJWTSecret))
	router.POST(registerEndpoint, handler.Register)
	router.POST(loginEndpoint, handler.Login)
	return router
}

func performAuthRequest(t *testing.T, router http.Handler, path, email, password string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(dto.AuthRequest{Email: email, Password: password})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(body)))
	request.Header.Set("Content-Type", contentTypeJSON)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestRegisterReturnsOnlyJWTToken(t *testing.T) {
	repo := newMemoryUsers()

	response := performAuthRequest(
		t,
		newRouter(repo),
		registerEndpoint,
		"Person@Example.com",
		validPassword,
	)

	if response.Code != http.StatusCreated {
		t.Fatalf(
			"status = %d, want %d; body=%q",
			response.Code,
			http.StatusCreated,
			response.Body.String(),
		)
	}

	var authResponse dto.AuthResponse

	if err := json.Unmarshal(response.Body.Bytes(), &authResponse); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if authResponse.Token == "" {
		t.Fatal("expected JWT token in response")
	}

	var responseFields map[string]json.RawMessage

	if err := json.Unmarshal(response.Body.Bytes(), &responseFields); err != nil {
		t.Fatalf("decode response fields: %v", err)
	}

	if len(responseFields) != 1 {
		t.Fatalf("response contains %d fields, want 1", len(responseFields))
	}

	if _, exists := responseFields["token"]; !exists {
		t.Fatal("response does not contain token field")
	}

	claims := verifyTestJWT(t, authResponse.Token, testJWTSecret)

	if claims.Subject != testUserID {
		t.Fatalf("user ID = %q, want %q", claims.Subject, testUserID)
	}

	if claims.ExpiresAt == nil || claims.IssuedAt == nil {
		t.Fatal("JWT is missing expiration or issued-at claims")
	}

	if claims.ExpiresAt.Sub(claims.IssuedAt.Time) != time.Hour {
		t.Fatal("JWT lifetime should be 60 minutes")
	}

	if _, exists := repo.byEmail["person@example.com"]; !exists {
		t.Fatal("email was not normalized before saving")
	}
}

func TestRegisterKeepsExistingErrorStatuses(t *testing.T) {
	tests := []struct {
		name, email, password string
		status                int
	}{
		{name: "invalid email", email: "invalid", password: validPassword, status: http.StatusBadRequest},
		{name: "invalid password", email: "person@example.com", password: "weak", status: http.StatusBadRequest},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performAuthRequest(t, newRouter(newMemoryUsers()), registerEndpoint, test.email, test.password)
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
		})
	}
	repo := newMemoryUsers()
	router := newRouter(repo)
	performAuthRequest(t, router, registerEndpoint, "person@example.com", validPassword)
	response := performAuthRequest(t, router, registerEndpoint, "person@example.com", validPassword)
	if response.Code != http.StatusConflict {
		t.Fatalf("duplicate registration status = %d, want %d", response.Code, http.StatusConflict)
	}
}

func TestLoginReturnsSignedTokenAndLowercasesEmailLookup(t *testing.T) {
	repo := newMemoryUsers()

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(validPassword),
		bcrypt.MinCost,
	)
	if err != nil {
		t.Fatal(err)
	}

	repo.byEmail["person@example.com"] = &user.User{
		ID:           uuid.MustParse(testUserID),
		Email:        "person@example.com",
		PasswordHash: string(hash),
	}

	response := performAuthRequest(
		t,
		newRouter(repo),
		loginEndpoint,
		"PERSON@Example.com",
		validPassword,
	)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"status = %d, want %d; body=%q",
			response.Code,
			http.StatusOK,
			response.Body.String(),
		)
	}

	var authResponse dto.AuthResponse

	if err := json.Unmarshal(response.Body.Bytes(), &authResponse); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if authResponse.Token == "" {
		t.Fatal("expected JWT token in response")
	}

	claims := verifyTestJWT(t, authResponse.Token, testJWTSecret)

	if claims.Subject != testUserID {
		t.Fatalf(
			"JWT subject = %q, want %q",
			claims.Subject,
			testUserID,
		)
	}

	if claims.IssuedAt == nil {
		t.Fatal("JWT is missing issued-at claim")
	}

	if claims.ExpiresAt == nil {
		t.Fatal("JWT is missing expiration claim")
	}

	lifetime := claims.ExpiresAt.Sub(claims.IssuedAt.Time)

	if lifetime != time.Hour {
		t.Fatalf(
			"JWT lifetime = %v, want %v",
			lifetime,
			time.Hour,
		)
	}
}

func TestLoginReturnsUniformBadRequestForInvalidCredentials(t *testing.T) {
	repo := newMemoryUsers()
	hash, err := bcrypt.GenerateFromPassword([]byte(validPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo.byEmail["person@example.com"] = &user.User{ID: uuid.MustParse(testUserID), PasswordHash: string(hash)}

	tests := []struct {
		name, email, password string
	}{
		{name: "malformed email", email: "invalid", password: validPassword},
		{name: "email contains whitespace", email: "person @example.com", password: validPassword},
		{name: "email exceeds 255 characters", email: strings.Repeat("a", 244) + "@example.com", password: validPassword},
		{name: "missing password", email: "person@example.com"},
		{name: "password under 8 characters", email: "person@example.com", password: "A1!bc"},
		{name: "password over 64 characters", email: "person@example.com", password: "A1!" + strings.Repeat("a", 62)},
		{name: "password over 72 bytes", email: "person@example.com", password: strings.Repeat("é", 37)},
		{name: "wrong password", email: "person@example.com", password: "WrongPass1!"},
		{name: "unknown user", email: "unknown@example.com", password: validPassword},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performAuthRequest(t, newRouter(repo), loginEndpoint, test.email, test.password)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
			var body map[string]string
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if body["message"] != ErrInvalidCredentials.Error() {
				t.Fatalf("message = %q, want %q", body["message"], ErrInvalidCredentials.Error())
			}
		})
	}
}

func verifyTestJWT(t *testing.T, tokenString, secret string) *tokenClaims {
	t.Helper()
	claims := &tokenClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		t.Fatalf("parse JWT: %v", err)
	}
	if !token.Valid {
		t.Fatal("JWT is not valid")
	}
	return claims
}
