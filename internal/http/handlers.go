package http

import (
	"encoding/json"
	"errors"
	"github.com/gorilla/mux"
	"net/http"
	"taskworker/internal/http/response"
	"taskworker/internal/http/transform"
	"taskworker/internal/service"
	"taskworker/internal/store"
)

type Server struct {
	Service *service.Service
}

func NewServer() *Server {
	serv := service.Service{Db: store.MyDatabase{}}
	return &Server{Service: &serv}
}

func (s *Server) HandlerCreateTask(w http.ResponseWriter, r *http.Request) {
	var dto transform.CreatingTaskDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		s.writeErrorJSON(w, r, response.BadRequest(err, []response.ErrItem{}))
		return
	}
	task, err := s.Service.CreateTask(r.Context(), dto)
	if err != nil {
		s.writeErrorJSON(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	s.writeSuccessJSON(w, task)

}
func (s *Server) HandlerGetTaskByID(w http.ResponseWriter, r *http.Request) {
	var dto transform.QueryForDatabaseDTO

	query := mux.Vars(r)
	dto.Id = query["id"]

	if dto.Id == "" {
		s.writeErrorJSON(w, r, response.BadRequest(nil, []response.ErrItem{}))
		return
	}
	res, err := s.Service.GettingTasks(r.Context(), dto)
	if err != nil {
		s.writeErrorJSON(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	s.writeSuccessJSON(w, res[0])

}
func (s *Server) HandlerGettingTaskByQuery(w http.ResponseWriter, r *http.Request) {
	dto := transform.MakeDTOforDB(r.URL.Query())
	res, err := s.Service.GettingTasks(r.Context(), dto)
	if err != nil {
		s.writeErrorJSON(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	s.writeSuccessJSON(w, transform.MakeDTOGetResponse(res, dto.Page, dto.PageSize))
}
func (s *Server) HandlerDeleteTask(w http.ResponseWriter, r *http.Request) {
	var id string
	query := mux.Vars(r)
	id = query["id"]

	if id == "" {
		s.writeErrorJSON(w, r, response.BadRequest(nil, []response.ErrItem{}))
		return
	}
	err := s.Service.DeleteTask(r.Context(), id)
	if err != nil {
		s.writeErrorJSON(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
	s.writeSuccessJSON(w, "")

}
func (s *Server) HandlerUpdateTask(w http.ResponseWriter, r *http.Request) {
	var id string
	var dto transform.CreatingTaskDTO
	query := mux.Vars(r)
	id = query["id"]

	if id == "" {
		s.writeErrorJSON(w, r, response.BadRequest(nil, []response.ErrItem{}))
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		s.writeErrorJSON(w, r, response.BadRequest(err, []response.ErrItem{}))
		return
	}
	task, err := s.Service.UpdateTask(r.Context(), dto, id)
	if err != nil {
		s.writeErrorJSON(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	s.writeSuccessJSON(w, task)

}

func (s *Server) writeErrorJSON(w http.ResponseWriter, r *http.Request, err error) {
	var myErr *response.AppError
	if !errors.As(err, &myErr) {
		myErr = response.InternalError(err, []response.ErrItem{})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(myErr.Code)

	errResp := response.ErrorResponse{Error: response.Error{Code: myErr.Status, Message: myErr.Message, Details: myErr.Details}} //TODO: переписать ошибки из коммента GitHub
	errResp.RequestId = r.Context().Value("reqId").(string)

	resp, errMarsh := json.Marshal(errResp)

	if errMarsh != nil {
		w.Write([]byte("Error while marshalling response")) //nolint
	}
	if _, errWr := w.Write(resp); errWr != nil {
		w.Write([]byte("Internal Server Error")) //nolint
	}
}
func (s *Server) writeSuccessJSON(w http.ResponseWriter, resp any) {
	response, errMarsh := json.Marshal(resp)
	if errMarsh != nil {
		w.Write([]byte("Error while marshalling response")) //nolint
	}
	if _, errWr := w.Write(response); errWr != nil {
		w.Write([]byte("Internal Server Error")) //nolint
	}

}
