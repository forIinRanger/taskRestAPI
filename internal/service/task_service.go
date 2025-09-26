package service

import (
	"context"
	"github.com/google/uuid"
	"taskworker/internal/domain"
	"taskworker/internal/http/response"
	"taskworker/internal/http/transform"
	"taskworker/internal/store"
	"time"
	"unicode/utf8"
)

type Service struct {
	Db store.MyDatabase
}

// json -> доменная структура -> бизнес-логика -> работа с БД -> json
func (s *Service) validateCreatingTask(ctx context.Context, t transform.CreatingTaskDTO) (*domain.Task, error) {
	if ctx.Err() != nil {
		return &domain.Task{}, response.InternalError(ctx.Err(), []response.ErrItem{})
	}
	errItems := make([]response.ErrItem, 0, 6)
	//validation
	if t.Title == "" || utf8.RuneCountInString(t.Title) > 200 {
		errItems = append(errItems, response.ErrItem{Field: "title", Message: "length must be greater than 0 but less than 200", Rule: "length"})
	}
	if utf8.RuneCountInString(t.Content) > 5000 {
		errItems = append(errItems, response.ErrItem{Field: "content", Message: "length must be less than 5000", Rule: "length"})

	}
	if t.Status != "to_do" && t.Status != "in_progress" && t.Status != "done" {
		if t.Status == "" {
			t.Status = "to_do"
		} else {
			errItems = append(errItems, response.ErrItem{Field: "status", Message: "allow to_do/in_progress/done only", Rule: "allowed_values"})

		}

	}
	if t.Priority != "high" && t.Priority != "normal" && t.Priority != "low" {
		if t.Priority == "" {
			t.Priority = "normal"
		} else {
			errItems = append(errItems, response.ErrItem{Field: "priority", Message: "allow low/normal/high only", Rule: "allowed_values"})

		}

	}
	if len(t.Tags) > 10 {
		errItems = append(errItems, response.ErrItem{Field: "tags", Message: "length must be less than 11", Rule: "max_length"})

	}
	for _, v := range t.Tags {
		if utf8.RuneCountInString(v) < 1 || utf8.RuneCountInString(v) > 32 {
			errItems = append(errItems, response.ErrItem{Field: "tag", Message: "length must be between 1 and 32 chars", Rule: "length"})

		}
	}
	if deadline, err := time.Parse(time.RFC3339, t.DueDate); err != nil {
		if t.DueDate != "" {
			errItems = append(errItems, response.ErrItem{Field: "deadline", Message: "deadline must be in rfc3339 format", Rule: "allowed_rfc3339"})
		} else {
			t.DueDate = time.Now().Format(time.RFC3339)
		}
	} else {
		if deadline.Before(time.Now()) {
			errItems = append(errItems, response.ErrItem{Field: "deadline", Message: "deadline must be later than now", Rule: "allowed_rfc3339"})

		}
	}
	//end of validation

	if len(errItems) == 0 {
		task := domain.Task{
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
		return &task, nil
	}
	return &domain.Task{}, response.UnprocessableEntity(nil, errItems)

}
func (s *Service) CreateTask(ctx context.Context, t transform.CreatingTaskDTO) (*domain.Task, error) {
	if ctx.Err() != nil {
		return &domain.Task{}, ctx.Err()
	}
	task, err := s.validateCreatingTask(ctx, t)
	if err != nil {
		return &domain.Task{}, err
	}

	s.Db.Put(ctx, task)
	return task, nil
}
func (s *Service) GettingTasks(ctx context.Context, dto transform.QueryForDatabaseDTO) ([]*domain.Task, error) {
	if ctx.Err() != nil {
		return []*domain.Task{}, response.InternalError(ctx.Err(), []response.ErrItem{})
	}
	tasks := s.Db.Get(ctx, dto)
	if len(tasks) == 0 {
		return []*domain.Task{}, response.NotFound(nil, []response.ErrItem{})
	}
	return tasks, &response.AppError{}
}
func (s *Service) DeleteTask(ctx context.Context, id string) error {
	if ctx.Err() != nil {
		return response.InternalError(ctx.Err(), []response.ErrItem{})
	}
	if len(s.Db.Get(ctx, transform.QueryForDatabaseDTO{Id: id})) != 0 {
		s.Db.Delete(ctx, id)
		return &response.AppError{}
	}
	return response.NotFound(nil, []response.ErrItem{})

}
func (s *Service) validateUpdatingTask(ctx context.Context, dto transform.CreatingTaskDTO) (transform.CreatingTaskDTO, error) {
	if ctx.Err() != nil {
		return transform.CreatingTaskDTO{}, response.InternalError(ctx.Err(), []response.ErrItem{})
	}
	errItems := make([]response.ErrItem, 0, 6)
	if utf8.RuneCountInString(dto.Title) > 200 {
		errItems = append(errItems, response.ErrItem{Field: "title", Message: "length must be greater than 0 but less than 200", Rule: "length"})
	}
	if utf8.RuneCountInString(dto.Content) > 5000 {
		errItems = append(errItems, response.ErrItem{Field: "content", Message: "length must be less than 5000", Rule: "length"})
	}
	if dto.Status != "to_do" && dto.Status != "in_progress" && dto.Status != "done" && dto.Status != "" {
		errItems = append(errItems, response.ErrItem{Field: "status", Message: "allow to_do/in_progress/done only", Rule: "allowed_values"})
	}
	if dto.Priority != "high" && dto.Priority != "normal" && dto.Priority != "low" && dto.Priority != "" {
		errItems = append(errItems, response.ErrItem{Field: "priority", Message: "allow low/normal/high only", Rule: "allowed_values"})
	}
	if len(dto.Tags) > 10 {
		errItems = append(errItems, response.ErrItem{Field: "tags", Message: "length must be less than 11", Rule: "max_length"})
	}
	for _, v := range dto.Tags {
		if utf8.RuneCountInString(v) < 1 || utf8.RuneCountInString(v) > 32 {
			errItems = append(errItems, response.ErrItem{Field: "tag", Message: "length must be between 1 and 32 chars", Rule: "length"})

		}
	}
	if deadline, err := time.Parse(time.RFC3339, dto.DueDate); err != nil {
		if dto.DueDate != "" {
			errItems = append(errItems, response.ErrItem{Field: "deadline", Message: "deadline must be in rfc3339 format", Rule: "allowed_rfc3339"})
		}
	} else {
		if deadline.Before(time.Now()) {
			errItems = append(errItems, response.ErrItem{Field: "deadline", Message: "deadline must be later than now", Rule: "allowed_rfc3339"})

		}
	}
	if len(errItems) == 0 {
		return dto, &response.AppError{}
	}
	return transform.CreatingTaskDTO{}, response.UnprocessableEntity(nil, errItems)
}
func (s *Service) UpdateTask(ctx context.Context, dto transform.CreatingTaskDTO, id string) (*domain.Task, error) {
	if ctx.Err() != nil {
		return &domain.Task{}, ctx.Err()
	}
	validDTO, err := s.validateUpdatingTask(ctx, dto)
	if err != nil {
		return &domain.Task{}, err
	}

	s.Db.Update(ctx, id, validDTO)
	tasks := s.Db.Get(ctx, transform.QueryForDatabaseDTO{Id: id})
	return tasks[0], nil
}
