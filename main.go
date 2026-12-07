package main

import (
	"log"
	"os"

	"leave-management-api/routes"
	"leave-management-api/storage"
)

func main() {
	store := storage.NewLeaveStore()
	router := routes.SetupRouter(store)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting Employee Leave Request Management API on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
