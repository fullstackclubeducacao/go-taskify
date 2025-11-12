package errors

import "errors"

var (
	// General errors
	ErrInvalidData = errors.New("dados inválidos")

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
	ErrTaskTitleRequired  = errors.New("o título da tarefa é obrigatório")
	ErrTaskNotFound       = errors.New("tarefa não existe")
	ErrTaskNotOwnedByUser = errors.New("tarefa não pertence ao usuário logado")
)
