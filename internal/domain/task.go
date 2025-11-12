package domain

import (
	"time"

	"github.com/google/uuid"
)

type TaskRepository interface {
	GetAll(userID string) ([]*Task, error)
	Create(task *Task) error
	GetByID(id string) (*Task, error)
	Update(task *Task) error
	Delete(id string) error
}

// Task é um tipo que representa uma tarefa
type Task struct {
	ID          string
	Title       string
	UserID      string
	IsCompleted bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewTask é uma função que cria uma instância de uma tarefa
func NewTask(userID string, title string) *Task {
	now := time.Now()
	return &Task{
		ID:          uuid.New().String(),
		Title:       title,
		UserID:      userID,
		IsCompleted: false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// UpdateTitle atualiza o título de uma tarefa
// newTitle é novo título que a tarefa vai receber
func (t *Task) UpdateTitle(newTitle string) {
	t.Title = newTitle
	t.UpdatedAt = time.Now()
}

// MarkAsCompleted marca uma tarefa como completa/concluída
func (t *Task) MarkAsCompleted() {
	if t.IsCompleted {
		return
	}
	t.IsCompleted = true
	t.UpdatedAt = time.Now()
}

// MarkAsIncomplete marca uma tarefa como não completa/concluída
func (t *Task) MarkAsIncomplete() {
	if !t.IsCompleted {
		return
	}
	t.IsCompleted = false
	t.UpdatedAt = time.Now()
}
