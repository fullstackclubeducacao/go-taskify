package repository

import (
	"taskify/internal/domain"
	apperrors "taskify/pkg/errors"
)

type TaskRepositoryInMemory struct {
	tasks map[string]*domain.Task
}

func NewTaskRepositoryInMemory() *TaskRepositoryInMemory {
	return &TaskRepositoryInMemory{
		tasks: map[string]*domain.Task{},
	}
}

func (r *TaskRepositoryInMemory) GetAll(userID string) ([]*domain.Task, error) {
	var userTasks []*domain.Task
	for _, t := range r.tasks {
		if t.UserID != userID {
			continue
		}
		userTasks = append(userTasks, t)
	}
	return userTasks, nil
}

func (r *TaskRepositoryInMemory) Create(task *domain.Task) error {
	r.tasks[task.ID] = task
	return nil
}

func (r *TaskRepositoryInMemory) GetByID(id string) (*domain.Task, error) {
	if _, ok := r.tasks[id]; !ok {
		return nil, apperrors.ErrTaskNotFound
	}
	return r.tasks[id], nil
}

func (r *TaskRepositoryInMemory) Update(task *domain.Task) error {
	if _, ok := r.tasks[task.ID]; !ok {
		return apperrors.ErrTaskNotFound
	}
	r.tasks[task.ID] = task
	return nil
}

func (r *TaskRepositoryInMemory) Delete(id string) error {
	if _, ok := r.tasks[id]; !ok {
		return apperrors.ErrTaskNotFound
	}
	delete(r.tasks, id)
	return nil
}
