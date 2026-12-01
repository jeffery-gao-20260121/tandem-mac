package audit_test

import (
	"context"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/audit"
	"github.com/mspbots/tandem/apps/api/internal/database/databasetest"
)

func TestRecord(t *testing.T) {
	db := databasetest.Begin(t)
	ctx := context.Background()

	if err := audit.New(db).Record(ctx, "admin@example.com", "view", "user@example.com", map[string]any{"session": "s1", "turn": 2}); err != nil {
		t.Fatal(err)
	}

	var actor, action, target, session string
	var turn int
	err := db.QueryRow(ctx, `select actor, action, target, detail->>'session', (detail->>'turn')::int from audits order by id desc limit 1`).Scan(&actor, &action, &target, &session, &turn)
	if err != nil || actor != "admin@example.com" || action != "view" || target != "user@example.com" || session != "s1" || turn != 2 {
		t.Fatalf("audit = %s %s %s %s %d, %v", actor, action, target, session, turn, err)
	}
}
