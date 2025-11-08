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

	// outra forma de inicializar
	// return &UserRepositoryInMemory{
	// 	users: map[string]*domain.User{},
	// }
}

// Create cria um novo usuário na memória
func (r *UserRepositoryInMemory) Create(newUser *domain.User) error {
	for _, u := range r.users {
		if u.Email == newUser.Email {
			return apperrors.ErrUserAlreadyExists
		}
	}

	r.users[newUser.ID] = newUser
	return nil
}

// GetByEmail Retorna um usuário se existe com o e-mail informado. Se não, retorna erro.
func (r *UserRepositoryInMemory) GetByEmail(email string) (*domain.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, apperrors.ErrUserNotFound
}

func (r *UserRepositoryInMemory) GetByID(id string) (*domain.User, error) {
	if _, ok := r.users[id]; !ok {
		return nil, apperrors.ErrUserNotFound
	}
	return r.users[id], nil
}
