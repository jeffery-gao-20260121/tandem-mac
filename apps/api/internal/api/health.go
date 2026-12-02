package api

import (
	"context"
	"net/http"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) Health(ctx context.Context, _ *struct{}) (*models.HealthOutput, error) {
	report := h.services.Health(ctx)
	status := http.StatusOK
	if report.Status != "ok" {
		status = http.StatusServiceUnavailable
	}
	return &models.HealthOutput{Status: status, Body: report}, nil
}
