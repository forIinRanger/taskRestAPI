package models

import "time"

type Task struct {
	Id        string   `json:"id"`
	Title     string   `json:"title"`
	Content   string   `json:"content"`
	Status    string   `json:"status"`
	Priority  string   `json:"priority"`
	Tags      []string `json:"tags"`
	DueDate   string   `json:"dueDate"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
}

type RequestInfo struct {
	Id       string
	Duration time.Duration
	Start    time.Time
}

type TaskRequest struct {
	Title    string   `json:"title" validate:"required"`
	Content  string   `json:"content" validate:"min=0,max=5000"`
	Status   string   `json:"status" validate:"omitempty,oneof=to_do in_progress done"`
	Priority string   `json:"priority" validate:"omitempty,oneof=low normal high"`
	Tags     []string `json:"tags" validate:"max=10"`
	DueDate  string   `json:"dueDate"`
}

type ValidationResult struct {
	Succeed bool
	Errors  []ErrItem
}
