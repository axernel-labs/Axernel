package auth

import (
	"crypto/rand"
	"errors"
	"fmt"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"golang.org/x/crypto/bcrypt"
)

const (
	passwordHashCost        = 12
	minPasswordLength       = 12
	maxPasswordBytes        = 72
	generatedPasswordLength = 24
	generatedPasswordChars  = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	decoyPasswordHash       = "$2a$12$dTE/RqZ8s4Mr/GBQdVJJ0eYs55EIL.SUhqEiXV68NlDfJMdou4o4K"
)

func HashPassword(password string) (string, error) {
	if len(password) < minPasswordLength {
		return "", apperrors.InvalidRequest(fmt.Sprintf("Password must be at least %d characters.", minPasswordLength))
	}
	if len(password) > maxPasswordBytes {
		return "", apperrors.InvalidRequest(fmt.Sprintf("Password must be at most %d bytes.", maxPasswordBytes))
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordHashCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func PasswordMatches(hash, password string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
		return false, nil
	default:
		return false, fmt.Errorf("compare password hash: %w", err)
	}
}

func RunDecoyPasswordCheck(password string) {
	_ = bcrypt.CompareHashAndPassword([]byte(decoyPasswordHash), []byte(password))
}

func GeneratePassword() string {
	password := make([]byte, generatedPasswordLength)
	for i := range password {
		password[i] = generatedPasswordChars[randomIndex(len(generatedPasswordChars))]
	}
	return string(password)
}

func randomIndex(n int) int {
	var b [1]byte
	limit := 256 - 256%n
	for {
		_, _ = rand.Read(b[:])
		if int(b[0]) < limit {
			return int(b[0]) % n
		}
	}
}
