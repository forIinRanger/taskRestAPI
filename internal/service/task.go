package service

import (
	"taskworker/internal/model"
	"time"
	"unicode/utf8"
)

func ValidateAndFillTask(t *models.Task) bool { //TODO: rewrite following new signature of func
	// TODO: понять, как имплементировать ошибки, в виде структур или просто errors.New и как их вызывать.
	// TODO: дело в том, что нужно возвращать json ошибки, а в нем список всех несовпавших с валидацией критериев
	if t.Title == "" || utf8.RuneCountInString(t.Title) > 200 {
		return false
	}
	if utf8.RuneCountInString(t.Content) > 5000 {
		return false
	}
	if t.Status != "to_do" && t.Status != "in_progress" && t.Status != "done" {
		if t.Status == "" {
			t.Status = "to_do"
		} else {
			return false
		}

	}
	if t.Priority != "high" && t.Priority != "normal" && t.Priority != "low" {
		if t.Priority == "" {
			t.Priority = "normal"
		} else {
			return false
		}

	}
	if len(t.Tags) > 10 {
		return false
	}
	for _, v := range t.Tags {
		if utf8.RuneCountInString(v) < 1 || utf8.RuneCountInString(v) > 32 {
			return false
		}
	}
	if deadline, err := time.Parse(time.RFC3339, t.DueDate); err != nil && t.DueDate != "" {
		if time.Since(deadline) > 0 {
		}
		return false
	}
	t.CreatedAt = time.Now().Format(time.RFC3339)
	t.UpdatedAt = t.CreatedAt
	return true
}
