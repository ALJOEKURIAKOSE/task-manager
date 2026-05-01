package domain

import "time"

type Status string

const (
	PENDING     Status = "PENDING"
	IN_PROGRESS Status = "IN_PROGRESS"
	DONE        Status = "DONE"
)

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	DueDate     time.Time `json:"due_date"`
}