package transform

import (
	"github.com/google/uuid"
	"math"
	"net/url"
	"strconv"
	"taskworker/internal/domain"
	"time"
)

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

func MakeDTOforDB(query url.Values) QueryForDatabaseDTO {
	page, err1 := strconv.Atoi(query.Get("page"))
	pageSize, err2 := strconv.Atoi(query.Get("pageSize"))
	if err1 != nil || err2 != nil {
		page = 1
		pageSize = 10
	}
	dto := QueryForDatabaseDTO{
		Status:   query.Get("status"),
		Tags:     query["tag"],
		Q:        query.Get("q"),
		Sort:     query.Get("sort"),
		Page:     page,
		PageSize: pageSize,
	}
	return dto
}

type GetQueryResponseDTO struct {
	Items      []*domain.Task `json:"items"`
	Page       int            `json:"page"`
	PageSize   int            `json:"pageSize"`
	Total      int            `json:"total"`
	TotalPages int            `json:"totalPages"`
}

func MakeDTOGetResponse(tasks []*domain.Task, page, pageSize int) GetQueryResponseDTO {
	begin := min((page-1)*pageSize, len(tasks))
	end := min((page)*(pageSize), len(tasks))
	return GetQueryResponseDTO{
		Items:      tasks[begin:end],
		Page:       page,
		PageSize:   pageSize,
		Total:      len(tasks),
		TotalPages: int(math.Ceil(float64(len(tasks)) / float64(pageSize))),
	}
}

func MakeTaskFromDTO(t CreatingTaskDTO) *domain.Task {
	return &domain.Task{
		TaskId:    uuid.NewString(),
		CreatedAt: time.Now().Format(time.RFC3339),
		UpdatedAt: time.Now().Format(time.RFC3339),
		Title:     t.Title,
		Content:   t.Content,
		Status:    t.Status,
		Priority:  t.Priority,
		Tags:      t.Tags,
		DueDate:   t.DueDate,
	}
}
