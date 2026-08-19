package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"calibration-hub/internal/api"
	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/observation"
	"calibration-hub/internal/report"
	"calibration-hub/internal/review"
	"calibration-hub/internal/store"
)

func main() {
	address := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()
	devices := calibration.DefaultDevices()
	repository := store.NewMemoryRepository(devices)
	if err := calibration.SeedSamplingPlan(repository); err != nil {
		log.Fatalf("seed sample plan: %v", err)
	}
	identifiers := domain.NewIDGenerator()
	plans := calibration.NewService(repository, identifiers)
	observations := observation.NewService(repository, plans, identifiers)
	reviews := review.NewService(repository, plans, identifiers)
	reports := report.NewService(repository)
	server := &http.Server{Addr: *address, Handler: api.NewServer(repository, plans, observations, reviews, reports).Handler(), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("calibration hub listening on %s", *address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped: %v", err)
	}
}
