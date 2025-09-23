package models

import (
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type Task struct {
	TaskId    string       `json:"id"`
	Title     string       `json:"title"`
	Content   string       `json:"content"`
	Status    string       `json:"status"`
	Priority  string       `json:"priority"`
	Tags      []string     `json:"tags"`
	DueDate   string       `json:"dueDate"`
	CreatedAt string       `json:"createdAt"`
	UpdatedAt string       `json:"updatedAt"`
	Mu        sync.RWMutex `json:"-"`
}
type CreatingTaskDTO struct {
	Title    string   `json:"title"`
	Content  string   `json:"content"`
	Status   string   `json:"status"`
	Priority string   `json:"priority"`
	Tags     []string `json:"tags"`
	DueDate  string   `json:"dueDate"`
}

type QueryForDatabaseDTO struct {
	Id       string
	Status   string
	Tags     []string
	Q        string
	Sort     string
	Page     int
	PageSize int
}
type Request struct {
	Id           string
	Method       string
	Path         string
	ResponseCode int
	StartTime    time.Time
	Duration     time.Duration
	Mu           sync.Mutex
}

func NewRequest(r *http.Request) *Request {
	return &Request{
		Id:        fmt.Sprintf("%05d", rand.Intn(99999)),
		StartTime: time.Now(),
		Method:    r.Method,
		Path:      r.URL.Path,
	}
}

type GetQueryResponseDTO struct {
	Items      []*Task `json:"items"`
	Page       int     `json:"page"`
	PageSize   int     `json:"pageSize"`
	Total      int     `json:"total"`
	TotalPages int     `json:"totalPages"`
}
