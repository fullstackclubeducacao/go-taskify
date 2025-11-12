package usecase

import (
	"taskify/internal/domain"
	"taskify/pkg/errors"
)

type TaskUseCase struct {
	taskRepository domain.TaskRepository
}

func NewTaskUseCase(taskRepository domain.TaskRepository) *TaskUseCase {
	return &TaskUseCase{
		taskRepository: taskRepository,
	}
}

func (uc *TaskUseCase) ListAll(userID string) ([]*domain.Task, error) {
	return uc.taskRepository.GetAll(userID)
}

func (uc *TaskUseCase) Create(userID, title string) (*domain.Task, error) {
	if title == "" {
		return nil, errors.ErrTaskTitleRequired
	}

	createdTask := domain.NewTask(userID, title)

	err := uc.taskRepository.Create(createdTask)
	if err != nil {
		return nil, err
	}

	return createdTask, nil
}
