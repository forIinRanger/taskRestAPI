package handlers

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"taskworker/internal/model"
	"taskworker/internal/service"
	"time"
)

func HandlerCreateTask(w http.ResponseWriter, r *http.Request) {
	var taskReq models.TaskRequest
	var reqInfo models.RequestInfo
	reqInfo.Id = strconv.Itoa(rand.Int() % 10000) // TODO: сделать инкрементальный счетчик в store.go
	reqInfo.Start = time.Now()
	if err := json.NewDecoder(r.Body).Decode(&taskReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ok, errResp, task := service.ValidateCreatingTask(&taskReq)
	if !ok {
		models.WriteErrorJSON(w, models.ErrorResponse{Error: *errResp, RequestId: reqInfo.Id}, &reqInfo)
		return
	} else {
		resp, err := json.Marshal(task)
		if err != nil {
			errorInternal := models.Error{
				Code:    "internal",
				Message: "Внутренняя ошибка сервера",
			}
			models.WriteErrorJSON(w, models.ErrorResponse{Error: errorInternal, RequestId: reqInfo.Id}, &reqInfo)
			return
		}
		w.Header().Add("Content-Type", "application/json")
		w.Header().Add("Location", task.Id)
		w.WriteHeader(http.StatusOK)
		_, err = w.Write(resp)
		if err != nil {
			errorInternal := models.Error{
				Code:    "internal",
				Message: "Внутренняя ошибка сервера",
			}
			models.WriteErrorJSON(w, models.ErrorResponse{Error: errorInternal, RequestId: reqInfo.Id}, &reqInfo)
			return
		}
	}

}
