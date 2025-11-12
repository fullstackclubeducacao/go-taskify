package handler

import (
	"encoding/json"
	"net/http"
	"taskify/internal/helpers"
	"taskify/internal/usecase"
	"taskify/pkg/errors"
)

type UserHandler struct {
	userUseCase *usecase.UserUseCase
}

func NewUserHandler(userUseCase *usecase.UserUseCase) *UserHandler {
	return &UserHandler{
		userUseCase: userUseCase,
	}
}

// CreateUserRequest representa a requisição de criação de usuário
type CreateUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateUserResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// CreateUser handler para a rota de criação de usuário
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var requestBody CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, errors.ErrInvalidData.Error())
		return
	}
	createdUser, err := h.userUseCase.CreateUser(requestBody.Email, requestBody.Password)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	responseBody := CreateUserResponse{
		ID:    createdUser.ID,
		Email: createdUser.Email,
	}
	helpers.RespondWithJSON(w, http.StatusCreated, responseBody)
}

// LoginRequest representa a estrutura esperada no corpo da request
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Token string `json:"token"`
}

// Login handler para rota de autenticação do usuário
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var requestBody LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, errors.ErrInvalidData.Error())
		return
	}
	authenticatedUser, err := h.userUseCase.Login(requestBody.Email, requestBody.Password)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	responseBody := LoginResponse{
		ID:    authenticatedUser.ID,
		Email: authenticatedUser.Email,
		Token: authenticatedUser.ID,
	}
	helpers.RespondWithJSON(w, http.StatusOK, responseBody)
}
