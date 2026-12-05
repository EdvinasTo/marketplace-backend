package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EdvinasTo/marketplace-backend/internal/user"
	"github.com/gin-gonic/gin"
)

const (
	registerEndpoint = "/api/v1/auth/register"
	contentTypeJSON  = "application/json"

	registerRequestBody = `{"email":"person@example.com","password":"Secur3!Pass"}`
)

type fakeRegistrationService struct {
	registerFunc func(context.Context, string, string) error
}

func (f *fakeRegistrationService) Register(
	ctx context.Context,
	email, password string,
) error {
	return f.registerFunc(ctx, email, password)
}

func performRegisterRequest(
	t *testing.T,
	service registrationService,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()

	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST(
		registerEndpoint,
		NewHandler(service).Register,
	)

	response := httptest.NewRecorder()

	request := httptest.NewRequest(
		http.MethodPost,
		registerEndpoint,
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", contentTypeJSON)

	router.ServeHTTP(response, request)

	return response
}

func TestRegisterHandler(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		serviceError   error
		expectedStatus int
	}{
		{
			name:           "successful registration",
			body:           registerRequestBody,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "invalid JSON",
			body:           `{"email":`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid email",
			body:           `{"email":"invalid","password":"Secur3!Pass"}`,
			serviceError:   ErrInvalidEmail,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid password",
			body:           `{"email":"person@example.com","password":"weak"}`,
			serviceError:   ErrInvalidPassword,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "email already exists",
			body:           registerRequestBody,
			serviceError:   user.ErrEmailAlreadyExists,
			expectedStatus: http.StatusConflict,
		},
		{
			name:           "internal server error",
			body:           registerRequestBody,
			serviceError:   errors.New("database unavailable"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &fakeRegistrationService{
				registerFunc: func(
					context.Context,
					string,
					string,
				) error {
					return test.serviceError
				},
			}

			response := performRegisterRequest(
				t,
				service,
				test.body,
			)

			if response.Code != test.expectedStatus {
				t.Fatalf(
					"status = %d, want %d",
					response.Code,
					test.expectedStatus,
				)
			}

			if test.expectedStatus == http.StatusCreated &&
				response.Body.Len() != 0 {
				t.Fatalf(
					"expected empty response body, got %q",
					response.Body.String(),
				)
			}
		})
	}
}
