package service

import (
	"github.com/google/uuid"
	"taskworker/internal/model"
	"taskworker/internal/store"
	"time"
	"unicode/utf8"
)

type Service struct {
	Db store.MyDatabase
}

// json -> доменная структура -> бизнес-логика -> работа с БД -> json
func (s *Service) ValidateCreatingTask(t models.CreatingTaskDTO) (*models.Task, models.Error) {
	errItems := make([]models.ErrItem, 0, 6)
	//validation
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
		if t.DueDate != "" {
			errItems = append(errItems, models.ErrItem{Field: "deadline", Message: "deadline must be in rfc3339 format", Rule: "allowed_rfc3339"})
		} else {
			t.DueDate = time.Now().Format(time.RFC3339)
		}
	} else {
		if deadline.Before(time.Now()) {
			errItems = append(errItems, models.ErrItem{Field: "deadline", Message: "deadline must be later than now", Rule: "allowed_rfc3339"})

		}
	}
	//end of validation

	if len(errItems) == 0 {
		task := models.Task{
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
		res := models.Error{}
		return &task, res
	}
	return &models.Task{}, models.Error{Code: "validation_error", Message: "Ошибка во время валидации", Details: errItems}

}
func (s *Service) SaveCreatedTask(task *models.Task) {
	s.Db.Put(task)
}
func (s *Service) GettingTasks(dto models.QueryForDatabaseDTO) ([]*models.Task, models.Error) {
	tasks := s.Db.Get(dto)
	if len(tasks) == 0 {
		errorNF := models.Error{
			Code:    "not_found",
			Message: "Ресурс не найден",
			Details: []models.ErrItem{{Message: "База не нашла задачу по данному ID"}},
		}
		return []*models.Task{}, errorNF
	}
	return tasks, models.Error{}
}
func (s *Service) DeletingTask(id string) models.Error {
	if len(s.Db.Get(models.QueryForDatabaseDTO{Id: id})) != 0 {
		s.Db.Delete(id)
		return models.Error{}
	}
	return models.Error{Code: "not_found", Message: "Ресурс не найден", Details: make([]models.ErrItem, 0)}

}
func (s *Service) ValidateUpdatingTask(dto models.CreatingTaskDTO) (models.CreatingTaskDTO, models.Error) {
	errItems := make([]models.ErrItem, 0, 6)
	if utf8.RuneCountInString(dto.Title) > 200 {
		errItems = append(errItems, models.ErrItem{Field: "title", Message: "length must be greater than 0 but less than 200", Rule: "length"})
	}
	if utf8.RuneCountInString(dto.Content) > 5000 {
		errItems = append(errItems, models.ErrItem{Field: "content", Message: "length must be less than 5000", Rule: "length"})
	}
	if dto.Status != "to_do" && dto.Status != "in_progress" && dto.Status != "done" && dto.Status != "" {
		errItems = append(errItems, models.ErrItem{Field: "status", Message: "allow to_do/in_progress/done only", Rule: "allowed_values"})
	}
	if dto.Priority != "high" && dto.Priority != "normal" && dto.Priority != "low" && dto.Priority != "" {
		errItems = append(errItems, models.ErrItem{Field: "priority", Message: "allow low/normal/high only", Rule: "allowed_values"})
	}
	if len(dto.Tags) > 10 {
		errItems = append(errItems, models.ErrItem{Field: "tags", Message: "length must be less than 11", Rule: "max_length"})
	}
	for _, v := range dto.Tags {
		if utf8.RuneCountInString(v) < 1 || utf8.RuneCountInString(v) > 32 {
			errItems = append(errItems, models.ErrItem{Field: "tag", Message: "length must be between 1 and 32 chars", Rule: "length"})

		}
	}
	if deadline, err := time.Parse(time.RFC3339, dto.DueDate); err != nil {
		if dto.DueDate != "" {
			errItems = append(errItems, models.ErrItem{Field: "deadline", Message: "deadline must be in rfc3339 format", Rule: "allowed_rfc3339"})
		}
	} else {
		if deadline.Before(time.Now()) {
			errItems = append(errItems, models.ErrItem{Field: "deadline", Message: "deadline must be later than now", Rule: "allowed_rfc3339"})

		}
	}
	if len(errItems) == 0 {
		return dto, models.Error{}
	}
	return models.CreatingTaskDTO{}, models.Error{Code: "validation_error", Message: "Ошибка во время валидации", Details: errItems}
}
func (s *Service) SetUpdatedTask(dto models.CreatingTaskDTO, id string) *models.Task {
	s.Db.Update(id, dto)
	tasks := s.Db.Get(models.QueryForDatabaseDTO{Id: id})
	return tasks[0]
}
