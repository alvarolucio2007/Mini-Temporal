package main

import (
	"log"
	"time"

	api "github.com/alvarolucio2007/mini-temporal/internal/jobs/adapters/inbound/http"
	"github.com/alvarolucio2007/mini-temporal/internal/jobs/adapters/outbound/postgres"
	"github.com/alvarolucio2007/mini-temporal/internal/jobs/service"
)

func main() {
	pgdb, err := postgres.NewConn("postgresql://admin:root@localhost:5432/minitemporal", 20, 10, time.Minute)
	if err != nil {
		log.Fatalf("error while connecting to PG DB: %v", err)
	}
	jobRepo := postgres.NewJobsRepo(pgdb)
	svc := service.NewJobService(jobRepo)
	handler := api.NewServerHandler(svc)
	if err := handler.Run(handler.Mount(), "localhost:8090"); err != nil {
		log.Fatalf("main: error while booting HTTP server %v", err)
	}

}
