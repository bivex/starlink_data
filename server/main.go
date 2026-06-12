package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"starlink/server/application/commands"
	"starlink/server/application/queries"
	"starlink/server/domain/events"
	"starlink/server/infrastructure/compression"
	"starlink/server/infrastructure/storage"
	infrahttp "starlink/server/presentation/http"
	"starlink/server/infrastructure/transport"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	addr := envOr("LISTEN_ADDR", ":8080")

	// --- infrastructure wiring (adapters implement domain ports) ---
	repo     := storage.NewInMemoryTransferRepository()
	lz4c     := compression.NewLZ4Compressor()
	comp     := compression.NewAdaptiveCompressor(lz4c, lz4c) // fallback=same for now
	imgOpt   := storage.NewProgressiveJPEGOptimizer()
	advisor  := compression.NewQualityAdvisor()
	metrics  := transport.NewSlogMetricsRecorder(log)

	publisher := func(e events.DomainEvent) {
		log.Info("domain.event",
			slog.String("event", e.EventName()),
			slog.Time("occurred_at", e.OccurredAt()),
		)
	}

	// --- application layer ---
	sendHandler    := commands.NewSendTransferHandler(repo, comp, imgOpt, advisor, metrics, publisher)
	fetchHandler   := queries.NewFetchTransferHandler(repo)
	pendingHandler := queries.NewFetchPendingHandler(repo)

	// --- presentation layer ---
	router := infrahttp.NewRouter(sendHandler, fetchHandler, pendingHandler, log)
	mux    := http.NewServeMux()
	router.Register(mux)

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("server.starting", slog.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server.error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	<-stop
	log.Info("server.shutting_down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server.shutdown_error", slog.String("error", err.Error()))
	}
	log.Info("server.stopped")
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
