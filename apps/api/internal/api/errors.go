package api

import (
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
	http.StatusRequestEntityTooLarge: "payload_too_large",
	http.StatusTooManyRequests:       "rate_limited",
	http.StatusServiceUnavailable:    "unavailable",
}

func init() {
	huma.NewError = func(status int, message string, errs ...error) huma.StatusError {
		return failure(nil, status, message, errs...)
	}
	huma.NewErrorWithContext = failure
}

func failure(ctx huma.Context, status int, message string, errs ...error) huma.StatusError {
	if status == http.StatusInternalServerError && len(errs) == 1 {
		status, message = classify(errs[0])
	}
	if status == http.StatusUnprocessableEntity || status == http.StatusBadRequest && len(errs) > 0 {
		status, message = http.StatusBadRequest, invalid(errs)
	}
	if status >= http.StatusInternalServerError && ctx != nil && len(errs) > 0 {
		tag(ctx.Context(), "error", errors.Join(errs...).Error())
	}
	if status == http.StatusInternalServerError {
		message = "Internal error"
	}
	return &models.Failure{Status: status, Problem: models.Problem{Code: code(status), Message: message}}
}

func classify(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrMissing):
		return http.StatusNotFound, "Not found"
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, "Forbidden"
	}
	return http.StatusServiceUnavailable, unavailable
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
