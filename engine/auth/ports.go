package auth

import "time"

type User struct {
	Email        string
	PasswordHash string
}

type AuthCode struct {
	Code        string
	ClientID    string
	RedirectURI string
	Subject     string
	ExpiresAt   time.Time
}
type UserRepository interface {
	FindBy(email string) (*User, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hashedPassword, plainPassword string) bool
}

type AuthCodeStore interface {
	add(code string, auth AuthCode) error
	pop(code string) (AuthCode, error)
}
