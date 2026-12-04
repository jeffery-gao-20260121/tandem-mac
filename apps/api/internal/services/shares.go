package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Share(ctx context.Context, holder domain.Holder, in models.ShareInput) (models.Delivery, error) {
	if len(in.Content) > domain.ShareLimit {
		return models.Delivery{}, domain.Reason{Kind: domain.ErrTooLarge, Message: "The weekly report is larger than 64 KB"}
	}
	day, err := time.Parse(time.DateOnly, in.Week)
	if err != nil {
		return models.Delivery{}, domain.Invalid("week_start is not a date")
	}
	author, err := s.member(ctx, holder.Organization, holder.Member)
	if err != nil {
		return models.Delivery{}, err
	}
	if author.Member.Manager == nil {
		return models.Delivery{}, domain.ErrNoManager
	}
	manager, err := s.member(ctx, holder.Organization, *author.Member.Manager)
	if errors.Is(err, domain.ErrMissing) || err == nil && manager.Member.Status != schemas.StatusActive {
		return models.Delivery{}, domain.ErrNoManager
	}
	if err != nil {
		return models.Delivery{}, err
	}
	id, err := s.store.SaveShare(ctx, schemas.SaveShareParams{Organization: holder.Organization, Member: holder.Member, Manager: manager.Member.ID, Week: domain.Monday(day), Content: in.Content})
	if err != nil {
		return models.Delivery{}, fmt.Errorf("share the weekly report: %w", err)
	}
	return models.Delivery{ID: id, Manager: manager.Member.Name}, nil
}

func (s *Services) ReceivedShares(ctx context.Context, viewer domain.Viewer, in models.SharesInput) (models.Page[models.Share], error) {
	return shareCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "tandem.shares.export"}, func() ([]models.Share, error) {
		if err := personal(viewer); err != nil {
			return nil, err
		}
		return s.shares(ctx, schemas.SharesParams{Organization: viewer.Organization, Manager: &viewer.Member})
	})
}

func (s *Services) SentShares(ctx context.Context, viewer domain.Viewer, in models.SharesInput) (models.Page[models.Share], error) {
	return shareCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "tandem.shares.export"}, func() ([]models.Share, error) {
		if err := s.self(ctx, viewer, domain.SharesWrite); err != nil {
			return nil, err
		}
		return s.shares(ctx, schemas.SharesParams{Organization: viewer.Organization, Member: &viewer.Member})
	})
}

func (s *Services) OpenShare(ctx context.Context, viewer domain.Viewer, in models.SharePath) (models.ShareDetail, error) {
	if err := personal(viewer); err != nil {
		return models.ShareDetail{}, err
	}
	if viewer.Key != nil && !viewer.Key.Personal() {
		return models.ShareDetail{}, domain.Forbidden("Only user keys a system key issued act on the member's own rights")
	}
	content, err := s.store.OpenShare(ctx, schemas.OpenShareParams{Mark: !viewer.Impersonating(), Organization: viewer.Organization, ID: in.ID, Manager: viewer.Member})
	if repositories.Missing(err) {
		return models.ShareDetail{}, domain.Missing("Weekly report not found")
	}
	if err != nil {
		return models.ShareDetail{}, fmt.Errorf("open the weekly report: %w", err)
	}
	list, err := s.shares(ctx, schemas.SharesParams{Organization: viewer.Organization, ID: &in.ID})
	if err != nil {
		return models.ShareDetail{}, err
	}
	if len(list) == 0 {
		return models.ShareDetail{}, domain.Missing("Weekly report not found")
	}
	return models.ShareDetail{Share: list[0], Content: content}, nil
}

func (s *Services) WithdrawShare(ctx context.Context, viewer domain.Viewer, in models.SharePath) error {
	if err := s.own(ctx, viewer, domain.SharesWrite); err != nil {
		return err
	}
	deleted, err := s.store.WithdrawShare(ctx, schemas.WithdrawShareParams{Organization: viewer.Organization, ID: in.ID, Member: viewer.Member})
	if err != nil {
		return fmt.Errorf("withdraw the weekly report: %w", err)
	}
	if deleted == 0 {
		return domain.Missing("Weekly report not found")
	}
	return nil
}

func (s *Services) shares(ctx context.Context, filter schemas.SharesParams) ([]models.Share, error) {
	rows, err := s.store.Shares(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list weekly reports: %w", err)
	}
	list := make([]models.Share, 0, len(rows))
	for _, row := range rows {
		list = append(list, models.Share{
			ID:          row.ID,
			Member:      row.Member,
			Email:       row.Email,
			Name:        row.Name,
			Manager:     row.Manager,
			ManagerName: row.ManagerName,
			Week:        row.Week.Format(time.DateOnly),
			Created:     row.Created,
			Read:        row.Read,
		})
	}
	return list, nil
}

var shareCatalog = catalog[models.Share]{
	key: func(s models.Share) string { return s.ID },
	sorts: map[string]func(models.Share) any{
		"week_start": func(s models.Share) any { return s.Week },
		"created_at": func(s models.Share) any { return s.Created },
		"name":       func(s models.Share) any { return s.Name },
	},
	filters: map[string]func(models.Share) []string{
		"state": func(s models.Share) []string {
			if s.Read != nil {
				return one("read")
			}
			return one("unread")
		},
	},
	search: []func(models.Share) string{
		func(s models.Share) string { return s.Name },
		func(s models.Share) string { return s.Email },
		func(s models.Share) string { return s.ManagerName },
		func(s models.Share) string { return s.Manager },
	},
}
