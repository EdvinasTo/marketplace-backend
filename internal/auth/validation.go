package auth

import (
	"errors"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

func validateEmail(email string) error {
	if email == "" || utf8.RuneCountInString(email) > 255 {
		return ErrInvalidEmail
	}

	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return ErrInvalidEmail
	}

	return nil
}

func validateLoginEmail(email string) error {
	if strings.IndexFunc(email, unicode.IsSpace) >= 0 {
		return ErrInvalidEmail
	}

	return validateEmail(email)
}

func validateRegistrationPassword(password string) error {
	length := utf8.RuneCountInString(password)

	if length < 8 || length > 64 || len(password) > 72 {
		return ErrInvalidPassword
	}

	var hasUppercase, hasDigit, hasSpecial bool

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUppercase = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUppercase || !hasDigit || !hasSpecial {
		return ErrInvalidPassword
	}

	return nil
}

func validateLoginPassword(password string) error {
	length := utf8.RuneCountInString(password)

	if length < 8 || length > 64 || len(password) > 72 {
		return ErrInvalidPassword
	}

	return nil
}
