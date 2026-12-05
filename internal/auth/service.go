package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/EdvinasTo/marketplace-backend/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type userRepository interface {
	FindByEmail(context.Context, string) (*user.User, error)
	Create(context.Context, *user.User) error
}

type Service struct {
	users  userRepository
	tokens *tokenService
}

func NewService(users userRepository, jwtSecret string) *Service {
	return &Service{users: users, tokens: newTokenService(jwtSecret)}
}

func (s *Service) Register(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if err := validateEmail(email); err != nil {
		return "", err
	}
	if err := validateRegistrationPassword(password); err != nil {
		return "", err
	}
	if err := s.tokens.validateSecret(); err != nil {
		return "", err
	}

	existing, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("check registration email: %w", err)
	}
	if existing != nil {
		return "", user.ErrEmailAlreadyExists
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	newUser := &user.User{Email: email, PasswordHash: string(passwordHash)}
	if err := s.users.Create(ctx, newUser); err != nil {
		return "", err
	}
	return s.tokens.create(newUser.ID)
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	if err := validateLoginEmail(email); err != nil {
		return "", ErrInvalidCredentials
	}
	if err := validateLoginPassword(password); err != nil {
		return "", ErrInvalidCredentials
	}
	if err := s.tokens.validateSecret(); err != nil {
		return "", err
	}

	account, err := s.users.FindByEmail(ctx, strings.ToLower(email))
	if err != nil {
		return "", fmt.Errorf("find login user: %w", err)
	}
	if account == nil || bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(password)) != nil {
		return "", ErrInvalidCredentials
	}
	return s.tokens.create(account.ID)
}
