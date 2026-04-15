package main

import (
	"github.com/gorilla/mux"
	"github.com/spf13/viper"
	"log"
	"net/http"
	"progress-tracker/internal/config"
	"progress-tracker/internal/handlers"
	"progress-tracker/internal/middlewares"

	gohandlers "github.com/gorilla/handlers"
	"progress-tracker/internal/services"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	config.Configurate()

	dbURL := viper.GetString("database.url")

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {

		log.Fatal(err)
	}

	jobService := services.NewJobService(db)
	progressService := services.NewProgressService()
	progressService.StartQueueWorker()

	jobHandler := handlers.NewJobHandler(*jobService, *progressService)

	r := mux.NewRouter()

	r.HandleFunc("/jobs/create", jobHandler.CreateJob).Methods("POST")
	r.HandleFunc("/jobs/start", jobHandler.StartJob).Methods("POST")
	r.HandleFunc("/jobs/{id}/mark-irrelevant", jobHandler.MarkJobIrrelevant).Methods("POST")
	r.HandleFunc("/jobs/{id}", jobHandler.GetJobByID).Methods("GET")
	r.HandleFunc("/jobs", jobHandler.GetAllJob).Methods("GET")
	r.HandleFunc("/actual", jobHandler.GetActualJobs).Methods("GET")

	r.HandleFunc("/progress/{job_id}", jobHandler.GetProgress).Methods("GET")
	r.HandleFunc("/progress", jobHandler.SetJobProgress).Methods("POST")

	corsOrigins := viper.GetStringSlice("CORS")
	log.Printf("CORS origins configured: %v", corsOrigins)

	handler := gohandlers.CORS(
		gohandlers.AllowedOrigins(corsOrigins),
		gohandlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		gohandlers.AllowedHeaders([]string{"Content-Type", "Authorization", "X-Requested-With", "Cache-Control", "Accept", "Origin", "X-Requested-With"}),
		gohandlers.AllowCredentials(),
	)(r)

	r.Use(middlewares.LoggingMiddleware)
	r.Use(middlewares.AuthMiddleware)

	// Запускаем сервер
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
