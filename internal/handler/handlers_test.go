package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/gorilla/mux"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	models "taskworker/internal/domain"
	http2 "taskworker/internal/http"
	"taskworker/internal/http/transform"
	logger2 "taskworker/pkg/logger"
	"testing"
)

type want struct {
	status int
	body   string
	hdr    map[string]string
}

func createServer() *mux.Router {
	router := mux.NewRouter()
	logger := logger2.NewLogger()
	router.Use(logger.Logging)
	return router
}
func TestHandler_HandlerCreateTask_Success(t *testing.T) {
	handler := http2.NewServer()
	router := createServer()
	router.HandleFunc("/tasks", handler.HandlerCreateTask).Methods("POST")

	tests := []struct {
		name string
		req  func() *http.Request
		want want
	}{
		{name: "ok",
			req: func() *http.Request {
				body := `{"title": "Проект", "content": "Текст", "priority": "high", "dueDate": "2025-09-28T18:00:00Z"}`
				r := httptest.NewRequest("POST", "/tasks", strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				return r
			},
			want: want{status: http.StatusCreated, body: `{}`, hdr: map[string]string{"Content-Type": "application/json", "Location": "/tasks/"}},
		},
		{name: "unprocessable_entity",
			req: func() *http.Request {
				body := `{"title": "Проект", "content": "Текст", "priority": "high123", "dueDate": "2025-09-28T18:00:00Z"}`
				r := httptest.NewRequest("POST", "/tasks", strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				return r
			},
			want: want{status: http.StatusUnprocessableEntity, body: "", hdr: map[string]string{"Content-Type": "application/json", "Location": "/tasks/"}},
		},
		{name: "invalid_json",
			req: func() *http.Request {
				body := `wtf`
				r := httptest.NewRequest("POST", "/tasks", strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				return r
			},
			want: want{status: http.StatusBadRequest, body: "", hdr: map[string]string{"Content-Type": "application/json", "Location": "/tasks/"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, tc.req())
			if rr.Code != tc.want.status {
				t.Errorf("Wtf with Status: %d", rr.Code)
			}
			if rr.Header().Get("Content-Type") != tc.want.hdr["Content-Type"] {
				t.Errorf("Wtf with Content-Type: %s", rr.Header().Get("Content-Type"))
			}
			if strings.Contains(rr.Header().Get("Location"), tc.want.hdr["Location"]) {
				t.Errorf("Wtf with Location: %s", rr.Header().Get("Location"))
			}
		})
	}
}
func TestHandler_HandlerGettingTaskByQuery_AllTasks(t *testing.T) {
	handler := http2.NewServer()
	router := createServer()
	tasks := []*models.Task{
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440001",
			Title:     "Реализовать REST API для управления задачами",
			Content:   "Создать endpoints для CRUD операций с задачами, включая валидацию входных данных и обработку ошибок",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"backend", "api", "go"},
			DueDate:   "2024-12-31T23:59:59Z",
			CreatedAt: "2024-09-20T10:00:00Z",
			UpdatedAt: "2024-09-24T15:30:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440002",
			Title:     "Написать unit тесты",
			Content:   "Покрыть тестами все handler, service и repository слои приложения",
			Status:    "to_do",
			Priority:  "normal",
			Tags:      []string{"testing", "quality"},
			DueDate:   "2024-10-15T18:00:00Z",
			CreatedAt: "2024-09-22T09:15:00Z",
			UpdatedAt: "2024-09-22T09:15:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440003",
			Title:     "Настроить CI/CD pipeline",
			Content:   "Автоматизировать процесс сборки, тестирования и деплоя приложения",
			Status:    "done",
			Priority:  "normal",
			Tags:      []string{"devops", "automation", "ci-cd"},
			DueDate:   "", // null
			CreatedAt: "2024-09-15T14:20:00Z",
			UpdatedAt: "2024-09-21T16:45:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440004",
			Title:     "Оптимизировать производительность базы данных",
			Content:   "Проанализировать медленные запросы и создать необходимые индексы",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"database", "performance", "optimization"},
			DueDate:   "2024-11-30T12:00:00Z",
			CreatedAt: "2024-09-18T11:30:00Z",
			UpdatedAt: "2024-09-23T14:22:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440005",
			Title:     "Документация API",
			Content:   "Создать OpenAPI спецификацию и описание всех endpoints",
			Status:    "to_do",
			Priority:  "low",
			Tags:      []string{"documentation", "api", "openapi"},
			DueDate:   "2025-01-15T10:00:00Z",
			CreatedAt: "2024-09-19T08:45:00Z",
			UpdatedAt: "2024-09-19T08:45:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440006",
			Title:     "Рефакторинг legacy кода",
			Content:   "Переписать старые модули с использованием современных подходов и паттернов",
			Status:    "done",
			Priority:  "normal",
			Tags:      []string{"refactoring", "cleanup", "modernization"},
			DueDate:   "", // null
			CreatedAt: "2024-08-10T13:20:00Z",
			UpdatedAt: "2024-09-10T17:30:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440007",
			Title:     "Безопасность приложения",
			Content:   "Провести аудит безопасности и устранить найденные уязвимости",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"security", "audit", "vulnerability"},
			DueDate:   "2024-10-31T23:59:59Z",
			CreatedAt: "2024-09-12T16:10:00Z",
			UpdatedAt: "2024-09-24T11:15:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440008",
			Title:     "Мониторинг и логирование",
			Content:   "Настроить систему мониторинга метрик и централизованное логирование",
			Status:    "to_do",
			Priority:  "normal",
			Tags:      []string{"monitoring", "logging", "observability"},
			DueDate:   "2024-11-15T14:30:00Z",
			CreatedAt: "2024-09-21T12:00:00Z",
			UpdatedAt: "2024-09-21T12:00:00Z",
		},
	}
	for _, task := range tasks {
		handler.Service.Db.Insert(context.Background(), task)
	}
	tests := []struct {
		name string
		req  func() *http.Request
		want want
	}{
		{name: "ok",
			req: func() *http.Request {
				r := httptest.NewRequest("GET", "/tasks?", nil)
				r.Header.Set("Content-Type", "application/json")
				return r
			},
			want: want{status: http.StatusOK, body: ``, hdr: map[string]string{"Content-Type": "application/json", "Length": "8"}},
		},
	}
	for _, tc := range tests {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, tc.req())
		var response transform.GetQueryResponseDTO
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		if err != nil {
			t.Fatalf("failed to parse JSON: %s", err)
		}
		length, _ := strconv.Atoi(tc.want.hdr["Length"])
		if len(response.Items) != length {
			t.Error("Должно было вернуться больше задач")
		}
		if rr.Code != tc.want.status {
			t.Errorf("Wtf with Status: %d", rr.Code)
		}
		if rr.Header().Get("Content-Type") != tc.want.hdr["Content-Type"] {
			t.Errorf("Wtf with Content-Type: %s", rr.Header().Get("Content-Type"))
		}
	}

	//
	//req = httptest.NewRequest("GET", "/tasks?status=to_do", nil)
	//rr = httptest.NewRecorder()
	//response = transform.GetQueryResponseDTO{}
	//router.ServeHTTP(rr, req)
	//
	//err = json.Unmarshal(rr.Body.Bytes(), &response)
	//if err != nil {
	//	t.Fatalf("failed to parse JSON %s", err)
	//}
	//if len(response.Items) != 3 {
	//	t.Error("Задач со статусом to_do должно было вернуться больше (или меньше)")
	//}
	//
	//req = httptest.NewRequest("GET", "/tasks?tag=api", nil)
	//rr = httptest.NewRecorder()
	//response = transform.GetQueryResponseDTO{}
	//router.ServeHTTP(rr, req)
	//
	//err = json.Unmarshal(rr.Body.Bytes(), &response)
	//if err != nil {
	//	t.Fatalf("failed to parse JSON %s", err)
	//}
	//if len(response.Items) != 2 {
	//	t.Error("Задач с тэгом api должно было вернуться больше (или меньше)")
	//}
	//
	//req = httptest.NewRequest("GET", "/tasks?q=процесс", nil)
	//rr = httptest.NewRecorder()
	//response = transform.GetQueryResponseDTO{}
	//router.ServeHTTP(rr, req)
	//
	//err = json.Unmarshal(rr.Body.Bytes(), &response)
	//if err != nil {
	//	t.Fatalf("failed to parse JSON %s", err)
	//}
	//if len(response.Items) != 1 {
	//	t.Error("Задач, которые содержат слово ПРОЦЕСС должно было вернуться больше (или меньше)")
	//}
	//if response.Items[0].TaskId != "550e8400-e29b-41d4-a716-446655440003" {
	//	t.Error("Вернулась не та задача")
	//}
	//
	//req = httptest.NewRequest("GET", "/tasks?sort=priority,desc", nil)
	//rr = httptest.NewRecorder()
	//response = transform.GetQueryResponseDTO{}
	//router.ServeHTTP(rr, req)
	//
	//err = json.Unmarshal(rr.Body.Bytes(), &response)
	//if err != nil {
	//	t.Fatalf("failed to parse JSON %s", err)
	//}
	//if len(response.Items) != 8 {
	//	t.Error("Задач должно было вернуться больше (или меньше)")
	//}
	//if !(response.Items[0].Priority == response.Items[1].Priority && response.Items[2].Priority == "high" && response.Items[2].Priority == response.Items[1].Priority) {
	//	t.Error("Сортировка была неуспешна")
	//}
	//
	//req = httptest.NewRequest("GET", "/tasks?page=3&pageSize=2", nil)
	//rr = httptest.NewRecorder()
	//response = transform.GetQueryResponseDTO{}
	//router.ServeHTTP(rr, req)
	//
	//err = json.Unmarshal(rr.Body.Bytes(), &response)
	//if err != nil {
	//	t.Fatalf("failed to parse JSON %s", err)
	//}
	//if len(response.Items) != 2 {
	//	t.Error("Задач должно было вернуться больше (или меньше)")
	//}
	//if response.Page != 3 || response.PageSize != 2 || response.TotalPages != 4 || response.Total != 8 {
	//	t.Error("Пагинация пососала")
	//}

}
func TestHandler_HandlerGetTaskByID(t *testing.T) {
	handler := http2.NewServer()
	router := mux.NewRouter()
	router.HandleFunc("/tasks/{id}", handler.HandlerGetTaskByID).Methods("GET")
	tasks := []*models.Task{
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440001",
			Title:     "Реализовать REST API для управления задачами",
			Content:   "Создать endpoints для CRUD операций с задачами, включая валидацию входных данных и обработку ошибок",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"backend", "api", "go"},
			DueDate:   "2024-12-31T23:59:59Z",
			CreatedAt: "2024-09-20T10:00:00Z",
			UpdatedAt: "2024-09-24T15:30:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440002",
			Title:     "Написать unit тесты",
			Content:   "Покрыть тестами все handler, service и repository слои приложения",
			Status:    "to_do",
			Priority:  "normal",
			Tags:      []string{"testing", "quality"},
			DueDate:   "2024-10-15T18:00:00Z",
			CreatedAt: "2024-09-22T09:15:00Z",
			UpdatedAt: "2024-09-22T09:15:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440003",
			Title:     "Настроить CI/CD pipeline",
			Content:   "Автоматизировать процесс сборки, тестирования и деплоя приложения",
			Status:    "done",
			Priority:  "normal",
			Tags:      []string{"devops", "automation", "ci-cd"},
			DueDate:   "", // null
			CreatedAt: "2024-09-15T14:20:00Z",
			UpdatedAt: "2024-09-21T16:45:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440004",
			Title:     "Оптимизировать производительность базы данных",
			Content:   "Проанализировать медленные запросы и создать необходимые индексы",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"database", "performance", "optimization"},
			DueDate:   "2024-11-30T12:00:00Z",
			CreatedAt: "2024-09-18T11:30:00Z",
			UpdatedAt: "2024-09-23T14:22:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440005",
			Title:     "Документация API",
			Content:   "Создать OpenAPI спецификацию и описание всех endpoints",
			Status:    "to_do",
			Priority:  "low",
			Tags:      []string{"documentation", "api", "openapi"},
			DueDate:   "2025-01-15T10:00:00Z",
			CreatedAt: "2024-09-19T08:45:00Z",
			UpdatedAt: "2024-09-19T08:45:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440006",
			Title:     "Рефакторинг legacy кода",
			Content:   "Переписать старые модули с использованием современных подходов и паттернов",
			Status:    "done",
			Priority:  "normal",
			Tags:      []string{"refactoring", "cleanup", "modernization"},
			DueDate:   "", // null
			CreatedAt: "2024-08-10T13:20:00Z",
			UpdatedAt: "2024-09-10T17:30:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440007",
			Title:     "Безопасность приложения",
			Content:   "Провести аудит безопасности и устранить найденные уязвимости",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"security", "audit", "vulnerability"},
			DueDate:   "2024-10-31T23:59:59Z",
			CreatedAt: "2024-09-12T16:10:00Z",
			UpdatedAt: "2024-09-24T11:15:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440008",
			Title:     "Мониторинг и логирование",
			Content:   "Настроить систему мониторинга метрик и централизованное логирование",
			Status:    "to_do",
			Priority:  "normal",
			Tags:      []string{"monitoring", "logging", "observability"},
			DueDate:   "2024-11-15T14:30:00Z",
			CreatedAt: "2024-09-21T12:00:00Z",
			UpdatedAt: "2024-09-21T12:00:00Z",
		},
	}
	for _, task := range tasks {
		handler.Service.Db.Insert(context.Background(), task)
	}
	req := httptest.NewRequest("GET", "/tasks/550e8400-e29b-41d4-a716-446655440008", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var response models.Task
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("failed to parse JSON %s", err)
	}
	if response.Title != "Мониторинг и логирование" {
		t.Error("Вывелась не та задача")
	}

	router = mux.NewRouter()
	req = httptest.NewRequest("GET", "/tasks/12345678", nil)
	rr1 := httptest.NewRecorder()
	router.ServeHTTP(rr1, req)

	if rr1.Code != http.StatusNotFound {
		t.Errorf("Хэндлер вывел неправильный заголовок ответа %d", rr.Code)
	}

}

func TestHandler_HandlerUpdateTask(t *testing.T) {
	handler := http2.NewServer()
	router := mux.NewRouter()
	router.HandleFunc("/tasks/{id}", handler.HandlerUpdateTask).Methods("PATCH")
	tasks := []*models.Task{
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440001",
			Title:     "Реализовать REST API для управления задачами",
			Content:   "Создать endpoints для CRUD операций с задачами, включая валидацию входных данных и обработку ошибок",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"backend", "api", "go"},
			DueDate:   "2024-12-31T23:59:59Z",
			CreatedAt: "2024-09-20T10:00:00Z",
			UpdatedAt: "2024-09-24T15:30:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440002",
			Title:     "Написать unit тесты",
			Content:   "Покрыть тестами все handler, service и repository слои приложения",
			Status:    "to_do",
			Priority:  "normal",
			Tags:      []string{"testing", "quality"},
			DueDate:   "2024-10-15T18:00:00Z",
			CreatedAt: "2024-09-22T09:15:00Z",
			UpdatedAt: "2024-09-22T09:15:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440003",
			Title:     "Настроить CI/CD pipeline",
			Content:   "Автоматизировать процесс сборки, тестирования и деплоя приложения",
			Status:    "done",
			Priority:  "normal",
			Tags:      []string{"devops", "automation", "ci-cd"},
			DueDate:   "", // null
			CreatedAt: "2024-09-15T14:20:00Z",
			UpdatedAt: "2024-09-21T16:45:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440004",
			Title:     "Оптимизировать производительность базы данных",
			Content:   "Проанализировать медленные запросы и создать необходимые индексы",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"database", "performance", "optimization"},
			DueDate:   "2024-11-30T12:00:00Z",
			CreatedAt: "2024-09-18T11:30:00Z",
			UpdatedAt: "2024-09-23T14:22:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440005",
			Title:     "Документация API",
			Content:   "Создать OpenAPI спецификацию и описание всех endpoints",
			Status:    "to_do",
			Priority:  "low",
			Tags:      []string{"documentation", "api", "openapi"},
			DueDate:   "2025-01-15T10:00:00Z",
			CreatedAt: "2024-09-19T08:45:00Z",
			UpdatedAt: "2024-09-19T08:45:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440006",
			Title:     "Рефакторинг legacy кода",
			Content:   "Переписать старые модули с использованием современных подходов и паттернов",
			Status:    "done",
			Priority:  "normal",
			Tags:      []string{"refactoring", "cleanup", "modernization"},
			DueDate:   "", // null
			CreatedAt: "2024-08-10T13:20:00Z",
			UpdatedAt: "2024-09-10T17:30:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440007",
			Title:     "Безопасность приложения",
			Content:   "Провести аудит безопасности и устранить найденные уязвимости",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"security", "audit", "vulnerability"},
			DueDate:   "2024-10-31T23:59:59Z",
			CreatedAt: "2024-09-12T16:10:00Z",
			UpdatedAt: "2024-09-24T11:15:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440008",
			Title:     "Мониторинг и логирование",
			Content:   "Настроить систему мониторинга метрик и централизованное логирование",
			Status:    "to_do",
			Priority:  "normal",
			Tags:      []string{"monitoring", "logging", "observability"},
			DueDate:   "2024-11-15T14:30:00Z",
			CreatedAt: "2024-09-21T12:00:00Z",
			UpdatedAt: "2024-09-21T12:00:00Z",
		},
	}
	for _, task := range tasks {
		handler.Service.Db.Insert(context.Background(), task)
	}
	dto := transform.CreatingTaskDTO{Title: "Сияй-Сиди Пайп"}
	jsondump, _ := json.Marshal(dto)
	req := httptest.NewRequest("PATCH", "/tasks/550e8400-e29b-41d4-a716-446655440003", bytes.NewBuffer(jsondump))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var response models.Task
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("failed to parse JSON %s", err)
	}
	if response.Title != "Сияй-Сиди Пайп" {
		t.Error("Задача не изменилась")
	}

	router = mux.NewRouter()
	dto = transform.CreatingTaskDTO{Title: "123", DueDate: "huy"}
	jsondump, _ = json.Marshal(dto)
	req = httptest.NewRequest("PATCH", "/tasks/550e8400-e29b-41d4-a716-446655440003", bytes.NewBuffer(jsondump))
	rr1 := httptest.NewRecorder()
	router.ServeHTTP(rr1, req)

	if rr1.Code != http.StatusUnprocessableEntity {
		t.Error("Неправильно обработан невалидный запрос на изменение задачи")
	}
	router = mux.NewRouter()
	dto = transform.CreatingTaskDTO{Title: "123"}
	jsondump, _ = json.Marshal(dto)
	req = httptest.NewRequest("PATCH", "/tasks/12345678", bytes.NewBuffer(jsondump))
	rr2 := httptest.NewRecorder()
	router.ServeHTTP(rr2, req)

	if rr2.Code != http.StatusNotFound {
		t.Error("Эта задача должна быть не найдена.")
	}

}

func TestHandler_HandlerDeleteTask(t *testing.T) {
	handler := http2.NewServer()
	router := mux.NewRouter()
	router.HandleFunc("/tasks/{id}", handler.HandlerDeleteTask).Methods("DELETE")
	tasks := []*models.Task{
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440001",
			Title:     "Реализовать REST API для управления задачами",
			Content:   "Создать endpoints для CRUD операций с задачами, включая валидацию входных данных и обработку ошибок",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"backend", "api", "go"},
			DueDate:   "2024-12-31T23:59:59Z",
			CreatedAt: "2024-09-20T10:00:00Z",
			UpdatedAt: "2024-09-24T15:30:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440002",
			Title:     "Написать unit тесты",
			Content:   "Покрыть тестами все handler, service и repository слои приложения",
			Status:    "to_do",
			Priority:  "normal",
			Tags:      []string{"testing", "quality"},
			DueDate:   "2024-10-15T18:00:00Z",
			CreatedAt: "2024-09-22T09:15:00Z",
			UpdatedAt: "2024-09-22T09:15:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440003",
			Title:     "Настроить CI/CD pipeline",
			Content:   "Автоматизировать процесс сборки, тестирования и деплоя приложения",
			Status:    "done",
			Priority:  "normal",
			Tags:      []string{"devops", "automation", "ci-cd"},
			DueDate:   "", // null
			CreatedAt: "2024-09-15T14:20:00Z",
			UpdatedAt: "2024-09-21T16:45:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440004",
			Title:     "Оптимизировать производительность базы данных",
			Content:   "Проанализировать медленные запросы и создать необходимые индексы",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"database", "performance", "optimization"},
			DueDate:   "2024-11-30T12:00:00Z",
			CreatedAt: "2024-09-18T11:30:00Z",
			UpdatedAt: "2024-09-23T14:22:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440005",
			Title:     "Документация API",
			Content:   "Создать OpenAPI спецификацию и описание всех endpoints",
			Status:    "to_do",
			Priority:  "low",
			Tags:      []string{"documentation", "api", "openapi"},
			DueDate:   "2025-01-15T10:00:00Z",
			CreatedAt: "2024-09-19T08:45:00Z",
			UpdatedAt: "2024-09-19T08:45:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440006",
			Title:     "Рефакторинг legacy кода",
			Content:   "Переписать старые модули с использованием современных подходов и паттернов",
			Status:    "done",
			Priority:  "normal",
			Tags:      []string{"refactoring", "cleanup", "modernization"},
			DueDate:   "", // null
			CreatedAt: "2024-08-10T13:20:00Z",
			UpdatedAt: "2024-09-10T17:30:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440007",
			Title:     "Безопасность приложения",
			Content:   "Провести аудит безопасности и устранить найденные уязвимости",
			Status:    "in_progress",
			Priority:  "high",
			Tags:      []string{"security", "audit", "vulnerability"},
			DueDate:   "2024-10-31T23:59:59Z",
			CreatedAt: "2024-09-12T16:10:00Z",
			UpdatedAt: "2024-09-24T11:15:00Z",
		},
		{
			TaskId:    "550e8400-e29b-41d4-a716-446655440008",
			Title:     "Мониторинг и логирование",
			Content:   "Настроить систему мониторинга метрик и централизованное логирование",
			Status:    "to_do",
			Priority:  "normal",
			Tags:      []string{"monitoring", "logging", "observability"},
			DueDate:   "2024-11-15T14:30:00Z",
			CreatedAt: "2024-09-21T12:00:00Z",
			UpdatedAt: "2024-09-21T12:00:00Z",
		},
	}
	for _, task := range tasks {
		handler.Service.Db.Insert(context.Background(), task)
	}
	req := httptest.NewRequest("DELETE", "/tasks/550e8400-e29b-41d4-a716-446655440003", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if len(handler.Service.Db.Tasks) != 7 || len(handler.Service.Db.Get(context.Background(), transform.QueryForDatabaseDTO{Id: "550e8400-e29b-41d4-a716-446655440003"})) != 0 {
		t.Error("Задача не была удалена из базы")
	}
	router = mux.NewRouter()
	req = httptest.NewRequest("DELETE", "/tasks/550e8400-e29b-41d4-a716-446655446666", nil)
	rr1 := httptest.NewRecorder()
	router.ServeHTTP(rr1, req)
	if rr1.Code != http.StatusNotFound {
		t.Error("Удаление несуществующей задачи не работает")
	}

}
