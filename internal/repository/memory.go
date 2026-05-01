package repository

import (
	"errors"
	"sync"
	"task-manager/internal/domain"
)

type MemoryRepo struct {
	data map[string]*domain.Task
	mu   sync.RWMutex
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{
		data: make(map[string]*domain.Task),
	}
}

func (r *MemoryRepo) Create(task *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[task.ID] = task
	return nil
}

func (r *MemoryRepo) GetByID(id string) (*domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	task, ok := r.data[id]
	if !ok {
		return nil, domain.ErrNotFound
		// return nil, errors.New("task not found")
	}
	return task, nil
}

func (r *MemoryRepo) Update(task *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.data[task.ID]; !ok {
		return errors.New("task not found")
	}
	r.data[task.ID] = task
	return nil
}

func (r *MemoryRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.data[id]; !ok {
		return errors.New("task not found")
	}
	delete(r.data, id)
	return nil
}

func (r *MemoryRepo) List() ([]*domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var tasks []*domain.Task
	for _, t := range r.data {
		tasks = append(tasks, t)
	}
	return tasks, nil
}