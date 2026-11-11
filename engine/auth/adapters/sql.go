package adapters

import (
	"database/sql"
	"errors"

	"engine.cuddly-lamp.io/auth"
)

type UserAdapter struct {
	db *sql.DB
}

func NewSQlAdapter(db *sql.DB) *UserAdapter {
	return &UserAdapter{db}
}

func (p *UserAdapter) FindBy(email string) (*auth.User, error) {
	query := "SELECT email, password_hash FROM users WHERE email = ?"
	row := p.db.QueryRow(query, email)

	var user auth.User
	err := row.Scan(&user.Email, &user.PasswordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}
