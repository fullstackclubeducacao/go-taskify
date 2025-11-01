package repository

import (
	"taskify/internal/domain"
	apperrors "taskify/pkg/errors"
)

// UserRepositoryInMemory repositório de usuário em memória
type UserRepositoryInMemory struct {
	users map[string]*domain.User
}

// NewUserRepositoryInMemory cria uma instância do repositório em memória
func NewUserRepositoryInMemory() *UserRepositoryInMemory {
	repository := &UserRepositoryInMemory{}
	repository.users = make(map[string]*domain.User)
	return repository
	// return &UserRepositoryInMemory{
	// 	users: map[string]*domain.User{},
	// }
}

func (r *UserRepositoryInMemory) Create(newUser *domain.User) error {
	for _, u := range r.users {
		if u.Email == newUser.Email {
			return apperrors.ErrUserAlreadyExists
		}
	}

	r.users[newUser.ID] = newUser
	return nil
}

func (r *UserRepositoryInMemory) GetByEmail(email string) (*domain.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, apperrors.ErrUserNotFound
}
