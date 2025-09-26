package app

import (
	"context"
	"net/http"
	"os/signal"
	"syscall"
	http2 "taskworker/internal/http"
	"taskworker/pkg/logger"
	"time"
)

func RunServer() error {
	log := logger.NewLogger()
	newServer := http2.NewServer()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /tasks", newServer.HandlerCreateTask)
	mux.HandleFunc("GET /tasks/{id}", newServer.HandlerGetTaskByID)
	mux.HandleFunc("GET /tasks", newServer.HandlerGettingTaskByQuery)
	mux.HandleFunc("DELETE /tasks/{id}", newServer.HandlerDeleteTask)
	mux.HandleFunc("PATCH /tasks/{id}", newServer.HandlerUpdateTask)

	server := &http.Server{Addr: ":3000", Handler: log.Logging(mux)}
	errChan := make(chan error)
	go func() {
		if err := server.ListenAndServe(); err != nil {
			errChan <- err
		}
	}()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
	}

	ctxShutDown, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	err := server.Shutdown(ctxShutDown)
	return err
}
