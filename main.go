package main

import (
	"fmt"
	"net/http"
	"taskworker/internal/handler"
)

func main() {
	http.HandleFunc("/tasks", handlers.HandlerCreateTask)
	if err := http.ListenAndServe(":3000", nil); err != nil {
		fmt.Println(err.Error())
	}
}
