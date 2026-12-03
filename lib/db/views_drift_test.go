package db

import (
	"context"
	"strings"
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

func TestMigrateHealsDriftedOpenWorkState(t *testing.T) {
	ctx := context.Background()
	r := newScratchTestRepo(t, ctx)
	if _, err := r.pool.Exec(ctx, `CREATE OR REPLACE VIEW open_work_state AS
		SELECT id, project_id, task, detail, updated_at
		FROM work_state WHERE status = 'open'`); err != nil {
		t.Fatalf("regress: %v", err)
	}
	if err := r.Migrate(ctx); err != nil {
		t.Fatalf("heal: %v", err)
	}
	var has int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM pg_attribute a
		JOIN pg_class c ON a.attrelid = c.oid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relname = 'open_work_state'
		  AND a.attname = 'next_action' AND a.attnum > 0 AND NOT a.attisdropped`).Scan(&has); err != nil {
		t.Fatalf("cols: %v", err)
	}
	if has != 1 {
		t.Fatal("open_work_state.next_action not healed")
	}
	if _, err := r.pool.Exec(ctx, `SELECT next_action FROM open_work_state LIMIT 1`); err != nil {
		t.Fatalf("read path: %v", err)
	}
}

func TestDropViewsSQLDerivesFromScript(t *testing.T) {
	script := viewsSQLFn() + `
CREATE OR REPLACE VIEW drift_probe_v1472 AS
SELECT id FROM work_state;`
	stmt := dropViewsSQL(script)
	for _, name := range []string{
		"active_knowledge", "hot_view", "supersede_chains",
		"recall_knowledge", "open_work_state", "drift_probe_v1472",
	} {
		if !strings.Contains(stmt, name) {
			t.Fatalf("drop stmt missing %s: %s", name, stmt)
		}
	}
}
