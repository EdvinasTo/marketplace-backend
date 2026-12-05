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
	users userRepository
}

func NewService(users userRepository) *Service {
	return &Service{users: users}
}

func (s *Service) Register(ctx context.Context, email, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))

	if err := validateEmail(email); err != nil {
		return err
	}

	if err := validatePassword(password); err != nil {
		return err
	}

	existing, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("check registration email: %w", err)
	}

	if existing != nil {
		return user.ErrEmailAlreadyExists
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	newUser := &user.User{
		Email:        email,
		PasswordHash: string(passwordHash),
	}

	if err := s.users.Create(ctx, newUser); err != nil {
		return err
	}

	return nil
}
