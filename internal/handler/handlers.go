package handlers

import (
	"context"
	"encoding/json"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
	"math"
	"net/http"
	"strconv"
	"taskworker/internal/model"
	"taskworker/internal/service"
	"taskworker/internal/store"
	"time"
)

type Handler struct {
	Service *service.Service
	Logger  zap.SugaredLogger
	ctx     context.Context
	cancel  context.CancelFunc
}

func NewHandler() *Handler {
	logger, _ := zap.NewDevelopment()
	sugar := logger.Sugar()
	serv := service.Service{Db: store.MyDatabase{}}
	return &Handler{Service: &serv, Logger: *sugar}
}

func (h *Handler) HandlerCreateTask(w http.ResponseWriter, r *http.Request) {
	var request *models.Request
	var dto models.CreatingTaskDTO
	ctx := r.Context()
	request = models.NewRequest(r)

	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		WriteErrorJSON(w, models.Error{Code: "invalid_json", Message: "Неверный формат JSON", Details: []models.ErrItem{}}, request)
		h.Logging(request)
		return
	}
	task, err := h.Service.ValidateCreatingTask(ctx, dto)
	if err.Code != "" {
		WriteErrorJSON(w, err, request)
		h.Logging(request)
		return
	}
	h.Service.SaveCreatedTask(ctx, task)
	WriteSuccessJSON(w, task, request)
	h.Logging(request)

}
func (h *Handler) HandlerGetTaskByID(w http.ResponseWriter, r *http.Request) {
	var request *models.Request
	var dto models.QueryForDatabaseDTO
	ctx := r.Context()
	request = models.NewRequest(r)

	query := mux.Vars(r)
	dto.Id = query["id"]

	if dto.Id == "" {
		WriteErrorJSON(w, models.Error{Code: "bad_request", Message: "Неверные параметры запроса", Details: make([]models.ErrItem, 0)}, request)
		h.Logging(request)
		return
	}
	res, err := h.Service.GettingTasks(ctx, dto)
	if err.Code != "" {
		WriteErrorJSON(w, err, request)
		h.Logging(request)
		return
	}
	WriteSuccessJSON(w, res[0], request)
	h.Logging(request)

}
func (h *Handler) HandlerGettingTaskByQuery(w http.ResponseWriter, r *http.Request) {
	var request *models.Request
	request = models.NewRequest(r)
	ctx := r.Context()

	query := r.URL.Query()
	page, err1 := strconv.Atoi(query.Get("page"))
	pageSize, err2 := strconv.Atoi(query.Get("pageSize"))
	if err1 != nil || err2 != nil {
		page = 1
		pageSize = 10
	}
	dto := models.QueryForDatabaseDTO{
		Status:   query.Get("status"),
		Tags:     query["tag"],
		Q:        query.Get("q"),
		Sort:     query.Get("sort"),
		Page:     page,
		PageSize: pageSize,
	}
	res, err := h.Service.GettingTasks(ctx, dto)
	if err.Code != "" {
		WriteErrorJSON(w, err, request)
		h.Logging(request)
		return
	}
	WriteSuccessJSON(w, models.GetQueryResponseDTO{Items: res[min((dto.Page-1)*dto.PageSize, len(res)):min((dto.Page)*(dto.PageSize), len(res))], Page: page, PageSize: pageSize, Total: len(res), TotalPages: int(math.Ceil(float64(len(res)) / float64(pageSize)))}, request)
	h.Logging(request)
}
func (h *Handler) HandlerDeleteTask(w http.ResponseWriter, r *http.Request) {
	var request *models.Request
	var id string
	ctx := r.Context()
	request = models.NewRequest(r)
	query := mux.Vars(r)
	id = query["id"]

	if id == "" {
		WriteErrorJSON(w, models.Error{Code: "bad_request", Message: "Неверные параметры запроса", Details: make([]models.ErrItem, 0)}, request)
		h.Logging(request)
		return
	}
	err := h.Service.DeletingTask(ctx, id)
	if err.Code != "" {
		WriteErrorJSON(w, err, request)
		h.Logging(request)
		return
	}
	WriteSuccessJSON(w, "", request)
	h.Logging(request)
	return

}
func (h *Handler) HandlerUpdateTask(w http.ResponseWriter, r *http.Request) {
	var request *models.Request
	var id string
	var dto models.CreatingTaskDTO
	ctx := r.Context()
	request = models.NewRequest(r)
	query := mux.Vars(r)
	id = query["id"]

	if id == "" {
		WriteErrorJSON(w, models.Error{Code: "bad_request", Message: "Неверные параметры запроса", Details: make([]models.ErrItem, 0)}, request)
		h.Logging(request)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		WriteErrorJSON(w, models.Error{Code: "invalid_json", Message: "Неверный формат JSON", Details: []models.ErrItem{}}, request)
		h.Logging(request)
		return
	}
	dto, err := h.Service.ValidateUpdatingTask(ctx, dto)
	if err.Code != "" {
		WriteErrorJSON(w, err, request)
		h.Logging(request)
		return
	}
	task := h.Service.SetUpdatedTask(ctx, dto, id)
	WriteSuccessJSON(w, task, request)
	h.Logging(request)
}

func (h *Handler) Logging(request *models.Request) {
	request.Mu.Lock()
	defer request.Mu.Unlock()
	request.Duration = time.Since(request.StartTime)
	h.Logger.Infof("[req-%s] %s %s - %s - %s", request.Id, request.Method, request.Path, strconv.Itoa(request.ResponseCode), request.Duration.String())

}
func WriteErrorJSON(w http.ResponseWriter, err models.Error, request *models.Request) {
	w.Header().Add("Content-Type", "application/json")
	request.Mu.Lock()
	defer request.Mu.Unlock()
	switch err.Code {
	case "invalid_json":
		w.WriteHeader(http.StatusBadRequest)
		request.ResponseCode = http.StatusBadRequest
	case "validation_error":
		w.WriteHeader(http.StatusUnprocessableEntity)
		request.ResponseCode = http.StatusUnprocessableEntity
	case "not_found":
		w.WriteHeader(http.StatusNotFound)
		request.ResponseCode = http.StatusNotFound
	case "bad_request":
		w.WriteHeader(http.StatusBadRequest)
		request.ResponseCode = http.StatusBadRequest
	default:
		w.WriteHeader(http.StatusInternalServerError)
		request.ResponseCode = http.StatusInternalServerError
	}
	errResp := models.ErrorResponse{Error: err, RequestId: request.Id}

	resp, errMarsh := json.Marshal(errResp)
	if errMarsh != nil {
		_, _ = w.Write([]byte("Error while marshalling response"))
	}
	if _, errWr := w.Write(resp); errWr != nil {
		_, _ = w.Write([]byte("Internal Server Error"))
	}
}
func WriteSuccessJSON(w http.ResponseWriter, resp any, request *models.Request) {
	w.Header().Add("Content-Type", "application/json")
	request.Mu.Lock()
	defer request.Mu.Unlock()
	switch request.Method {
	case "POST":
		w.WriteHeader(http.StatusCreated)
		request.ResponseCode = http.StatusCreated
	case "DELETE":
		w.WriteHeader(http.StatusNoContent)
		request.ResponseCode = http.StatusNoContent
	default:
		w.WriteHeader(http.StatusOK)
		request.ResponseCode = http.StatusOK
	}

	response, errMarsh := json.Marshal(resp)
	if errMarsh != nil {
		_, _ = w.Write([]byte("Error while marshalling response"))
	}
	if _, errWr := w.Write(response); errWr != nil {
		_, _ = w.Write([]byte("Internal Server Error"))
	}

}
