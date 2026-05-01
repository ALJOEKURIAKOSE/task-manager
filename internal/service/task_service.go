package service

import (
	"errors"
	"sort"
	"time"

	"task-manager/internal/domain"

	"github.com/google/uuid"
)



type TaskService struct {
	repo domain.TaskRepository
}

func NewTaskService(r domain.TaskRepository) *TaskService {
	return &TaskService{repo: r}
}

func (s *TaskService) Create(title, desc string,  status string,due time.Time) (*domain.Task, error) {
	if title == "" {
		return nil, errors.New("title required")
	}
	if due.IsZero() || due.Before(time.Now()) {
		return nil, errors.New("invalid due date")
	}
// default status
	if status == "" {
		status = string(domain.PENDING)
	}

	// validate status
	var taskStatus domain.Status
	switch status {
	case string(domain.PENDING), string(domain.IN_PROGRESS), string(domain.DONE):
		taskStatus = domain.Status(status)
	default:
		return nil, errors.New("invalid status")
	}



	task := &domain.Task{
		ID:          uuid.NewString(),
		Title:       title,
		Description: desc,
		Status:     taskStatus,
		DueDate:     due,
	}

	return task, s.repo.Create(task)
}

func (s *TaskService) Get(id string) (*domain.Task, error) {
	return s.repo.GetByID(id)
}

func (s *TaskService) Update(task *domain.Task) error {
	return s.repo.Update(task)
}

func (s *TaskService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *TaskService) List(status string, page, limit int) ([]*domain.Task, error) {
	tasks, err := s.repo.List()
	if err != nil {
		return nil, err
	}

	// filter
	if status != "" {
		var filtered []*domain.Task
		for _, t := range tasks {
			if string(t.Status) == status {
				filtered = append(filtered, t)
			}
		}
		tasks = filtered
	}

	// sort
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].DueDate.Before(tasks[j].DueDate)
	})

	// pagination
	start := (page - 1) * limit
	end := start + limit

	if start > len(tasks) {
		return []*domain.Task{}, nil
	}
	if end > len(tasks) {
		end = len(tasks)
	}

	return tasks[start:end], nil
}

func (s *TaskService) UpdateByID(id string, title, desc, status string, due *time.Time) (*domain.Task, error) {
	task, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if title != "" {
		task.Title = title
	}

	if desc != "" {
		task.Description = desc
	}

	if status != "" {
		switch status {
		case "PENDING", "IN_PROGRESS", "DONE":
			task.Status = domain.Status(status)
		default:
			return nil, errors.New("invalid status")
		}
	}

	if due != nil {
		if due.Before(time.Now()) {
			return nil, errors.New("due date must be in future")
		}
		task.DueDate = *due
	}

	err = s.repo.Update(task)
	return task, err
}

type TaskServiceInterface interface {
	Create(title, desc, status string, due time.Time) (*domain.Task, error)
	Get(id string) (*domain.Task, error)
	UpdateByID(id, title, desc, status string, due *time.Time) (*domain.Task, error)
	Delete(id string) error
	List(status string, page, limit int) ([]*domain.Task, error)
}