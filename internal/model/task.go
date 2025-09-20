package models

type Task struct {
	Id        string
	Title     string   `json:"title"`
	Content   string   `json:"content"`
	Status    string   `json:"status"`
	Priority  string   `json:"priority"`
	Tags      []string `json:"tags"`
	DueDate   string   `json:"dueDate"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
}

type ErrInvalidJSON error
type ErrValidation error
type ErrNotFound error
type ErrBadRequest error
type ErrInternal error
