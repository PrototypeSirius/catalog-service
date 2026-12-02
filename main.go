package main

import (
	"log"

	"github.com/PrototypeSirius/catalog-service/internal/app/config"
	rhealth "github.com/PrototypeSirius/catalog-service/internal/app/handler/http/health"
	rprocessor "github.com/PrototypeSirius/catalog-service/internal/app/processor/http"
)

func main() {
	config.Load()
	cfg := config.Root
	hHealth := rhealth.NewHandler()

	httpServer := rprocessor.NewHTTP(hHealth, cfg.Processor.WebServer)
	if err := httpServer.ServerRun(); err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}
}
