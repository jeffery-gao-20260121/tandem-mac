package services

import (
	"context"
	"fmt"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) CreateCode(ctx context.Context, viewer domain.Viewer) (models.Code, error) {
	if err := s.own(ctx, viewer, domain.TokensWrite); err != nil {
		return models.Code{}, err
	}
	code := domain.MintCode()
	expires := s.now().Add(domain.CodeLifetime).UTC().Truncate(time.Second)
	if err := s.store.CreateCode(ctx, schemas.CreateCodeParams{Hash: domain.Digest(code), Organization: viewer.Organization, Email: viewer.Email, Expires: expires}); err != nil {
		return models.Code{}, fmt.Errorf("create the install code: %w", err)
	}
	return models.Code{Code: domain.FormatCode(code), Expires: expires}, nil
}

func (s *Services) Exchange(ctx context.Context, in models.Exchange) (models.Installation, error) {
	code, valid := domain.ParseCode(in.Code)
	if !valid {
		return models.Installation{}, domain.Invalid("The install code is malformed")
	}
	digest := domain.Digest(code)
	token := domain.MintToken()
	var installation models.Installation
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		row, err := q.Code(ctx, digest)
		switch {
		case repositories.Missing(err):
			return domain.Invalid("The install code is wrong")
		case err != nil:
			return err
		case row.Used != nil:
			return domain.Invalid("The install code has been used")
		case !row.Expires.After(s.now()):
			return domain.ErrExpired
		case !row.Usable:
			return domain.Invalid("The member or the organization is inactive")
		}
		if err := q.UseCode(ctx, digest); err != nil {
			return err
		}
		id, err := q.CreateToken(ctx, schemas.CreateTokenParams{Organization: row.Organization, Email: row.Email, Hash: domain.Digest(token), Hint: domain.Hint(token)})
		if err != nil {
			return err
		}
		entry := audit{organization: row.Organization, actor: domain.Holder{ID: id, Organization: row.Organization, Email: row.Email}, action: "tandem.tokens.create", kind: "token", target: id, details: map[string]string{"email": row.Email, "hint": domain.Hint(token)}}
		if err := record(ctx, q, entry); err != nil {
			return err
		}
		resolved, err := s.effective(ctx, q, row.Organization, domain.Chain(nil, plain(row.Path)))
		if err != nil {
			return err
		}
		config, err := decode[models.Config](resolved)
		installation = models.Installation{Token: token, Email: row.Email, Config: config}
		return err
	})
	if err != nil {
		return models.Installation{}, fmt.Errorf("exchange the install code: %w", err)
	}
	return installation, nil
}

func (s *Services) self(ctx context.Context, viewer domain.Viewer, permission string) error {
	if err := admitted(viewer); err != nil {
		return err
	}
	return s.can(ctx, viewer, permission, domain.Target{Members: []string{viewer.Email}})
}

func (s *Services) own(ctx context.Context, viewer domain.Viewer, permission string) error {
	if viewer.Impersonating() {
		return domain.Reason{Kind: domain.ErrImpersonated, Message: "While impersonating, the administrator cannot create credentials or act on the member's own rights; the member has to do this"}
	}
	return s.self(ctx, viewer, permission)
}
