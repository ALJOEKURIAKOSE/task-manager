package tests

import (
	"testing"
	"time"

	"task-manager/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestTaskModel(t *testing.T) {
	task := domain.Task{
		ID:          "123",
		Title:       "Test",
		Description: "Desc",
		Status:      domain.PENDING,
		DueDate:     time.Now().Add(24 * time.Hour),
	}

	assert.Equal(t, "Test", task.Title)
	assert.Equal(t, domain.PENDING, task.Status)
}