package services

import (
	"context"
	"testing"
)

func TestViewIsAudited(t *testing.T) {
	s, tx := begin(t)
	ctx := context.Background()

	if err := s.view(ctx, "admin@example.com", "user@example.com", map[string]any{"session": "s1", "turn": 2}); err != nil {
		t.Fatal(err)
	}

	var actor, action, target, session string
	var turn int
	err := tx.QueryRow(ctx, `select actor, action, target, detail->>'session', (detail->>'turn')::int from audits order by id desc limit 1`).Scan(&actor, &action, &target, &session, &turn)
	if err != nil || actor != "admin@example.com" || action != "view" || target != "user@example.com" || session != "s1" || turn != 2 {
		t.Fatalf("audit = %s %s %s %s %d, %v", actor, action, target, session, turn, err)
	}
}
