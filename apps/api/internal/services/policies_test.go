package services

import (
	"context"
	"testing"
)

func TestEnabledTakesTheLongestPrefix(t *testing.T) {
	s, tx := begin(t)
	ctx := context.Background()
	exec(t, tx, `insert into policies (prefix, key, value) values
		('*', 'content_upload', 'true'),
		('legal', 'content_upload', 'false'),
		('legal/contracts', 'content_upload', 'true'),
		('rd', 'capture_images', 'false')`)
	cases := map[string]bool{
		"rd/platform":           true,
		"legal":                 false,
		"legal/team":            false,
		"legal/contracts":       true,
		"legal/contracts/inner": true,
		"legal2":                true,
	}
	for namespace, want := range cases {
		got, err := s.Enabled(ctx, namespace, "content_upload")
		if err != nil || got != want {
			t.Errorf("%s = %v, %v", namespace, got, err)
		}
	}
	if got, err := s.Enabled(ctx, "sales", "min_switch"); err != nil || !got {
		t.Errorf("unset switch = %v, %v", got, err)
	}
}
