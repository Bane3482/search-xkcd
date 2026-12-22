package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"

	"yadro.com/course/api/adapters/aaa"
	"yadro.com/course/api/adapters/rest"
	"yadro.com/course/api/adapters/rest/middleware"
	"yadro.com/course/api/adapters/search"
	"yadro.com/course/api/adapters/update"
	"yadro.com/course/api/adapters/words"
	"yadro.com/course/api/config"
	"yadro.com/course/api/core"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "", "server configuration file")
	flag.Parse()
	if err := run(configPath); err != nil {
		log.Fatal(err)
	}
}

func run(configPath string) error {

	cfg := config.MustLoad(configPath)

	log := mustMakeLogger(cfg.LogLevel)

	log.Info("starting server")
	log.Debug("debug messages are enabled")

	mux, err := newHandler(cfg, log)
	if err != nil {
		return fmt.Errorf("initialize gateway: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	server := http.Server{
		Addr:        cfg.HTTPConfig.Address,
		ReadTimeout: cfg.HTTPConfig.Timeout,
		Handler:     mux,
		BaseContext: func(_ net.Listener) context.Context { return ctx },
	}

	go func() {
		<-ctx.Done()
		log.Debug("shutting down server")
		if err := server.Shutdown(context.Background()); err != nil {
			log.Error("erroneous shutdown", "error", err)
		}
	}()

	log.Info("Running HTTP server", "address", cfg.HTTPConfig.Address)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func newHandler(cfg config.Config, log *slog.Logger) (http.Handler, error) {
	wordsClient, err := words.NewClient(cfg.WordsAddress, log)
	if err != nil {
		return nil, err
	}

	updateClient, err := update.NewClient(cfg.UpdateAddress, log)
	if err != nil {
		return nil, err
	}

	searchClient, err := search.NewClient(cfg.SearchAddress, log)
	if err != nil {
		return nil, err
	}

	auth, err := aaa.New(cfg.TokenTTL, log)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()

	mux.Handle("GET /metrics", rest.NewMetricsHandler())
	mux.Handle("GET /api/ping", middleware.WithMetrics(rest.NewPingHandler(log, map[string]core.Pinger{"words": wordsClient, "update": updateClient, "search": searchClient})))
	mux.Handle("POST /api/login", middleware.WithMetrics(rest.NewLoginHandler(log, auth)))
	mux.Handle("POST /api/db/update", middleware.WithMetrics(middleware.Auth(rest.NewUpdateHandler(log, updateClient), auth)))
	mux.Handle("GET /api/db/stats", middleware.WithMetrics(rest.NewUpdateStatsHandler(log, updateClient)))
	mux.Handle("GET /api/db/status", middleware.WithMetrics(rest.NewUpdateStatusHandler(log, updateClient)))
	mux.Handle("DELETE /api/db", middleware.WithMetrics(middleware.Auth(rest.NewDropHandler(log, updateClient), auth)))
	mux.Handle("GET /api/search", middleware.WithMetrics(middleware.Concurrency(rest.NewSearchHandler(log, searchClient), cfg.SearchConcurrency)))
	mux.Handle("GET /api/isearch", middleware.WithMetrics(middleware.Rate(rest.NewSearchIndexHandler(log, searchClient), cfg.SearchRate)))

	return mux, nil
}

func mustMakeLogger(logLevel string) *slog.Logger {
	var level slog.Level
	switch logLevel {
	case "DEBUG":
		level = slog.LevelDebug
	case "INFO":
		level = slog.LevelInfo
	case "ERROR":
		level = slog.LevelError
	default:
		panic("unknown log level: " + logLevel)
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level, AddSource: true})
	return slog.New(handler)
}
