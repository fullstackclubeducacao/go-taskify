package errors

import "errors"

var (
	// User errors
	ErrEmptyEmail         = errors.New("e-mail é obrigatório")
	ErrEmptyPassword      = errors.New("senha é obrigatório")
	ErrInvalidCredentials = errors.New("usuário e/ou senha inválidos")
	ErrUserNotFound       = errors.New("usuário não existe")
	ErrUserAlreadyExists  = errors.New("usuário já existe")

	//Auth errors
	ErrInvalidAuthorization = errors.New("token não informado")
	ErrInvalidToken         = errors.New("token inválido")

	//Task errors
	ErrTaskTitleRequired = errors.New("o título da tarefa é obrigatório")
)
