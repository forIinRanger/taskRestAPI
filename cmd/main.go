package main

import (
	"fmt"
	"taskworker/internal/app"
)

func main() {
	if err := app.RunServer(); err != nil {
		fmt.Println(err)
	}
}
