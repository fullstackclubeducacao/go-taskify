package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(newUser *User) error
	GetByEmail(email string) (*User, error)
	GetByID(id string) (*User, error)
}

type User struct {
	ID        string
	Email     string
	Password  string //Em produção, deve ser hash
	CreatedAt time.Time
}

func NewUser(email, password string) *User {
	return &User{
		ID:        uuid.New().String(),
		Email:     email,
		Password:  password,
		CreatedAt: time.Now(),
	}
}
