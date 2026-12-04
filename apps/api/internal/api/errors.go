package api

import (
	"cmp"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

const unavailable = "A dependency is unavailable, try again later"

var codes = map[int]string{
	http.StatusBadRequest:            "invalid_request",
	http.StatusUnauthorized:          "unauthenticated",
	http.StatusForbidden:             "forbidden",
	http.StatusNotFound:              "not_found",
	http.StatusConflict:              "conflict",
	http.StatusRequestEntityTooLarge: "payload_too_large",
	http.StatusTooManyRequests:       "rate_limited",
	http.StatusServiceUnavailable:    "unavailable",
}

var kinds = []struct {
	kind    error
	status  int
	code    string
	message string
}{
	{domain.ErrCursor, http.StatusBadRequest, "invalid_cursor", "The cursor does not belong to these filters, sort and search"},
	{domain.ErrInvalid, http.StatusBadRequest, "", "Invalid request"},
	{domain.ErrMissing, http.StatusNotFound, "", "Not found"},
	{domain.ErrImpersonated, http.StatusForbidden, "impersonation", "Not allowed while impersonating a member"},
	{domain.ErrForbidden, http.StatusForbidden, "", "Forbidden"},
	{domain.ErrNoManager, http.StatusConflict, "no_manager", "No manager is set on the member record, or the manager is not an active member of the organization"},
	{domain.ErrInactive, http.StatusConflict, "member_inactive", "The member is inactive"},
	{domain.ErrConflict, http.StatusConflict, "", "Conflict"},
	{domain.ErrTooLarge, http.StatusRequestEntityTooLarge, "", "Too large"},
}

func init() {
	huma.NewError = func(status int, message string, errs ...error) huma.StatusError {
		return failure(nil, status, message, errs...)
	}
	huma.NewErrorWithContext = failure
}

func failure(ctx huma.Context, status int, message string, errs ...error) huma.StatusError {
	label := ""
	switch {
	case status == http.StatusInternalServerError && len(errs) == 1:
		status, label, message = classify(errs[0])
		var denial domain.Denial
		if errors.As(errs[0], &denial) && ctx != nil && ctx.Context().Value(callerKey{}) != nil {
			ctx.SetHeader("WWW-Authenticate", authenticate(`error="insufficient_scope", scope="`+denial.Permission+`"`))
		}
	case status == http.StatusUnprocessableEntity || status == http.StatusBadRequest && len(errs) > 0:
		status, message = http.StatusBadRequest, invalid(errs)
	}
	if status >= http.StatusInternalServerError && ctx != nil && len(errs) > 0 {
		tag(ctx.Context(), "error", errors.Join(errs...).Error())
	}
	if status == http.StatusInternalServerError {
		message = "Internal error"
	}
	return problem(status, cmp.Or(label, code(status)), message)
}

func problem(status int, label, message string) *models.Failure {
	return &models.Failure{Status: status, Problem: models.Problem{Code: label, Message: message}}
}

func classify(err error) (int, string, string) {
	for _, kind := range kinds {
		if errors.Is(err, kind.kind) {
			return kind.status, kind.code, explain(err, kind.message)
		}
	}
	return http.StatusServiceUnavailable, "", unavailable
}

func explain(err error, fallback string) string {
	var reason domain.Reason
	if errors.As(err, &reason) {
		return cmp.Or(reason.Message, fallback)
	}
	var denial domain.Denial
	if errors.As(err, &denial) {
		return denial.Error()
	}
	return fallback
}

func invalid(errs []error) string {
	var fields []string
	for _, err := range errs {
		var detail huma.ErrorDetailer
		if errors.As(err, &detail) && detail.ErrorDetail().Location != "" {
			fields = append(fields, detail.ErrorDetail().Location)
		}
	}
	if len(fields) == 0 {
		return "Invalid request"
	}
	return "Invalid request: " + strings.Join(fields, ", ")
}

func code(status int) string {
	if value, ok := codes[status]; ok {
		return value
	}
	return "internal"
}

func refuse(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(models.Failure{Problem: models.Problem{Code: code, Message: message}})
}
