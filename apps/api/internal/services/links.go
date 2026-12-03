package services

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) CreateLink(ctx context.Context, key domain.Key, in models.LinkPath) (models.Link, error) {
	if key.Level != domain.LevelOrganization || key.Organization != in.Organization {
		return models.Link{}, domain.Forbidden("The key cannot create links in this organization")
	}
	if err := s.can(ctx, key, domain.LinksWrite, domain.Target{}); err != nil {
		return models.Link{}, err
	}
	member, err := s.member(ctx, in.Organization, strings.ToLower(in.Email))
	if err != nil {
		return models.Link{}, err
	}
	if member.Member.Status != schemas.StatusActive {
		return models.Link{}, domain.Missing("The member is inactive")
	}
	token := domain.Random(domain.LinkLength)
	expires := s.now().Add(domain.LinkLifetime).UTC().Truncate(time.Second)
	email := member.Member.Email
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		if err := q.CreateLink(ctx, schemas.CreateLinkParams{Hash: domain.Digest(token), Organization: in.Organization, Email: email, Key: key.ID, Expires: expires}); err != nil {
			return err
		}
		return record(ctx, q, audit{organization: in.Organization, actor: key, action: "iam.links.create", kind: "member", target: email})
	})
	if err != nil {
		return models.Link{}, fmt.Errorf("create the link: %w", err)
	}
	return models.Link{URL: s.origin + "/api/auth/link?" + url.Values{"token": {token}}.Encode(), Expires: expires}, nil
}

func (s *Services) Redeem(ctx context.Context, token string) (domain.Viewer, error) {
	if !domain.IsLink(token) {
		return domain.Viewer{}, domain.Invalid("The link is malformed")
	}
	link, err := s.store.RedeemLink(ctx, domain.Digest(token))
	if repositories.Missing(err) {
		return domain.Viewer{}, domain.Invalid("The link is invalid, expired or already used")
	}
	if err != nil {
		return domain.Viewer{}, fmt.Errorf("redeem the link: %w", err)
	}
	viewer := domain.Viewer{Email: link.Email, Organization: link.Organization, Confined: true, Started: s.now()}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		organization, err := q.Organization(ctx, link.Organization)
		if err != nil {
			return err
		}
		member, err := q.Member(ctx, schemas.MemberParams{Organization: link.Organization, Email: link.Email})
		if err != nil {
			return err
		}
		if !organization.Active || member.Member.Status != schemas.StatusActive {
			return domain.Invalid("The member or the organization is inactive")
		}
		return record(ctx, q, audit{organization: link.Organization, actor: viewer, action: "iam.links.redeem", kind: "member", target: member.Member.Email,
			details: map[string]string{"key": link.Key}})
	})
	if err != nil {
		return domain.Viewer{}, fmt.Errorf("redeem the link: %w", err)
	}
	return viewer, nil
}
