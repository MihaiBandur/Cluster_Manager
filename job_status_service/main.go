package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"

	"job-status-service/api"
	"job-status-service/internal/auth"
	"job-status-service/internal/config"
	"job-status-service/internal/httpx"
	"job-status-service/internal/jobstatus"
	"job-status-service/internal/repository/mongodb"
)

func main() {
	_ = godotenv.Load("../.env")
	cfg := config.Load()
	if cfg.LogFile != "" {
		if err := httpx.LogToFile(cfg.LogFile); err != nil {
			log.Fatal(err)
		}
	}

	validator, err := auth.NewGRPCValidator(cfg.AuthGRPCAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer validator.Close()

	db, err := mongodb.Connect(context.Background(), cfg.Mongo)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Client().Disconnect(context.Background())
	log.Printf("Stocare: MongoDB, baza %s de la %s", db.Name(), cfg.Mongo.Addr)

	openAPI, err := api.JSON()
	if err != nil {
		log.Fatal(err)
	}

	service := jobstatus.New(jobstatus.Dependencies{
		Validator:      validator,
		AllowedOrigins: cfg.AllowedOrigins,
		Tasks:          mongodb.NewTaskRepository(db),
		Users:          mongodb.NewUserRepository(db),
		OpenAPI:        openAPI,
	})
	go service.Poll(context.Background())

	log.Printf("Job Status Service asculta pe portul %s (HTTPS: %t)", cfg.Port, cfg.TLS.CertFile != "")
	if err := httpx.Serve(service.Router, cfg.Port, cfg.TLS.CertFile, cfg.TLS.KeyFile); err != nil {
		log.Fatal(err)
	}
}
