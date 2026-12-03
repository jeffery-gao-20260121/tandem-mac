package api

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

var index = regexp.MustCompile(`\[\d+\]|\.\d+\b`)

func (h *handlers) SendEvents(ctx context.Context, in *models.BatchRequest) (*models.Output[models.Receipt], error) {
	strict := json.NewDecoder(bytes.NewReader(in.RawBody))
	strict.DisallowUnknownFields()
	switch {
	case strict.Decode(&models.Batch{}) != nil:
		return nil, problem(http.StatusBadRequest, "invalid_request", "The batch holds only the events array")
	case in.Body.Events == nil:
		return nil, problem(http.StatusBadRequest, "invalid_request", "The events array is required")
	case len(in.Body.Events) > domain.BatchLimit:
		return nil, problem(http.StatusRequestEntityTooLarge, "payload_too_large", fmt.Sprintf("A batch holds at most %d events", domain.BatchLimit))
	}
	events, rejected := h.triage(in.Body.Events)
	receipt, err := h.services.Ingest(ctx, holder(ctx), events)
	if err != nil {
		return nil, err
	}
	receipt.Rejected = append(rejected, receipt.Rejected...)
	tag(ctx, "accepted", receipt.Accepted, "duplicates", receipt.Duplicates, "rejected", len(receipt.Rejected))
	return &models.Output[models.Receipt]{Body: receipt}, nil
}

func (h *handlers) triage(raw []models.Event) (models.Events, []models.Rejection) {
	var events models.Events
	rejected := []models.Rejection{}
	for _, event := range raw {
		var value any
		_ = json.Unmarshal(event.RawMessage, &value)
		fields, _ := value.(map[string]any)
		id, _ := fields["event_id"].(string)
		kind, _ := fields["type"].(string)
		if field := h.check(kind, value); field != "" {
			rejected = append(rejected, models.Reject(id, field))
			continue
		}
		var err error
		switch kind {
		case "turn":
			var turn models.TurnEvent
			if err = json.Unmarshal(event.RawMessage, &turn); err == nil {
				events.Turns = append(events.Turns, turn)
			}
		case "session":
			var session models.SessionEvent
			if err = json.Unmarshal(event.RawMessage, &session); err == nil {
				events.Sessions = append(events.Sessions, session)
			}
		}
		var mismatch *json.UnmarshalTypeError
		switch {
		case errors.As(err, &mismatch):
			rejected = append(rejected, models.Reject(id, cmp.Or(index.ReplaceAllString(mismatch.Field, ""), "type")))
		case err != nil:
			rejected = append(rejected, models.Reject(id, "type"))
		}
	}
	return events, rejected
}

func (h *handlers) check(kind string, value any) string {
	schema, found := h.events[kind]
	if !found {
		return "type"
	}
	result := &huma.ValidateResult{}
	huma.Validate(h.registry, schema, huma.NewPathBuffer([]byte{}, 0), huma.ModeWriteToServer, value, result)
	var fields []string
	for _, failure := range result.Errors {
		var detail *huma.ErrorDetail
		if !errors.As(failure, &detail) {
			continue
		}
		field := detail.Location
		var missing string
		if _, err := fmt.Sscanf(detail.Message, validation.MsgExpectedRequiredProperty, &missing); err == nil {
			field = strings.TrimPrefix(field+"."+missing, ".")
		}
		fields = append(fields, index.ReplaceAllString(field, ""))
	}
	if len(fields) == 0 {
		return ""
	}
	slices.Sort(fields)
	return fields[0]
}
