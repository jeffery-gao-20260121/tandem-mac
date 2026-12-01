package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mspbots/tandem/apps/api/internal/audit"
	"github.com/mspbots/tandem/apps/api/internal/auth"
	"github.com/mspbots/tandem/apps/api/internal/config"
	"github.com/mspbots/tandem/apps/api/internal/conversations"
	"github.com/mspbots/tandem/apps/api/internal/database"
	"github.com/mspbots/tandem/apps/api/internal/gateway"
	"github.com/mspbots/tandem/apps/api/internal/health"
	"github.com/mspbots/tandem/apps/api/internal/langfuse"
	"github.com/mspbots/tandem/apps/api/internal/namespaces"
	"github.com/mspbots/tandem/apps/api/internal/policies"
	"github.com/mspbots/tandem/apps/api/internal/server"
	"github.com/mspbots/tandem/apps/api/internal/tokens"
)

var version = "dev"

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := database.Migrate(ctx, settings.Database); err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, settings.Database)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	client, err := langfuse.New(settings.Langfuse.URL, settings.Langfuse.Public, settings.Langfuse.Secret, &http.Client{Timeout: time.Minute})
	if err != nil {
		return err
	}

	people := namespaces.New(pool)
	if settings.Admin != "" {
		if err := people.Bootstrap(ctx, settings.Admin); err != nil {
			return err
		}
	}
	login, err := auth.New(ctx, settings.Entra, settings.Origin, settings.Secret, people)
	if err != nil {
		return err
	}
	forward := gateway.New(client.Base(), client.Authorization(), settings.Langfuse.Public, tokens.New(pool, log), policies.New(pool), log)
	talks := conversations.New(client, people, audit.New(pool), log)
	site := http.NewCrossOriginProtection()

	routes := http.NewServeMux()
	routes.HandleFunc("/", server.Missing)
	routes.Handle("GET /healthz", health.Handler(pool, client, version))
	routes.Handle(gateway.Prefix+"/", forward)
	routes.HandleFunc("GET /api/auth/login", login.Login)
	routes.HandleFunc("GET /api/auth/callback", login.Callback)
	routes.Handle("POST /api/auth/logout", site.Handler(http.HandlerFunc(login.Logout)))
	routes.Handle("GET /api/admin/conversations", login.Require(http.HandlerFunc(talks.List)))
	routes.Handle("GET /api/admin/conversations/{session}", login.Require(http.HandlerFunc(talks.Show)))
	routes.Handle("GET /api/admin/conversations/{session}/turns/{turn}/thinking", login.Require(http.HandlerFunc(talks.Thinking)))

	service := &http.Server{
		Addr:              ":3000",
		Handler:           server.Wrap(routes, log),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() {
		log.Info("api listening", "address", service.Addr, "version", version)
		if err := service.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
		close(failed)
	}()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return service.Shutdown(shutdown)
}
