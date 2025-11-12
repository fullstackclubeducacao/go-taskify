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

func (uc *TaskUseCase) UpdateTitle(userID, taskID, newTitle string) (*domain.Task, error) {
	if newTitle == "" {
		return nil, errors.ErrTaskTitleRequired
	}

	task, err := uc.taskRepository.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if task.UserID != userID {
		return nil, errors.ErrTaskNotOwnedByUser
	}

	task.UpdateTitle(newTitle)
	if err = uc.taskRepository.Update(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (uc *TaskUseCase) MarkAsCompleted(userID, taskID string) (*domain.Task, error) {
	task, err := uc.taskRepository.GetByID(taskID)
	if err != nil {
		return nil, err
	}
	// Verifica se a tarefa pertence ao usuário
	if task.UserID != userID {
		return nil, errors.ErrTaskNotOwnedByUser
	}

	task.MarkAsCompleted()
	if err = uc.taskRepository.Update(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (uc *TaskUseCase) MarkAsIncomplete(userID, taskID string) (*domain.Task, error) {
	task, err := uc.taskRepository.GetByID(taskID)
	if err != nil {
		return nil, err
	}
	// Verifica se a tarefa pertence ao usuário
	if task.UserID != userID {
		return nil, errors.ErrTaskNotOwnedByUser
	}

	task.MarkAsIncomplete()
	if err = uc.taskRepository.Update(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (uc *TaskUseCase) Delete(userID, taskID string) error {
	task, err := uc.taskRepository.GetByID(taskID)
	if err != nil {
		return err
	}
	// Verifica se a tarefa pertence ao usuário
	if task.UserID != userID {
		return errors.ErrTaskNotOwnedByUser
	}
	return uc.taskRepository.Delete(taskID)
}
