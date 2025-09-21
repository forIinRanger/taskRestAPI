package service

import (
	"github.com/google/uuid"
	"taskworker/internal/model"
	"time"
	"unicode/utf8"
)

func ValidateCreatingTask(t *models.TaskRequest) (bool, *models.Error, *models.Task) {
	errItems := make([]models.ErrItem, 0, 6)
	if t.Title == "" || utf8.RuneCountInString(t.Title) > 200 {
		errItems = append(errItems, models.ErrItem{Field: "title", Message: "length must be greater than 0 but less than 200", Rule: "length"})
	}
	if utf8.RuneCountInString(t.Content) > 5000 {
		errItems = append(errItems, models.ErrItem{Field: "content", Message: "length must be less than 5000", Rule: "length"})

	}
	if t.Status != "to_do" && t.Status != "in_progress" && t.Status != "done" {
		if t.Status == "" {
			t.Status = "to_do"
		} else {
			errItems = append(errItems, models.ErrItem{Field: "status", Message: "allow to_do/in_progress/done only", Rule: "allowed_values"})

		}

	}
	if t.Priority != "high" && t.Priority != "normal" && t.Priority != "low" {
		if t.Priority == "" {
			t.Priority = "normal"
		} else {
			errItems = append(errItems, models.ErrItem{Field: "priority", Message: "allow low/normal/high only", Rule: "allowed_values"})

		}

	}
	if len(t.Tags) > 10 {
		errItems = append(errItems, models.ErrItem{Field: "tags", Message: "length must be less than 11", Rule: "max_length"})

	}
	for _, v := range t.Tags {
		if utf8.RuneCountInString(v) < 1 || utf8.RuneCountInString(v) > 32 {
			errItems = append(errItems, models.ErrItem{Field: "tag", Message: "length must be between 1 and 32 chars", Rule: "length"})

		}
	}
	if deadline, err := time.Parse(time.RFC3339, t.DueDate); err != nil {
		errItems = append(errItems, models.ErrItem{Field: "deadline", Message: "deadline must be in rfc3339 format", Rule: "allowed_rfc3339"})
	} else {
		if deadline.Before(time.Now()) {
			errItems = append(errItems, models.ErrItem{Field: "deadline", Message: "deadline must be later than now", Rule: "allowed_rfc3339"})

		}
	}
	if len(errItems) == 0 {
		task := models.Task{
			Id:        uuid.NewString(),
			CreatedAt: time.Now().Format(time.RFC3339),
			UpdatedAt: time.Now().Format(time.RFC3339),
			Title:     t.Title,
			Content:   t.Content,
			Status:    t.Status,
			Priority:  t.Priority,
			Tags:      t.Tags,
			DueDate:   t.DueDate,
		}
		res := models.Error{}
		return true, &res, &task
	}
	res := models.Error{Code: "validation_error", Message: "Ошибка во время валидации", Details: errItems}
	return false, &res, &models.Task{}

}
