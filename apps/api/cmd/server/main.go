package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/date-planner/api/internal/bedrock"
	"github.com/date-planner/api/internal/config"
	"github.com/date-planner/api/internal/handler"
	"github.com/date-planner/api/internal/service"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	var gen service.Generator
	bedrockGen, err := bedrock.New(ctx, bedrock.Config{Region: cfg.AWSRegion, ModelID: cfg.BedrockModel})
	if err != nil {
		log.Printf("bedrock unavailable (%v) — using mock generator", err)
		gen = service.NewMockGenerator(cfg.NewsAPIToken)
	} else {
		log.Printf("using bedrock generator (model: %s)", cfg.BedrockModel)
		gen = bedrockGen
	}

	itinerary := handler.NewItineraryHandler(gen)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.Health)
	mux.HandleFunc("GET /api/itinerary/stream", itinerary.Stream)

	srv := &http.Server{
		Addr:        ":" + cfg.Port,
		Handler:     handler.CORS(cfg.AllowedOrigin, mux),
		ReadTimeout: 10 * time.Second,
		IdleTimeout: 120 * time.Second,
	}

	go func() {
		log.Printf("api listening on :%s (origin %s)", cfg.Port, cfg.AllowedOrigin)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("api stopped")
}
