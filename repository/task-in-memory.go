package repository

import "taskify/internal/domain"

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
	// for _, t := range r.tasks {
	// 	if t.UserID != userID {
	// 		continue
	// 	}
	// 	userTasks = append(userTasks, t)
	// }
	t := domain.NewTask(userID, "tarefa exemplo")
	userTasks = append(userTasks, t)
	t = domain.NewTask(userID, "outra tarefa")
	userTasks = append(userTasks, t)
	return userTasks, nil
}
