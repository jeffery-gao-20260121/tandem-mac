package services

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/netip"
	"time"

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
		holder = domain.Holder{
			ID:                     row.ID,
			Organization:           row.Organization,
			OrganizationName:       row.OrganizationName,
			OrganizationExternalID: plain(row.OrganizationExternalID),
			Member:                 row.Member,
			Email:                  row.Email,
			Name:                   row.Name,
			ExternalID:             plain(row.ExternalID),
			Path:                   plain(row.Path),
		}
		s.holders.Add(index, holder)
	}
	versions := domain.ParseAgent(credential.Agent)
	s.touch(ctx, holder.ID, credential.IP, func(ctx context.Context, address *netip.Addr) error {
		return s.store.TouchToken(ctx, schemas.TouchTokenParams{ID: holder.ID, IP: address, Plugin: optional(versions.Plugin), Client: optional(versions.Client)})
	})
	return holder, nil
}

func (s *Services) MyTokens(ctx context.Context, viewer domain.Viewer, in models.TokensInput) (models.Page[models.Token], error) {
	return tokenCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "tandem.tokens.export"}, func() ([]models.Token, error) {
		if err := s.self(ctx, viewer, domain.TokensRead); err != nil {
			return nil, err
		}
		return s.tokens(ctx, schemas.TokensParams{Organization: viewer.Organization, Member: &viewer.Member, Whole: true})
	})
}

func (s *Services) Tokens(ctx context.Context, viewer domain.Viewer, in models.TokensInput) (models.Page[models.Token], error) {
	return tokenCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "tandem.tokens.export"}, func() ([]models.Token, error) {
		coverage, err := s.scope(ctx, viewer, domain.TokensRead)
		if err != nil {
			return nil, err
		}
		return s.tokens(ctx, schemas.TokensParams{Organization: viewer.Organization, Whole: coverage.Whole, Paths: coverage.Paths(), Members: coverage.People()})
	})
}

func (s *Services) RevokeMyToken(ctx context.Context, viewer domain.Viewer, in models.TokenPath) error {
	if err := s.own(ctx, viewer, domain.TokensRevoke); err != nil {
		return err
	}
	return s.invalidate(ctx, viewer, schemas.TokensParams{Organization: viewer.Organization, ID: &in.ID, Member: &viewer.Member, Whole: true})
}

func (s *Services) RevokeToken(ctx context.Context, viewer domain.Viewer, in models.TokenPath) error {
	coverage, err := s.scope(ctx, viewer, domain.TokensRevoke)
	if err != nil {
		return err
	}
	return s.invalidate(ctx, viewer, schemas.TokensParams{Organization: viewer.Organization, ID: &in.ID, Whole: coverage.Whole, Paths: coverage.Paths(), Members: coverage.People()})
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
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "tandem.tokens.revoke", kind: "token", target: token.ID, details: map[string]string{"member": token.Member}})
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
	if filter.Members == nil {
		filter.Members = []string{}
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
			Member:  row.Member,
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

func (s *Services) Reporting(ctx context.Context, viewer domain.Viewer, in models.DaysInput) (models.Reporting, error) {
	coverage, err := s.scope(ctx, viewer, domain.TokensRead)
	if err != nil {
		return models.Reporting{}, err
	}
	name, err := s.timezone(ctx, s.store, viewer.Organization)
	if err != nil {
		return models.Reporting{}, err
	}
	w, err := s.interval(name, in.Days)
	if err != nil {
		return models.Reporting{}, err
	}
	rows, err := s.store.Reporting(ctx, schemas.ReportingParams{Bounds: w.period.Bounds(w.location, 1), Organization: viewer.Organization, Whole: coverage.Whole, Paths: coverage.Paths(), Members: coverage.People()})
	if err != nil {
		return models.Reporting{}, fmt.Errorf("count the reporting tokens: %w", err)
	}
	result := models.Reporting{Timezone: name, Range: w.span(), Days: make([]models.ReportingDay, w.period.Days)}
	for i, day := range w.period.Dates() {
		result.Days[i].Date = day.Format(time.DateOnly)
	}
	for _, row := range rows {
		result.Days[row.Bin-1].Tokens, result.Days[row.Bin-1].Users = row.Tokens, row.Users
	}
	return result, nil
}

var tokenCatalog = catalog[models.Token]{
	key: func(t models.Token) string { return t.ID },
	sorts: map[string]func(models.Token) any{
		"name":           func(t models.Token) any { return t.Name },
		"email":          func(t models.Token) any { return t.Email },
		"unit":           func(t models.Token) any { return t.Unit },
		"created_at":     func(t models.Token) any { return t.Created },
		"seen_at":        func(t models.Token) any { return t.Seen },
		"plugin_version": func(t models.Token) any { return t.Plugin },
		"client_version": func(t models.Token) any { return t.Client },
	},
	filters: map[string]func(models.Token) []string{
		"unit": func(t models.Token) []string { return ancestry(t.Unit) },
		"state": func(t models.Token) []string {
			if t.Revoked != nil {
				return one("revoked")
			}
			return one("active")
		},
		"plugin_version": func(t models.Token) []string { return present(t.Plugin) },
		"client_version": func(t models.Token) []string { return present(t.Client) },
	},
	ranges: map[string]func(models.Token) *time.Time{
		"seen_at": func(t models.Token) *time.Time { return t.Seen },
	},
	search: []func(models.Token) string{
		func(t models.Token) string { return t.Name },
		func(t models.Token) string { return t.Email },
		func(t models.Token) string { return t.Hint },
		func(t models.Token) string { return plain(t.IP) },
	},
}
