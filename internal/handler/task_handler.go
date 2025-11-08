package handler

import "net/http"

type TaskHandler struct {
	// userUseCase *usecase.UserUseCase
}

func NewTaskHandler(
// userUseCase *usecase.UserUseCase
) *TaskHandler {
	return &TaskHandler{
		// userUseCase: userUseCase,
	}
}

func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World"))
}
