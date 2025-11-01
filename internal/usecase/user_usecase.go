package usecase

import (
	"taskify/internal/domain"
	apperrors "taskify/pkg/errors"
)

// UserUseCase define os casos de uso relacionados a usuários
type UserUseCase struct {
	userRepository domain.UserRepository
}

// NewUserUseCase cria uma instância dos casos de uso de usuário
func NewUserUseCase(paramUserRepository domain.UserRepository) *UserUseCase {
	return &UserUseCase{
		userRepository: paramUserRepository,
	}
}

// CreateUser cria e salva um novo usuário
func (uc *UserUseCase) CreateUser(email, password string) (*domain.User, error) {
	if email == "" { //Email não foi preenchido
		return nil, apperrors.ErrEmptyEmail
	}

	if password == "" { //Password não foi preenchido
		return nil, apperrors.ErrEmptyPassword
	}

	user := domain.NewUser(email, password)

	//Persistência
	err := uc.userRepository.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Login autentica um usuário
func (uc *UserUseCase) Login(email, password string) (*domain.User, error) {
	if email == "" { //Email não foi preenchido
		return nil, apperrors.ErrEmptyEmail
	}

	if password == "" { //Password não foi preenchido
		return nil, apperrors.ErrEmptyPassword
	}

	// Busca do usuário por Email
	user, err := uc.userRepository.GetByEmail(email)
	if err != nil {
		return nil, apperrors.ErrUserNotFound
	}

	//Validar a senha do usuário - verificação hash
	if user.Password != password {
		return nil, apperrors.ErrInvalidCredentials
	}

	//Retornar o usuário
	return user, nil
}
