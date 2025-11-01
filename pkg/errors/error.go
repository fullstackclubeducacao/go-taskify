package errors

import "errors"

var (
	ErrEmptyEmail         = errors.New("e-mail é obrigatório")
	ErrEmptyPassword      = errors.New("senha é obrigatório")
	ErrInvalidCredentials = errors.New("usuário e/ou senha inválidos")
	ErrUserNotFound       = errors.New("usuário não existe")
	ErrUserAlreadyExists  = errors.New("usuário já existe")
)
