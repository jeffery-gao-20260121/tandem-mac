package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) Login(_ context.Context, in *models.LoginInput) (*models.Redirect, error) {
	attempt, target := h.services.Begin(in.Next)
	value, err := h.cookies.attempts.Encode(pending, attempt)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not start the sign-in")
	}
	return &models.Redirect{Location: target, Cookies: []http.Cookie{cookie(pending, value, "/api/auth", int(window.Seconds()))}}, nil
}

func (h *handlers) Callback(ctx context.Context, in *models.CallbackInput) (*models.Redirect, error) {
	var attempt domain.Attempt
	if in.Attempt == "" || h.cookies.attempts.Decode(pending, in.Attempt, &attempt) != nil || in.State != attempt.State {
		return nil, huma.Error400BadRequest("The sign-in has expired, sign in again")
	}
	clear := cookie(pending, "", "/api/auth", -1)
	person, err := h.services.SignIn(ctx, in.Code, attempt)
	switch {
	case errors.Is(err, domain.ErrInvalid):
		return nil, huma.Error400BadRequest("The sign-in failed, sign in again")
	case errors.Is(err, domain.ErrMissing):
		return &models.Redirect{Location: "/pending", Cookies: []http.Cookie{clear}}, nil
	case err != nil:
		return nil, err
	}
	value, err := h.cookies.sessions.Encode(session, person.Email)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not create the session")
	}
	return &models.Redirect{Location: attempt.Next, Cookies: []http.Cookie{clear, cookie(session, value, "/", 0)}}, nil
}

func (h *handlers) Logout(_ context.Context, _ *struct{}) (*models.Logout, error) {
	return &models.Logout{Cookie: cookie(session, "", "/", -1)}, nil
}
