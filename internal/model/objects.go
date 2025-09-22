package models

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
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

type Request struct {
	Task
	Filters  url.Values
	Id       string
	Duration time.Duration
	Start    time.Time
	Method   string
	Response int
}

func NewRequest(r *http.Request) (*Request, ErrorResponse) {
	req := Request{}
	req.Mu.Lock()
	req.Id = fmt.Sprintf("%05d", rand.Intn(99999))
	req.Start = time.Now()
	req.Method = r.Method
	req.Filters = r.URL.Query()
	req.Mu.Unlock()
	if r.Method == "POST" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			errResp := ErrorResponse{Error: Error{Code: "invalid_json", Message: "Неверный формат JSON", Details: make([]ErrItem, 0)}, RequestId: req.Id}
			return &req, errResp
		}
		return &req, ErrorResponse{}
	}
	if r.Method == "PATCH" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			errResp := ErrorResponse{Error: Error{Code: "invalid_json", Message: "Неверный формат JSON", Details: make([]ErrItem, 0)}, RequestId: req.Id}
			return &req, errResp
		}
		urlPath := r.URL.String()
		subStr := strings.Split(urlPath, "/")
		if len(subStr) == 3 {
			req.TaskId = subStr[2]
			return &req, ErrorResponse{}
		}
		errResp := ErrorResponse{Error: Error{Code: "bad_request", Message: "Неверные параметры запроса", Details: make([]ErrItem, 0)}, RequestId: req.Id}
		return &req, errResp

	}
	urlPath := strings.Split(r.URL.Path, "/")
	if len(urlPath) == 3 {
		req.TaskId = urlPath[2]
	}

	return &req, ErrorResponse{}
}

type GetByQueryResponse struct {
	Items      []*Task `json:"items"`
	Page       int     `json:"page"`
	PageSize   int     `json:"pageSize"`
	Total      int     `json:"total"`
	TotalPages int     `json:"totalPages"`
}
