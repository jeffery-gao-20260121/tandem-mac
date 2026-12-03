package services

import (
	"context"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (s *Services) Health(ctx context.Context) models.Health {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	report := models.Health{Status: "ok", Database: "ok", Langfuse: "ok", Version: s.version}
	if err := s.store.Ping(ctx); err != nil {
		report.Database, report.Status = "error", "degraded"
	}
	if err := s.archive.Health(ctx); err != nil {
		report.Langfuse, report.Status = "error", "degraded"
	}
	return report
}
