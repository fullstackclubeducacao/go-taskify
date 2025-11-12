package handler

import (
	"net/http"
	"taskify/internal/helpers"
	"taskify/internal/middleware"
	"taskify/internal/usecase"
)

type TaskHandler struct {
	taskUseCase *usecase.TaskUseCase
}

func NewTaskHandler(
	taskUseCase *usecase.TaskUseCase,
) *TaskHandler {
	return &TaskHandler{
		taskUseCase: taskUseCase,
	}
}

type TaskResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Title       string `json:"title"`
	IsCompleted bool   `json:"is_completed"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		helpers.RespondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}
	var tasks []*TaskResponse
	userTasks, err := h.taskUseCase.ListAll(userID)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	for _, t := range userTasks {
		tasks = append(tasks, &TaskResponse{
			ID:          t.ID,
			UserID:      t.UserID,
			Title:       t.Title,
			IsCompleted: t.IsCompleted,
			CreatedAt:   t.CreatedAt.String(),
			UpdatedAt:   t.UpdatedAt.String(),
		})
	}
	helpers.RespondWithJSON(w, http.StatusOK, tasks)
}
