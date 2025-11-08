package main

import (
	"fmt"
	"log"
	"net/http"
	"taskify/internal/handler"
	"taskify/internal/usecase"
	"taskify/repository"
)

func main() {

	// Repositórios
	userInMemoryRepository := repository.NewUserRepositoryInMemory()

	// Casos de uso
	userUseCases := usecase.NewUserUseCase(userInMemoryRepository)

	// Handlers
	userHandlers := handler.NewUserHandler(userUseCases)

	// Multiplexador ou router - Servidor HTTP
	router := http.NewServeMux()

	// Rotas públicas - não requer autenticação
	router.HandleFunc("POST /users", userHandlers.CreateUser)
	router.HandleFunc("POST /login", userHandlers.Login)

	port := ":8080"
	fmt.Printf("Servidor rodando na porta %s\n", port)
	if err := http.ListenAndServe(port, router); err != nil {
		log.Fatal(err)
	}
}
