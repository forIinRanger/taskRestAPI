package main

import (
	"context"
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
	"os/signal"
	"syscall"
	"taskworker/internal/handler"
	"time"
)

func main() {
	r := mux.NewRouter()
	handler := handlers.NewHandler()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	r.HandleFunc("/tasks", handler.HandlerCreateTask).Methods("POST")
	r.HandleFunc("/tasks/{id}", handler.HandlerGetTaskByID).Methods("GET")
	r.HandleFunc("/tasks", handler.HandlerGettingTaskByQuery).Methods("GET")
	r.HandleFunc("/tasks/{id}", handler.HandlerDeleteTask).Methods("DELETE")
	r.HandleFunc("/tasks/{id}", handler.HandlerUpdateTask).Methods("PATCH")

	server := &http.Server{Addr: ":3000", Handler: r}
	go func() {
		if err := server.ListenAndServe(); err != nil {
			fmt.Println(err.Error())
		}
	}()

	<-ctx.Done()

	ctxShutDown, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	err := server.Shutdown(ctxShutDown)
	if err != nil {
		return
	}
}
