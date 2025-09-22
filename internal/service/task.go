package service

import (
	"encoding/json"
	"github.com/google/uuid"
	"net/http"
	"taskworker/internal/model"
	"time"
	"unicode/utf8"
)

func ValidateCreatingTask(t *models.Request) (*models.Task, models.ErrorResponse) {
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
		res := models.ErrorResponse{}
		return &task, res
	}
	res := models.ErrorResponse{Error: models.Error{Code: "validation_error", Message: "Ошибка во время валидации", Details: errItems}, RequestId: t.Id}
	return &models.Task{}, res

}

func WriteErrorJSON(w http.ResponseWriter, errResp models.ErrorResponse, request *models.Request) {
	w.Header().Add("Content-Type", "application/json")
	switch errResp.Error.Code {
	case "invalid_json":
		w.WriteHeader(http.StatusBadRequest)
		request.Response = http.StatusBadRequest
	case "validation_error":
		w.WriteHeader(http.StatusUnprocessableEntity)
		request.Response = http.StatusUnprocessableEntity
	case "not_found":
		w.WriteHeader(http.StatusNotFound)
		request.Response = http.StatusNotFound
	case "bad_request":
		w.WriteHeader(http.StatusBadRequest)
		request.Response = http.StatusBadRequest
	default:
		w.WriteHeader(http.StatusInternalServerError)
		request.Response = http.StatusInternalServerError
	}
	resp, err := json.Marshal(errResp)
	if err != nil {
		_, err = w.Write([]byte("Error while marshalling response"))
	}
	if _, err = w.Write(resp); err != nil {
		_, err = w.Write([]byte("Internal Server Error"))
	}
}

func WriteSucceedOperationJSON(w http.ResponseWriter, task *models.Task, request *models.Request) {
	resp, err := json.Marshal(task)
	if err != nil {
		errorInternal := models.Error{
			Code:    "internal",
			Message: "Внутренняя ошибка сервера",
			Details: make([]models.ErrItem, 0),
		}
		WriteErrorJSON(w, models.ErrorResponse{Error: errorInternal, RequestId: request.Id}, request)
		return
	}
	w.Header().Add("Content-Type", "application/json")
	w.Header().Add("Location", task.TaskId)
	w.WriteHeader(http.StatusOK)
	request.Response = http.StatusOK
	_, err = w.Write(resp)
	if err != nil {
		errorInternal := models.Error{
			Code:    "internal",
			Message: "Внутренняя ошибка сервера",
			Details: make([]models.ErrItem, 0),
		}
		WriteErrorJSON(w, models.ErrorResponse{Error: errorInternal, RequestId: request.Id}, request)
		return
	}

}
func WriteFilteredTasksJSON(w http.ResponseWriter, resp models.GetByQueryResponse, request *models.Request) {
	res, err := json.Marshal(resp)
	if err != nil {
		errorInternal := models.Error{
			Code:    "internal",
			Message: "Внутренняя ошибка сервера",
			Details: make([]models.ErrItem, 0),
		}
		WriteErrorJSON(w, models.ErrorResponse{Error: errorInternal, RequestId: request.Id}, request)
		return
	}
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	request.Response = http.StatusOK
	_, err = w.Write(res)
	if err != nil {
		errorInternal := models.Error{
			Code:    "internal",
			Message: "Внутренняя ошибка сервера",
			Details: make([]models.ErrItem, 0),
		}
		WriteErrorJSON(w, models.ErrorResponse{Error: errorInternal, RequestId: request.Id}, request)
		return
	}
}

func HasIntersectionSlice(a, b []string) bool {
	set := make(map[string]bool)

	// Добавляем все элементы первого slice в map
	for _, item := range a {
		set[item] = true
	}

	// Проверяем элементы второго slice
	for _, item := range b {
		if set[item] {
			return true
		}
	}

	return false
}
