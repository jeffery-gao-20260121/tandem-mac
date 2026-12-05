package services

import (
	"context"
	"fmt"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) RequestDeletion(ctx context.Context, viewer domain.Viewer) (models.Deletion, bool, error) {
	if err := s.own(ctx, viewer, domain.DeletionsWrite); err != nil {
		return models.Deletion{}, false, err
	}
	created, err := s.store.RequestDeletion(ctx, schemas.RequestDeletionParams{Organization: viewer.Organization, Member: viewer.Member})
	if err != nil {
		return models.Deletion{}, false, fmt.Errorf("request the deletion: %w", err)
	}
	deletion, err := s.deletion(ctx, schemas.DeletionsParams{Organization: viewer.Organization, Member: &viewer.Member, Whole: true})
	return deletion, created > 0, err
}

func (s *Services) MyDeletion(ctx context.Context, viewer domain.Viewer) (models.Deletion, error) {
	if err := s.self(ctx, viewer, domain.DeletionsRead); err != nil {
		return models.Deletion{}, err
	}
	return s.deletion(ctx, schemas.DeletionsParams{Organization: viewer.Organization, Member: &viewer.Member, Whole: true})
}

func (s *Services) Deletions(ctx context.Context, viewer domain.Viewer, in models.DeletionsInput) (models.Page[models.Deletion], error) {
	return deletionCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "tandem.deletions.export"}, func() ([]models.Deletion, error) {
		coverage, err := s.scope(ctx, viewer, domain.DeletionsRead)
		if err != nil {
			return nil, err
		}
		return s.deletions(ctx, schemas.DeletionsParams{Organization: viewer.Organization, Whole: coverage.Whole, Paths: coverage.Paths(), Members: coverage.People()})
	})
}

func (s *Services) ResolveDeletion(ctx context.Context, viewer domain.Viewer, in models.DeletionUpdate) (models.Deletion, error) {
	coverage, err := s.scope(ctx, viewer, domain.DeletionsHandle)
	if err != nil {
		return models.Deletion{}, err
	}
	filter := schemas.DeletionsParams{Organization: viewer.Organization, ID: &in.ID, Whole: coverage.Whole, Paths: coverage.Paths(), Members: coverage.People()}
	request, err := s.deletion(ctx, filter)
	if err != nil {
		return models.Deletion{}, err
	}
	if request.Status != string(schemas.ResolutionPending) {
		return models.Deletion{}, domain.Conflict("The request has been handled")
	}
	done := in.Body.Status == string(schemas.ResolutionDone)
	details := map[string]any{"status": in.Body.Status, "note": in.Body.Note}
	if done {
		traces, err := s.erase(ctx, request.Member)
		if err != nil {
			return models.Deletion{}, err
		}
		details["traces"] = traces
	}
	e := &effects{}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		e.q = q
		claimed, err := q.ResolveDeletion(ctx, schemas.ResolveDeletionParams{
			Organization: viewer.Organization,
			ID:           in.ID,
			Status:       schemas.Resolution(in.Body.Status),
			Handler:      new(viewer.Label()),
			Note:         optional(in.Body.Note),
		})
		if err != nil {
			return err
		}
		if claimed == 0 {
			return domain.Conflict("The request has been handled")
		}
		if done {
			member := schemas.DeleteTurnsParams{Organization: viewer.Organization, Member: request.Member}
			if details["turns"], err = q.DeleteTurns(ctx, member); err != nil {
				return err
			}
			if _, err = q.DeleteSessionEvents(ctx, schemas.DeleteSessionEventsParams(member)); err != nil {
				return err
			}
			if details["sessions"], err = q.DeleteSessions(ctx, schemas.DeleteSessionsParams(member)); err != nil {
				return err
			}
			if details["shares"], err = q.DeleteShares(ctx, schemas.DeleteSharesParams{Organization: member.Organization, Member: member.Member}); err != nil {
				return err
			}
			current, err := q.Member(ctx, schemas.MemberParams{Organization: viewer.Organization, ID: &request.Member})
			if err != nil {
				return err
			}
			entry := schemas.SaveMemberParams(current.Member)
			entry.Status = schemas.StatusInactive
			if _, err := s.save(ctx, q, e, change{actor: viewer, entry: entry, previous: &current.Member, quiet: true}); err != nil {
				return err
			}
			if err := e.RevokeTokens(ctx, viewer.Organization, request.Member); err != nil {
				return err
			}
			details["tokens"] = len(e.revoked)
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "tandem.deletions.handle", kind: "member", target: request.Member, details: details})
	})
	if err != nil {
		return models.Deletion{}, fmt.Errorf("resolve the deletion request: %w", err)
	}
	s.evict(e)
	return s.deletion(ctx, filter)
}

func (s *Services) erase(ctx context.Context, member string) (int, error) {
	roots, err := s.archive.Observations(ctx, domain.Query{From: time.Unix(0, 0).UTC(), To: s.now(), User: member, Root: true, Fields: []string{"core"}})
	if err != nil {
		return 0, err
	}
	seen := make(map[string]bool, len(roots))
	traces := make([]string, 0, len(roots))
	for _, root := range roots {
		if root.Trace != "" && !seen[root.Trace] {
			seen[root.Trace] = true
			traces = append(traces, root.Trace)
		}
	}
	if len(traces) == 0 {
		return 0, nil
	}
	return len(traces), s.archive.Delete(ctx, traces)
}

func (s *Services) deletion(ctx context.Context, filter schemas.DeletionsParams) (models.Deletion, error) {
	list, err := s.deletions(ctx, filter)
	if err != nil {
		return models.Deletion{}, err
	}
	if len(list) == 0 {
		return models.Deletion{}, domain.Missing("Deletion request not found")
	}
	return list[0], nil
}

func (s *Services) deletions(ctx context.Context, filter schemas.DeletionsParams) ([]models.Deletion, error) {
	if filter.Paths == nil {
		filter.Paths = []string{}
	}
	if filter.Members == nil {
		filter.Members = []string{}
	}
	rows, err := s.store.Deletions(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list deletion requests: %w", err)
	}
	tree, err := s.tree(ctx, filter.Organization)
	if err != nil {
		return nil, err
	}
	list := make([]models.Deletion, 0, len(rows))
	for _, row := range rows {
		list = append(list, models.Deletion{
			ID:        row.ID,
			Member:    row.Member,
			Email:     row.Email,
			Name:      row.Name,
			Unit:      slugs(tree, row.Unit),
			Status:    string(row.Status),
			Requested: row.Requested,
			Handled:   row.Handled,
			Handler:   row.Handler,
			Note:      row.Note,
		})
	}
	return list, nil
}

var deletionCatalog = catalog[models.Deletion]{
	key: func(d models.Deletion) string { return d.ID },
	sorts: map[string]func(models.Deletion) any{
		"requested_at": func(d models.Deletion) any { return d.Requested },
		"handled_at":   func(d models.Deletion) any { return d.Handled },
		"name":         func(d models.Deletion) any { return d.Name },
	},
	filters: map[string]func(models.Deletion) []string{
		"unit":   func(d models.Deletion) []string { return ancestry(d.Unit) },
		"status": func(d models.Deletion) []string { return one(d.Status) },
	},
	ranges: map[string]func(models.Deletion) *time.Time{
		"handled_at": func(d models.Deletion) *time.Time { return d.Handled },
	},
	search: []func(models.Deletion) string{
		func(d models.Deletion) string { return d.Name },
		func(d models.Deletion) string { return d.Email },
		func(d models.Deletion) string { return plain(d.Note) },
	},
}
