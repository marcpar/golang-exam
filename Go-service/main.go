package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/school-mgmt/go-service/internal/handler"
)

func main() {
	nodeBaseURL := os.Getenv("NODE_API_URL")
	if nodeBaseURL == "" {
		nodeBaseURL = "http://localhost:5007"
	}

	adminEmail := os.Getenv("ADMIN_EMAIL")
	if adminEmail == "" {
		adminEmail = "admin@school-admin.com"
	}

	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		adminPassword = "3OU4zn3q6Zh9"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	client := handler.NewNodeClient(nodeBaseURL, adminEmail, adminPassword)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/api/v1/students/{id}/report", client.HandleStudentReport)

	log.Printf("Go service listening on :%s", port)
	log.Printf("Proxying to Node.js API at %s", nodeBaseURL)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
