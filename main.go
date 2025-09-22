package main

import (
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
	"taskworker/internal/handler"
)

func main() {
	r := mux.NewRouter()
	handler := handlers.NewHandler()

	r.HandleFunc("/tasks", handler.HandlerCreateTask).Methods("POST")
	r.HandleFunc("/tasks/{id}", handler.HandlerGettingTaskByID).Methods("GET")
	r.HandleFunc("/tasks", handler.HandlerGettingTaskByQuery).Methods("GET")

	if err := http.ListenAndServe(":3000", r); err != nil {
		fmt.Println(err.Error())
	}
}
