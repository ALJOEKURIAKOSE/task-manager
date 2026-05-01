package tests

import (
	"testing"
	"time"

	"task-manager/internal/service"

	"github.com/stretchr/testify/assert"
)


func TestService_Create_DefaultStatus(t *testing.T) {
	repo := NewMockRepo()
	svc := service.NewTaskService(repo)

	task, err := svc.Create("Task", "desc", "", time.Now().Add(24*time.Hour))

	assert.Nil(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, "PENDING", string(task.Status)) // default check
}

func TestService_Update(t *testing.T) {
	repo := NewMockRepo()
	svc := service.NewTaskService(repo)

	task, _ := svc.Create("Old", "", "PENDING", time.Now().Add(24*time.Hour))
	updated, err := svc.UpdateByID(task.ID, "New", "", "DONE", nil)

	assert.Nil(t, err)
	assert.Equal(t, "New", updated.Title)
	assert.Equal(t, "DONE", string(updated.Status))
}

func TestService_Delete(t *testing.T) {
	repo := NewMockRepo()
	svc := service.NewTaskService(repo)

	task, _ := svc.Create("Task", "", "PENDING", time.Now().Add(24*time.Hour))
	err := svc.Delete(task.ID)
	assert.Nil(t, err)
}