package main

import (
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"log/slog"
	"net/http"

	"github.com/AzizovHikmatullo/observability/internal/app"
	"github.com/AzizovHikmatullo/observability/internal/config"
	"github.com/AzizovHikmatullo/observability/internal/middleware"
	"github.com/AzizovHikmatullo/observability/internal/observability/logger"
	"github.com/AzizovHikmatullo/observability/internal/observability/metrics"
)

func main() {
	cfg := config.Load()

	log := logger.NewLogger()
	metrics.Init()

	log.Info("application starting")

	mux := http.NewServeMux()

	mux.Handle("/", middleware.Metrics(
		middleware.Logging(log)(
			app.Handler(),
		),
	))

	mux.Handle("/metrics", promhttp.Handler())

	addr := ":" + cfg.Port
	log.Info("server listening", slog.String("address", addr))

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Error("failed to start server", slog.Any("error", err))
	}
}
