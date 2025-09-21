package models

import (
	"encoding/json"
	"net/http"
	"time"
)

type ErrItem struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

type Error struct {
	Code    string    `json:"code"`
	Message string    `json:"message"`
	Details []ErrItem `json:"details"`
}
type ErrorResponse struct {
	Error     Error  `json:"error"`
	RequestId string `json:"requestId"`
}

func WriteErrorJSON(w http.ResponseWriter, errResp ErrorResponse, request *RequestInfo) {
	request.Duration = time.Since(request.Start)
	w.Header().Add("Content-Type", "application/json")
	switch errResp.Error.Code {
	case "invalid_json":
		w.WriteHeader(http.StatusBadRequest)
	case "validation_error":
		w.WriteHeader(http.StatusUnprocessableEntity)
	case "not_found":
		w.WriteHeader(http.StatusNotFound)
	case "bad_request":
		w.WriteHeader(http.StatusBadRequest)
	default:
		w.WriteHeader(http.StatusInternalServerError)
	}
	resp, err := json.Marshal(errResp)
	if err != nil {
		w.Write([]byte("Error while marshalling response"))
	}
	if _, err = w.Write(resp); err != nil {
		w.Write([]byte("Internal Server Error"))
	}
	//TODO: logging
}
