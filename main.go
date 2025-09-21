package main

import (
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
	"taskworker/internal/handler"
)

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/tasks", handlers.HandlerCreateTask).Methods("POST")

	if err := http.ListenAndServe(":3000", r); err != nil {
		fmt.Println(err.Error())
	}
}
