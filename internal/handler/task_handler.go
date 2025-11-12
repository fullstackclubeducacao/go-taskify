package handler

import (
	"encoding/json"
	"net/http"
	"taskify/internal/domain"
	"taskify/internal/helpers"
	"taskify/internal/middleware"
	"taskify/internal/usecase"
	"taskify/pkg/errors"
	"time"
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
	tasks := []*TaskResponse{}
	userTasks, err := h.taskUseCase.ListAll(userID)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	for _, t := range userTasks {
		tasks = append(tasks, fromTaskToResponse(t))
	}
	helpers.RespondWithJSON(w, http.StatusOK, tasks)
}

type CreateTaskRequest struct {
	Title string `json:"title"`
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		helpers.RespondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	//Corpo da requisição
	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, errors.ErrInvalidData.Error())
		return
	}

	createdTask, err := h.taskUseCase.Create(userID, req.Title)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	helpers.RespondWithJSON(w, http.StatusCreated, fromTaskToResponse(createdTask))
}

func fromTaskToResponse(t *domain.Task) *TaskResponse {
	return &TaskResponse{
		ID:          t.ID,
		UserID:      t.UserID,
		Title:       t.Title,
		IsCompleted: t.IsCompleted,
		CreatedAt:   t.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   t.UpdatedAt.Format(time.RFC3339),
	}
}

type UpdateTaskRequest struct {
	Title string `json:"title"`
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		helpers.RespondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	taskID := r.PathValue("id")

	//Corpo da requisição
	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, errors.ErrInvalidData.Error())
		return
	}

	updatedTask, err := h.taskUseCase.UpdateTitle(userID, taskID, req.Title)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	helpers.RespondWithJSON(w, http.StatusOK, fromTaskToResponse(updatedTask))
}

func (h *TaskHandler) MarkTaskAsCompleted(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		helpers.RespondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}
	taskID := r.PathValue("id")

	task, err := h.taskUseCase.MarkAsCompleted(userID, taskID)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	helpers.RespondWithJSON(w, http.StatusOK, fromTaskToResponse(task))
}

func (h *TaskHandler) MarkTaskAsIncomplete(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		helpers.RespondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}
	taskID := r.PathValue("id")

	task, err := h.taskUseCase.MarkAsIncomplete(userID, taskID)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	helpers.RespondWithJSON(w, http.StatusOK, fromTaskToResponse(task))
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		helpers.RespondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}
	taskID := r.PathValue("id")
	if err := h.taskUseCase.Delete(userID, taskID); err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
