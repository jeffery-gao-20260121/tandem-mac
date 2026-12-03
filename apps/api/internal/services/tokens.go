package services

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/netip"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Verify(ctx context.Context, credential domain.Credential) (domain.Holder, error) {
	if !domain.IsToken(credential.Secret) {
		return domain.Holder{}, domain.ErrInvalid
	}
	digest := domain.Digest(credential.Secret)
	index := hex.EncodeToString(digest)
	holder, cached := s.holders.Get(index)
	if !cached {
		row, err := s.store.Holder(ctx, digest)
		if repositories.Missing(err) {
			return domain.Holder{}, domain.ErrInvalid
		}
		if err != nil {
			return domain.Holder{}, fmt.Errorf("verify the token: %w", err)
		}
		holder = domain.Holder{ID: row.ID, Organization: row.Organization, Email: row.Email, Path: plain(row.Path)}
		s.holders.Add(index, holder)
	}
	versions := domain.ParseAgent(credential.Agent)
	s.touch(ctx, holder.ID, credential.IP, func(ctx context.Context, address *netip.Addr) error {
		return s.store.TouchToken(ctx, schemas.TouchTokenParams{ID: holder.ID, IP: address, Plugin: optional(versions.Plugin), Client: optional(versions.Client)})
	})
	return holder, nil
}

func (s *Services) MyTokens(ctx context.Context, viewer domain.Viewer) ([]models.Token, error) {
	if err := s.self(ctx, viewer, domain.TokensRead); err != nil {
		return nil, err
	}
	return s.tokens(ctx, schemas.TokensParams{Organization: viewer.Organization, Email: &viewer.Email, Whole: true})
}

func (s *Services) Tokens(ctx context.Context, viewer domain.Viewer) ([]models.Token, error) {
	coverage, err := s.scope(ctx, viewer, domain.TokensRead)
	if err != nil {
		return nil, err
	}
	return s.tokens(ctx, schemas.TokensParams{Organization: viewer.Organization, Whole: coverage.Whole, Paths: coverage.Paths(), Emails: coverage.Emails()})
}

func (s *Services) RevokeMyToken(ctx context.Context, viewer domain.Viewer, in models.TokenPath) error {
	if err := s.own(ctx, viewer, domain.TokensRevoke); err != nil {
		return err
	}
	return s.invalidate(ctx, viewer, schemas.TokensParams{Organization: viewer.Organization, ID: &in.ID, Email: &viewer.Email, Whole: true})
}

func (s *Services) RevokeToken(ctx context.Context, viewer domain.Viewer, in models.TokenPath) error {
	coverage, err := s.scope(ctx, viewer, domain.TokensRevoke)
	if err != nil {
		return err
	}
	return s.invalidate(ctx, viewer, schemas.TokensParams{Organization: viewer.Organization, ID: &in.ID, Whole: coverage.Whole, Paths: coverage.Paths(), Emails: coverage.Emails()})
}

func (s *Services) invalidate(ctx context.Context, viewer domain.Viewer, filter schemas.TokensParams) error {
	var revoked []byte
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		rows, err := q.Tokens(ctx, fill(filter))
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return domain.Missing("Token not found")
		}
		token := rows[0]
		changed, err := q.RevokeToken(ctx, token.ID)
		if err != nil || changed == 0 {
			return err
		}
		revoked = token.Hash
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "tandem.tokens.revoke", kind: "token", target: token.ID, details: map[string]string{"email": token.Email}})
	})
	if err != nil {
		return fmt.Errorf("revoke the token: %w", err)
	}
	s.forget(revoked)
	return nil
}

func (s *Services) forget(hashes ...[]byte) {
	for _, hash := range hashes {
		if hash != nil {
			s.holders.Remove(hex.EncodeToString(hash))
		}
	}
}

func fill(filter schemas.TokensParams) schemas.TokensParams {
	if filter.Paths == nil {
		filter.Paths = []string{}
	}
	if filter.Emails == nil {
		filter.Emails = []string{}
	}
	return filter
}

func (s *Services) tokens(ctx context.Context, filter schemas.TokensParams) ([]models.Token, error) {
	rows, err := s.store.Tokens(ctx, fill(filter))
	if err != nil {
		return nil, fmt.Errorf("list tokens: %w", err)
	}
	tree, err := s.tree(ctx, filter.Organization)
	if err != nil {
		return nil, err
	}
	list := make([]models.Token, 0, len(rows))
	for _, row := range rows {
		token := models.Token{
			ID:      row.ID,
			Email:   row.Email,
			Name:    row.Name,
			Unit:    slugs(tree, row.Unit),
			Hint:    row.Hint,
			Created: row.Created,
			Seen:    row.Seen,
			Plugin:  row.Plugin,
			Client:  row.Client,
			Revoked: row.Revoked,
		}
		if row.IP != nil {
			token.IP = optional(row.IP.String())
		}
		list = append(list, token)
	}
	return list, nil
}
