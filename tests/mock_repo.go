package tests

import (
	"task-manager/internal/domain"

	"github.com/stretchr/testify/assert"
)

type MockRepo struct {
	tasks map[string]*domain.Task
}

func NewMockRepo() *MockRepo {
	return &MockRepo{tasks: make(map[string]*domain.Task)}
}

func (m *MockRepo) Create(task *domain.Task) error {
	m.tasks[task.ID] = task
	return nil
}

func (m *MockRepo) GetByID(id string) (*domain.Task, error) {
	task, ok := m.tasks[id]
	if !ok {
		return nil, assert.AnError
	}
	return task, nil
}

func (m *MockRepo) Update(task *domain.Task) error {
	m.tasks[task.ID] = task
	return nil
}

func (m *MockRepo) Delete(id string) error {
	delete(m.tasks, id)
	return nil
}

func (m *MockRepo) List() ([]*domain.Task, error) {
	var list []*domain.Task
	for _, t := range m.tasks {
		list = append(list, t)
	}
	return list, nil
}