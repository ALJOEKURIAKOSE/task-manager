package tests

import (
	"task-manager/internal/domain"
	"time"
)

type MockService struct{}
func (m *MockService) Create(title, desc, status string, due time.Time) (*domain.Task, error) {
	return &domain.Task{
		ID:          "1",
		Title:       title,
		Description: desc,
		Status:      domain.Status(status),
		DueDate:     due,
	}, nil
}

func (m *MockService) Get(id string) (*domain.Task, error) {
	return &domain.Task{
		ID:    id,
		Title: "Mock Task",
	}, nil
}

func (m *MockService) UpdateByID(id, title, desc, status string, due *time.Time) (*domain.Task, error) {
	return &domain.Task{
		ID:     id,
		Title:  title,
		Status: domain.Status(status),
	}, nil
}

func (m *MockService) Delete(id string) error {
	return nil
}

func (m *MockService) List(status string, page, limit int) ([]*domain.Task, error) {
	return []*domain.Task{
		{ID: "1", Title: "Mock Task"},
	}, nil
}