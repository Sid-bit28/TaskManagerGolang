package main

import (
	"fmt"
	"go-test/internal/handler"
	"go-test/internal/router"
	"go-test/internal/store"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	taskStore := store.NewTaskStore()

	taskHandler := handler.NewTaskHandler(taskStore)

	mux := router.New(taskHandler)

	server := &http.Server {
		Addr: ":" + port,
		Handler: mux,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 10 * time.Second,
	}

	fmt.Printf("🚀 Task Manager API started on port %s\n", port)
	fmt.Println("📋 Available endpoints:")
	fmt.Println("   GET    /health")
	fmt.Println("   GET    /api/tasks")
	fmt.Println("   GET    /api/tasks?status=TODO")
	fmt.Println("   GET    /api/tasks/{id}")
	fmt.Println("   POST   /api/tasks")
	fmt.Println("   PUT    /api/tasks/{id}")
	fmt.Println("   DELETE /api/tasks/{id}")
	fmt.Println()

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("❌ Server failed to start: %v\n", err)
	}
}
