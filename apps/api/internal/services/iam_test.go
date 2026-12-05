package services

import (
	"context"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type unbound struct{ Store }

func (unbound) Entitlements(context.Context, schemas.EntitlementsParams) ([]schemas.EntitlementsRow, error) {
	return nil, nil
}

func TestImpersonationHoldsSessionsDelete(t *testing.T) {
	s := &Services{store: unbound{}}
	for _, viewer := range []domain.Viewer{
		{Organization: "organization", Member: "member"},
		{Organization: "organization", Member: "member", Admin: true},
	} {
		coverage, err := s.coverage(context.Background(), viewer, domain.SessionsDelete)
		if err != nil || coverage.Whole != viewer.Admin {
			t.Errorf("an admin %v holds tandem.sessions.delete on the whole organization: %v, %v", viewer.Admin, coverage.Whole, err)
		}
	}
}
