package main

import (
	"context"
	"job-management-service/internal/auth"
	"job-management-service/internal/config"
	"job-management-service/internal/httpx"
	"job-management-service/internal/jobstatus"
	"job-management-service/internal/repository/mongodb"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("../.env")
	cfg := config.LoadJobStatus()

	validator, err := auth.NewGRPCValidator(cfg.AuthGRPCAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer validator.Close()

	db, err := mongodb.Connect(context.Background(), cfg.MongoConf)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Client().Disconnect(context.Background())
	log.Printf("Stocare: MongoDB, baza %s de la %s", db.Name(), cfg.MongoConf.Addr)

	service := jobstatus.New(jobstatus.Dependencies{
		Validator:      validator,
		AllowedOrigins: cfg.AllowedOrigins,
		Tasks:          mongodb.NewTaskRepository(db),
		Users:          mongodb.NewUserRepository(db),
	})
	go service.Poll(context.Background())

	log.Printf("Job Status Service asculta pe portul %s (HTTPS: %t)", cfg.Port, cfg.TLS.CertFile != "")
	if err := httpx.Serve(service.Router, cfg.Port, cfg.TLS.CertFile, cfg.TLS.KeyFile); err != nil {
		log.Fatal(err)
	}
}
