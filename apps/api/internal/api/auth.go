package api

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

var errOIDC = domain.Missing("OIDC sign-in is not enabled on this site; only the administrator signs in")

func (h *handlers) ListMethods(context.Context, *struct{}) (*models.Output[models.Methods], error) {
	return respond(h.services.Methods(), nil)
}

func (h *handlers) Login(ctx context.Context, in *models.LoginInput) (*models.Redirect, error) {
	if !h.services.OIDC() {
		return nil, errOIDC
	}
	attempt, target, err := h.services.Begin(ctx, *in)
	if err != nil {
		return failed(ctx, "failed", err), nil
	}
	value, err := h.cookies.attempts.Encode(attemptCookie, attempt)
	if err != nil {
		return failed(ctx, "failed", err), nil
	}
	return &models.Redirect{Location: target, Cookies: []http.Cookie{cookie(attemptCookie, value, "/api/auth", int(domain.AttemptLifetime.Seconds()))}}, nil
}

func (h *handlers) Callback(ctx context.Context, in *models.CallbackInput) (*models.Redirect, error) {
	if !h.services.OIDC() {
		return nil, errOIDC
	}
	clear := cookie(attemptCookie, "", "/api/auth", -1)
	var attempt domain.Attempt
	if in.Attempt == "" || h.cookies.attempts.Decode(attemptCookie, in.Attempt, &attempt) != nil || subtle.ConstantTimeCompare([]byte(in.State), []byte(attempt.State)) != 1 {
		return failed(ctx, "failed", errors.New("the sign-in attempt is missing, expired or does not match the state"), clear), nil
	}
	if in.Error != "" || in.Code == "" {
		return failed(ctx, "failed", fmt.Errorf("the identity provider returned the error %q", in.Error), clear), nil
	}
	viewer, err := h.services.Finish(ctx, attempt, in.Code)
	switch {
	case errors.Is(err, domain.ErrPending):
		tag(ctx, "error", err.Error())
		return &models.Redirect{Location: "/pending", Cookies: []http.Cookie{clear}}, nil
	case errors.Is(err, domain.ErrUnverified):
		return failed(ctx, "unverified", err, clear), nil
	case err != nil:
		return failed(ctx, "failed", err, clear), nil
	}
	issued, err := h.issue(viewer)
	if err != nil {
		return failed(ctx, "failed", err, clear), nil
	}
	return &models.Redirect{Location: attempt.Next, Cookies: []http.Cookie{clear, issued}}, nil
}

func (h *handlers) Link(ctx context.Context, in *models.LinkInput) (*models.Redirect, error) {
	viewer, err := h.services.Redeem(ctx, in.Token)
	if err != nil {
		return failed(ctx, "link", err), nil
	}
	issued, err := h.issue(viewer)
	if err != nil {
		return failed(ctx, "link", err), nil
	}
	return &models.Redirect{Location: "/", Cookies: []http.Cookie{issued}}, nil
}

func (h *handlers) LoginAdmin(ctx context.Context, in *models.PasswordRequest) (*models.MeOutput, error) {
	ip, _ := ctx.Value(addressKey{}).(string)
	viewer, err := h.services.Administrator(ctx, in.Body.Password, ip)
	if errors.Is(err, domain.ErrInvalid) {
		h.strike(ip)
		return nil, problem(http.StatusUnauthorized, "invalid_password", "The password is wrong")
	}
	if err != nil {
		return nil, err
	}
	h.streaks.Remove(ip)
	return h.enter(ctx, viewer)
}

func (h *handlers) Logout(_ context.Context, _ *struct{}) (*models.Logout, error) {
	return &models.Logout{Cookie: cookie(sessionCookie, "", "/", -1)}, nil
}

func failed(ctx context.Context, reason string, err error, cookies ...http.Cookie) *models.Redirect {
	tag(ctx, "error", err.Error())
	return &models.Redirect{Location: "/login?error=" + reason, Cookies: cookies}
}
