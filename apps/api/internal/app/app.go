package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mspbots/tandem/apps/api/internal/api"
	"github.com/mspbots/tandem/apps/api/internal/clients"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/services"
)

const address = ":3000"

type App struct {
	server  *http.Server
	pool    *pgxpool.Pool
	version string
	log     *slog.Logger
}

func Open(ctx context.Context, c Config, version string, log *slog.Logger) (*App, error) {
	langfuse, err := clients.NewLangfuse(c.Langfuse.URL, c.Langfuse.Public, c.Langfuse.Secret, &http.Client{Timeout: time.Minute})
	if err != nil {
		return nil, err
	}
	callback, _ := url.JoinPath(c.Origin, "/api/auth/callback")
	entra, err := clients.NewEntra(ctx, clients.Identity(c.Entra), callback)
	if err != nil {
		return nil, err
	}
	pool, err := repositories.Connect(ctx, c.Database)
	if err != nil {
		return nil, err
	}
	s := services.New(services.Options{Store: repositories.New(pool), Source: langfuse, Provider: entra, Ping: pool.Ping, Version: version, Log: log})
	if c.Admin != "" {
		if err := s.Bootstrap(ctx, c.Admin); err != nil {
			pool.Close()
			return nil, err
		}
	}
	server := api.New(api.Options{
		Services: s,
		Secret:   c.Secret,
		Upstream: api.Upstream{URL: langfuse.Base(), Authorization: langfuse.Authorization(), Public: c.Langfuse.Public},
		Log:      log,
	})
	return &App{
		server:  &http.Server{Addr: address, Handler: server.Handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute},
		pool:    pool,
		version: version,
		log:     log,
	}, nil
}

func (a *App) Serve(ctx context.Context) error {
	failed := make(chan error, 1)
	go func() {
		a.log.Info("api started", "address", a.server.Addr, "version", a.version)
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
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
	return a.server.Shutdown(shutdown)
}

func (a *App) Close() {
	a.pool.Close()
}

func Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1"+address+"/healthz", nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned %d", response.StatusCode)
	}
	return nil
}

func Contract() ([]byte, error) {
	return json.MarshalIndent(api.New(api.Options{}).API.OpenAPI(), "", "  ")
}
