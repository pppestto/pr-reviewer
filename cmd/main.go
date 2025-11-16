package main

import (
	"log"
	"os"

	"github.com/review_service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Printf("Application exited with error: %v", err)
		os.Exit(1)
	}
}
