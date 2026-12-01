package health

import (
	"context"
	"net/http"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/server"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type Checker interface {
	Health(ctx context.Context) (string, error)
}

func Handler(db Pinger, langfuse Checker, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		report := map[string]string{"status": "ok", "db": "ok", "langfuse": "ok", "version": version}
		status := http.StatusOK
		if err := db.Ping(ctx); err != nil {
			report["db"] = "error"
			report["status"] = "degraded"
			status = http.StatusServiceUnavailable
		}
		if _, err := langfuse.Health(ctx); err != nil {
			report["langfuse"] = "error"
			report["status"] = "degraded"
			status = http.StatusServiceUnavailable
		}
		server.JSON(w, status, report)
	}
}
