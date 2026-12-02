package services

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/netip"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Verify(ctx context.Context, token, ip string) (domain.Holder, error) {
	digest, err := domain.Digest(token)
	if err != nil {
		return domain.Holder{}, err
	}
	key := hex.EncodeToString(digest)
	holder, ok := s.holders.Get(key)
	if !ok {
		row, err := s.store.Holder(ctx, digest)
		if repositories.Missing(err) {
			return domain.Holder{}, domain.ErrInvalid
		}
		if err != nil {
			return domain.Holder{}, fmt.Errorf("verify the token: %w", err)
		}
		holder = domain.Holder{ID: row.ID, Email: row.Email, Namespace: row.Namespace}
		s.holders.Add(key, holder)
	}
	s.touch(ctx, holder.ID, ip)
	return holder, nil
}

func (s *Services) touch(ctx context.Context, id, ip string) {
	if _, recent := s.seen.Get(id); recent {
		return
	}
	var address *netip.Addr
	if parsed, err := netip.ParseAddr(ip); err == nil {
		address = &parsed
	}
	if err := s.store.Touch(ctx, schemas.TouchParams{ID: id, IP: address}); err != nil {
		s.log.WarnContext(ctx, "token usage not recorded", "token", id, "error", err)
		return
	}
	s.seen.Add(id, struct{}{})
}
