package main

import (
	"fmt"
	"log"
	"net/http"
	"taskify/internal/handler"
	"taskify/internal/middleware"
	"taskify/internal/usecase"
	"taskify/repository"
)

func main() {

	// Repositórios
	userInMemoryRepository := repository.NewUserRepositoryInMemory()
	taskInMemoryRepository := repository.NewTaskRepositoryInMemory()

	// Casos de uso
	userUseCases := usecase.NewUserUseCase(userInMemoryRepository)
	taskUseCases := usecase.NewTaskUseCase(taskInMemoryRepository)

	// Handlers
	userHandlers := handler.NewUserHandler(userUseCases)
	taskHandlers := handler.NewTaskHandler(taskUseCases)

	// Multiplexador ou router - Servidor HTTP
	router := http.NewServeMux()

	// Middlewares
	authMiddleware := middleware.NewAuthMiddleware(userInMemoryRepository)

	// Rotas públicas - não requer autenticação
	router.HandleFunc("POST /users", userHandlers.CreateUser)
	router.HandleFunc("POST /login", userHandlers.Login)

	// Rotas autenticadas
	router.HandleFunc("POST /tasks", authMiddleware.VerifyAuthentication(taskHandlers.CreateTask))
	router.HandleFunc("GET /tasks", authMiddleware.VerifyAuthentication(taskHandlers.ListTasks))
	router.HandleFunc("PUT /tasks/{id}", authMiddleware.VerifyAuthentication(taskHandlers.UpdateTask))

	port := ":8080"
	fmt.Printf("Servidor rodando na porta %s\n", port)
	if err := http.ListenAndServe(port, router); err != nil {
		log.Fatal(err)
	}
}
