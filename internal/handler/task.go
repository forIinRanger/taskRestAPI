package handlers

import (
	"go.uber.org/zap"
	"net/http"
	"strconv"
	"taskworker/internal/model"
	"taskworker/internal/service"
	"taskworker/internal/store"
	"time"
)

type Handler struct {
	Db     store.MyDatabase
	Logger zap.SugaredLogger
}

func NewHandler() *Handler {
	logger, _ := zap.NewDevelopment()
	sugar := logger.Sugar()
	return &Handler{Db: store.MyDatabase{}, Logger: *sugar}
}

func (h *Handler) HandlerCreateTask(w http.ResponseWriter, r *http.Request) {
	request, errReq := models.NewRequest(r) // creating request from user's sent data
	if errReq.RequestId != "" {
		service.WriteErrorJSON(w, errReq, request)
		h.Logging(r, request)
		return
	}
	task, errVal := service.ValidateCreatingTask(request) //validating request
	if errVal.RequestId != "" {
		service.WriteErrorJSON(w, errVal, request)
		h.Logging(r, request)
		return
	}
	h.Db.Put(task)
	service.WriteSucceedOperationJSON(w, task, request)

	h.Logging(r, request)

}

func (h *Handler) HandlerGettingTaskByID(w http.ResponseWriter, r *http.Request) {
	request, errReq := models.NewRequest(r) // creating request from user's sent data
	if errReq.RequestId != "" {
		service.WriteErrorJSON(w, errReq, request)
		h.Logging(r, request)
		return
	}
	res := h.Db.Get(nil, request.TaskId)
	if len(res) == 0 {
		errorInternal := models.Error{
			Code:    "not_found",
			Message: "Ресурс не найден",
			Details: []models.ErrItem{},
		}
		service.WriteErrorJSON(w, models.ErrorResponse{Error: errorInternal, RequestId: request.Id}, request)
		h.Logging(r, request)
		return
	}
	service.WriteSucceedOperationJSON(w, res[0], request)
	h.Logging(r, request)

}

func (h *Handler) HandlerGettingTaskByQuery(w http.ResponseWriter, r *http.Request) {
	request, errReq := models.NewRequest(r) // creating request from user's sent data
	if errReq.RequestId != "" {
		service.WriteErrorJSON(w, errReq, request)
		h.Logging(r, request)
		return
	}
	res := h.Db.Get(request.Filters, "")
	if len(res) == 0 {
		// TODO: разобраться, что здесь происходит, выводит пустой список задач
		errorInternal := models.Error{
			Code:    "not_found",
			Message: "Ресурс не найден",
			Details: []models.ErrItem{},
		}
		service.WriteErrorJSON(w, models.ErrorResponse{Error: errorInternal, RequestId: request.Id}, request)
		h.Logging(r, request)
		return
	}
	service.WriteFilteredTasksJSON(w, models.GetByQueryResponse{Items: res}, request)
	h.Logging(r, request)
}
func (h *Handler) Logging(r *http.Request, myReq *models.Request) {
	myReq.Mu.Lock()
	defer myReq.Mu.Unlock()
	myReq.Duration = time.Since(myReq.Start)
	h.Logger.Infof("[req-%s] %s %s - %s - %s", myReq.Id, r.Method, r.URL, strconv.Itoa(myReq.Response), myReq.Duration.String())

}
