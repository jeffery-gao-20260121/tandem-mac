package services

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Authorize(ctx context.Context, in models.DeviceInput) (models.Authorization, error) {
	if in.Client != domain.Client {
		return models.Authorization{}, domain.Refusal{Code: "invalid_client", Message: "Unknown client_id"}
	}
	secret := domain.MintDeviceCode()
	expires := s.now().Add(domain.DeviceLifetime).UTC().Truncate(time.Second)
	for {
		code := domain.MintUserCode()
		err := s.store.CreateDevice(ctx, schemas.CreateDeviceParams{Hash: domain.Digest(secret), Code: domain.Digest(code), Client: in.Client, Expires: expires, Interval: domain.DeviceInterval})
		if repositories.Duplicate(err) {
			continue
		}
		if err != nil {
			return models.Authorization{}, fmt.Errorf("create the device authorization: %w", err)
		}
		shown := domain.FormatUserCode(code)
		verification := s.origin + "/device"
		return models.Authorization{DeviceCode: secret, UserCode: shown, Verification: verification, Complete: verification + "?user_code=" + url.QueryEscape(shown),
			Expires: int(domain.DeviceLifetime.Seconds()), Interval: domain.DeviceInterval}, nil
	}
}

func (s *Services) Token(ctx context.Context, in models.TokenInput) (models.Grant, error) {
	switch {
	case in.GrantType != domain.DeviceGrant && in.GrantType != domain.CodeGrant:
		return models.Grant{}, domain.Refusal{Code: "unsupported_grant_type", Message: "grant_type must be " + domain.DeviceGrant + " or " + domain.CodeGrant}
	case in.Client != domain.Client:
		return models.Grant{}, domain.Refusal{Code: "invalid_client", Message: "Unknown client_id"}
	case in.GrantType == domain.CodeGrant:
		return s.redeem(ctx, in)
	}
	return s.poll(ctx, in)
}

func (s *Services) poll(ctx context.Context, in models.TokenInput) (models.Grant, error) {
	if in.DeviceCode == "" {
		return models.Grant{}, domain.Refusal{Code: "invalid_request", Message: "device_code is required"}
	}
	digest := domain.Digest(in.DeviceCode)
	var grant models.Grant
	var refusal error
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		row, err := q.Device(ctx, digest)
		if repositories.Missing(err) {
			refusal = domain.Refusal{Code: "invalid_grant", Message: "The device code is wrong or already used"}
			return nil
		}
		if err != nil {
			return err
		}
		polled, denied := domain.Device{Expires: row.Expires, Interval: row.Interval, Polled: row.Polled, Approved: row.Approved}.Poll(s.now())
		if denied != nil {
			refusal = denied
			if polled.Polled == row.Polled {
				return nil
			}
			return q.PollDevice(ctx, schemas.PollDeviceParams{Hash: digest, Polled: polled.Polled, Interval: polled.Interval})
		}
		if err := q.DeleteDevice(ctx, digest); err != nil {
			return err
		}
		if !row.Usable {
			refusal = domain.Refusal{Code: "access_denied", Message: "The member or the organization is inactive"}
			return nil
		}
		grant, err = award(ctx, q, domain.Holder{Organization: plain(row.Organization), Member: plain(row.Member), Email: plain(row.Email)})
		return err
	})
	if err != nil {
		return models.Grant{}, fmt.Errorf("poll the device authorization: %w", err)
	}
	return grant, refusal
}

func (s *Services) Device(ctx context.Context, viewer domain.Viewer, in models.DeviceQuery) (models.Device, error) {
	if err := s.own(ctx, viewer, domain.TokensWrite); err != nil {
		return models.Device{}, err
	}
	code, valid := domain.ParseUserCode(in.UserCode)
	if !valid {
		return models.Device{}, domain.Missing("The code is wrong or has expired")
	}
	row, err := s.store.PendingDevice(ctx, schemas.PendingDeviceParams{Code: domain.Digest(code), Now: s.now()})
	if repositories.Missing(err) {
		return models.Device{}, domain.Missing("The code is wrong or has expired")
	}
	if err != nil {
		return models.Device{}, fmt.Errorf("find the device authorization: %w", err)
	}
	return models.Device{Client: row.Client, Created: row.Created, Expires: row.Expires}, nil
}

func (s *Services) Decide(ctx context.Context, viewer domain.Viewer, in models.Decision) error {
	if err := s.own(ctx, viewer, domain.TokensWrite); err != nil {
		return err
	}
	code, valid := domain.ParseUserCode(in.UserCode)
	if !valid {
		return domain.Missing("The code is wrong or has expired")
	}
	return s.store.Transact(ctx, func(q schemas.Querier) error {
		decided, err := q.DecideDevice(ctx, schemas.DecideDeviceParams{Code: domain.Digest(code), Approved: &in.Approve, Organization: &viewer.Organization, Member: &viewer.Member, Now: s.now()})
		if err != nil {
			return fmt.Errorf("decide the device authorization: %w", err)
		}
		if decided == 0 {
			return domain.Missing("The code is wrong or has expired")
		}
		if !in.Approve {
			return nil
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "tandem.tokens.create", kind: "member", target: viewer.Member, details: map[string]string{"client": domain.Client}})
	})
}

func (s *Services) self(ctx context.Context, viewer domain.Viewer, permission string) error {
	if err := personal(viewer); err != nil {
		return err
	}
	return s.can(ctx, viewer, permission, domain.Target{Members: []string{viewer.Member}})
}

func (s *Services) own(ctx context.Context, viewer domain.Viewer, permission string) error {
	switch {
	case viewer.Impersonating():
		return domain.Reason{Kind: domain.ErrImpersonated, Message: "While impersonating, the administrator cannot create credentials or act on the member's own rights; the member has to do this"}
	case viewer.Key != nil && !viewer.Key.Personal():
		return domain.Forbidden("Only user keys a system key issued act on the member's own rights")
	}
	viewer.Key = nil
	return s.self(ctx, viewer, permission)
}

func personal(viewer domain.Viewer) error {
	if err := admitted(viewer); err != nil {
		return err
	}
	if viewer.Member == "" {
		return domain.Forbidden("An organization key acts for the organization, not for a member")
	}
	return nil
}
