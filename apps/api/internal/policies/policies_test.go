package policies_test

import (
	"context"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/database/databasetest"
	"github.com/mspbots/tandem/apps/api/internal/policies"
)

func TestEnabledTakesTheLongestPrefix(t *testing.T) {
	db := databasetest.Begin(t)
	ctx := context.Background()
	if _, err := db.Exec(ctx, `insert into policies (prefix, key, value) values
		('*', 'content_upload', 'true'),
		('legal', 'content_upload', 'false'),
		('legal/contracts', 'content_upload', 'true'),
		('rd', 'capture_images', 'false')`); err != nil {
		t.Fatal(err)
	}
	store := policies.New(db)
	cases := map[string]bool{
		"rd/platform":           true,
		"legal":                 false,
		"legal/team":            false,
		"legal/contracts":       true,
		"legal/contracts/inner": true,
		"legal2":                true,
	}
	for namespace, want := range cases {
		got, err := store.Enabled(ctx, namespace, "content_upload")
		if err != nil || got != want {
			t.Errorf("%s = %v, %v", namespace, got, err)
		}
	}
	if got, err := store.Enabled(ctx, "sales", "min_switch"); err != nil || !got {
		t.Errorf("unset switch = %v, %v", got, err)
	}
}
