package auth

type User struct {
	Email        string
	PasswordHash string
}
type UserRepository interface {
	FindBy(email string) (*User, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hashedPassword, plainPassword string) bool
}
