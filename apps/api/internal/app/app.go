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
	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/services"
	"github.com/mspbots/tandem/apps/api/internal/tasks"
)

const (
	address = ":39300"
	web     = "/web"
)

type App struct {
	services *services.Services
	langfuse *clients.Langfuse
	server   *http.Server
	pool     *pgxpool.Pool
	version  string
	log      *slog.Logger
}

func Connect(ctx context.Context, c Config, version string, log *slog.Logger) (*App, error) {
	langfuse, err := clients.NewLangfuse(c.Langfuse.URL, c.Langfuse.Public, c.Langfuse.Secret, &http.Client{Timeout: time.Minute})
	if err != nil {
		return nil, err
	}
	var provider domain.Provider
	if c.OIDC != nil {
		callback, err := url.JoinPath(c.Origin, "/api/auth/callback")
		if err != nil {
			return nil, fmt.Errorf("build the callback URL: %w", err)
		}
		provider = clients.NewOIDC(c.OIDC.Issuer, c.OIDC.Client, c.OIDC.Secret, callback, &http.Client{Timeout: 30 * time.Second})
	}
	pool, err := repositories.Connect(ctx, c.Database)
	if err != nil {
		return nil, err
	}
	s := services.New(services.Options{
		Store:    repositories.New(pool),
		Archive:  langfuse,
		Provider: provider,
		Password: c.Password,
		Origin:   c.Origin,
		Version:  version,
		Log:      log,
	})
	return &App{services: s, langfuse: langfuse, pool: pool, version: version, log: log}, nil
}

func Open(ctx context.Context, c Config, version string, log *slog.Logger) (*App, error) {
	a, err := Connect(ctx, c, version, log)
	if err != nil {
		return nil, err
	}
	server := api.New(api.Options{
		Services: a.services,
		Secret:   c.Secret,
		Upstream: api.Upstream{URL: a.langfuse.Base(), Authorization: a.langfuse.Authorization(), Public: c.Langfuse.Public},
		Origin:   c.Origin,
		Web:      web,
		Log:      log,
	})
	a.server = &http.Server{Addr: address, Handler: server.Handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	return a, nil
}

func (a *App) Services() *services.Services {
	return a.services
}

func (a *App) Serve(ctx context.Context) error {
	scheduler, err := tasks.Start(ctx, a.services, a.log)
	if err != nil {
		return err
	}
	failed := make(chan error, 1)
	go func() {
		a.log.Info("api started", "address", a.server.Addr, "version", a.version)
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
		close(failed)
	}()
	select {
	case err = <-failed:
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	stopped := scheduler.Stop()
	if err == nil {
		err = a.server.Shutdown(shutdown)
	}
	select {
	case <-stopped.Done():
	case <-shutdown.Done():
	}
	return err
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
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusServiceUnavailable {
		return fmt.Errorf("health check returned %d", response.StatusCode)
	}
	return nil
}

func Contract() ([]byte, error) {
	return json.MarshalIndent(api.New(api.Options{}).API.OpenAPI(), "", "  ")
}
