package db

import (
	"context"
	"testing"
)

func TestMigrateHealsDriftedRecallView(t *testing.T) {
	ctx := context.Background()
	r := newScratchTestRepo(t, ctx)
	if _, err := r.pool.Exec(ctx, `CREATE OR REPLACE VIEW recall_knowledge AS
		SELECT id, topic, summary, tags, entity, domain, claim, confidence, conditions
		FROM knowledge WHERE invalid_at IS NULL AND claim <> 'event'`); err != nil {
		t.Fatalf("regress: %v", err)
	}
	if err := r.Migrate(ctx); err != nil {
		t.Fatalf("heal: %v", err)
	}
	var has int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM pg_attribute a
		JOIN pg_class c ON a.attrelid = c.oid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relname = 'recall_knowledge'
		  AND a.attname = 'status' AND a.attnum > 0 AND NOT a.attisdropped`).Scan(&has); err != nil {
		t.Fatalf("cols: %v", err)
	}
	if has != 1 {
		t.Fatal("recall_knowledge.status not healed")
	}
	if _, err := r.pool.Exec(ctx, `SELECT id, status FROM recall_knowledge LIMIT 1`); err != nil {
		t.Fatalf("read path: %v", err)
	}
}
