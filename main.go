package main

import (
	"log"
	"os"

	"go_flight/models"
	"go_flight/routers"
)

func main() {
	if err := models.InitDB(); err != nil {
		log.Fatalf("failed to init db: %v", err)
	}

	r := routers.SetupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
