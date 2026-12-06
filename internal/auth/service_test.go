package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/EdvinasTo/marketplace-backend/internal/user"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	testEmail          = "person@example.com"
	testMixedCaseEmail = "Person@Example.com"
	testPassword       = "Secur3!Pass"
)

type memoryUsers struct {
	byEmail map[string]*user.User
}

func newMemoryUsers() *memoryUsers {
	return &memoryUsers{
		byEmail: make(map[string]*user.User),
	}
}

func (m *memoryUsers) FindByEmail(
	_ context.Context,
	email string,
) (*user.User, error) {
	return m.byEmail[email], nil
}

func (m *memoryUsers) FindByID(
	_ context.Context,
	id uuid.UUID,
) (*user.User, error) {
	for _, account := range m.byEmail {
		if account.ID == id {
			return account, nil
		}
	}
	return nil, nil
}

func (m *memoryUsers) Create(
	_ context.Context,
	savedUser *user.User,
) error {
	if _, exists := m.byEmail[savedUser.Email]; exists {
		return user.ErrEmailAlreadyExists
	}

	if savedUser.Email == "" || savedUser.PasswordHash == "" {
		return errors.New("required user data missing")
	}
	savedUser.ID = uuid.MustParse("12345678-1234-1234-1234-123456789012")

	m.byEmail[savedUser.Email] = savedUser

	return nil
}

func TestRegisterCreatesUserWithBcryptHash(t *testing.T) {
	repo := newMemoryUsers()
	service := NewService(repo, testJWTSecret)

	_, err := service.Register(
		context.Background(),
		testMixedCaseEmail,
		testPassword,
	)

	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	saved, exists := repo.byEmail[testEmail]

	if !exists {
		t.Fatal("normalized email was not saved")
	}

	if saved.PasswordHash == testPassword {
		t.Fatal("password was stored as plain text")
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(saved.PasswordHash),
		[]byte(testPassword),
	); err != nil {
		t.Fatal("stored password is not a valid bcrypt hash")
	}
}

func TestRegisterRejectsInvalidEmails(t *testing.T) {
	tests := []struct {
		name  string
		email string
	}{
		{
			name:  "malformed email",
			email: "not-an-email",
		},
		{
			name:  "email exceeds 255 characters",
			email: strings.Repeat("a", 244) + "@example.com",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewService(newMemoryUsers(), testJWTSecret)

			_, err := service.Register(
				context.Background(),
				test.email,
				testPassword,
			)

			if !errors.Is(err, ErrInvalidEmail) {
				t.Fatalf("error = %v, want ErrInvalidEmail", err)
			}
		})
	}
}

func TestRegisterRejectsInvalidPasswords(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{
			name:     "minimum length",
			password: "A1!bc",
		},
		{
			name:     "maximum length",
			password: "A1!" + strings.Repeat("a", 62),
		},
		{
			name:     "uppercase required",
			password: "lowercase1!",
		},
		{
			name:     "digit required",
			password: "NoDigits!",
		},
		{
			name:     "special character required",
			password: "NoSpecial1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewService(newMemoryUsers(), testJWTSecret)

			_, err := service.Register(
				context.Background(),
				testEmail,
				test.password,
			)

			if !errors.Is(err, ErrInvalidPassword) {
				t.Fatalf("error = %v, want ErrInvalidPassword", err)
			}
		})
	}
}

func TestRegisterRejectsDuplicateEmail(t *testing.T) {
	repo := newMemoryUsers()
	service := NewService(repo, testJWTSecret)

	_, err := service.Register(
		context.Background(),
		testEmail,
		testPassword,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = service.Register(
		context.Background(),
		strings.ToUpper(testEmail),
		testPassword,
	)

	if !errors.Is(err, user.ErrEmailAlreadyExists) {
		t.Fatalf("error = %v, want ErrEmailAlreadyExists", err)
	}
}
