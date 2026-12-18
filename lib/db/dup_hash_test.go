package db

import (
	"context"
	"testing"
	"time"
)

func insertKnowledge(t *testing.T, r *Repo, hash string, status string) int {
	t.Helper()
	rec := knowledgeRec(hash)
	if status != "" {
		rec["status"] = status
	}
	ids, err := r.InsertBatch(context.Background(), []map[string]any{rec})
	if err != nil {
		t.Fatalf("적립(%s): %v", hash, err)
	}
	return ids[0]
}

func hashOf(t *testing.T, r *Repo, id int) *string {
	t.Helper()
	var h *string
	if err := r.pool.QueryRow(context.Background(),
		`SELECT content_hash FROM knowledge WHERE id = $1`, id).Scan(&h); err != nil {
		t.Fatalf("content_hash 조회 id=%d: %v", id, err)
	}
	return h
}

func TestSupersededHashReingestRevives(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()

	oldID := insertKnowledge(t, r, "reingest-demo-hash", "")
	newID := insertKnowledge(t, r, "reingest-successor-hash", "")

	if _, err := r.Supersede(ctx, oldID, newID, time.Now()); err != nil {
		t.Fatalf("supersede: %v", err)
	}
	if h := hashOf(t, r, oldID); h != nil {
		t.Fatalf("supersede 후 content_hash = %q, want NULL(재적립 유니크 충돌 원인)", *h)
	}
	if _, _, _, exists, err := r.DupRowByHash(ctx, "reingest-demo-hash"); err != nil || exists {
		t.Fatalf("무효 행 dup 조회 = (exists=%v, err=%v), want (false, nil)", exists, err)
	}

	revivedID := insertKnowledge(t, r, "reingest-demo-hash", "")
	if revivedID == oldID {
		t.Fatalf("재적립이 기존 행 재사용 — 신규 active 행이어야 함")
	}
	id, _, state, exists, err := r.DupRowByHash(ctx, "reingest-demo-hash")
	if err != nil || !exists {
		t.Fatalf("재적립 후 dup 조회 = (exists=%v, err=%v), want (true, nil)", exists, err)
	}
	if id != revivedID || state != "active" {
		t.Fatalf("재적립 후 dup 행 = (id=%d, state=%q), want (id=%d, active)", id, state, revivedID)
	}
}

func TestExpirePendingClearsHash(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()

	id := insertKnowledge(t, r, "expire-demo-hash", "pending")
	if _, err := r.Invalidate(ctx, []int{id}, "expire-pending"); err != nil {
		t.Fatalf("invalidate(expire-pending): %v", err)
	}
	if h := hashOf(t, r, id); h != nil {
		t.Fatalf("expire-pending 후 content_hash = %q, want NULL", *h)
	}

	revived := insertKnowledge(t, r, "expire-demo-hash", "")
	if _, _, _, exists, err := r.DupRowByHash(ctx, "expire-demo-hash"); err != nil || !exists {
		t.Fatalf("재적립 후 dup 조회 = (exists=%v, err=%v), want (true, nil)", exists, err)
	}
	if revived == id {
		t.Fatalf("무효 pending 행 재적립 부활 실패 — 신규 행이어야 함")
	}
}

func TestDupRowByHashIgnoresInvalid(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()

	id := insertKnowledge(t, r, "legacy-demo-hash", "")
	if _, err := r.pool.Exec(ctx,
		`UPDATE knowledge SET status = 'invalidated', invalid_at = now() WHERE id = $1`, id); err != nil {
		t.Fatalf("레거시 무효화(해시 잔존 모방): %v", err)
	}
	if h := hashOf(t, r, id); h == nil {
		t.Fatalf("레거시 모방 실패 — content_hash가 이미 NULL")
	}
	if _, _, _, exists, err := r.DupRowByHash(ctx, "legacy-demo-hash"); err != nil || exists {
		t.Fatalf("무효+해시 잔존 조회 = (exists=%v, err=%v), want (false, nil)", exists, err)
	}
}

func TestGateBackfillsInvalidHashes(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()

	activeID := insertKnowledge(t, r, "backfill-active-hash", "")
	invalidID := insertKnowledge(t, r, "backfill-invalid-hash", "")
	if _, err := r.pool.Exec(ctx,
		`UPDATE knowledge SET status = 'invalidated', invalid_at = now() WHERE id = $1`, invalidID); err != nil {
		t.Fatalf("레거시 무효화: %v", err)
	}
	if _, err := r.pool.Exec(ctx,
		`UPDATE meta SET value = '23' WHERE key = 'schema_version'`); err != nil {
		t.Fatalf("버전 23으로 되돌림: %v", err)
	}

	if err := r.EnsureSchemaV24(ctx); err != nil {
		t.Fatalf("EnsureSchemaV24(백필): %v", err)
	}
	if h := hashOf(t, r, invalidID); h != nil {
		t.Fatalf("백필 후 무효 행 content_hash = %q, want NULL", *h)
	}
	if h := hashOf(t, r, activeID); h == nil || *h != "backfill-active-hash" {
		t.Fatalf("백필 후 active 행 content_hash 유실")
	}
	var version string
	if err := r.pool.QueryRow(ctx,
		`SELECT value FROM meta WHERE key = 'schema_version'`).Scan(&version); err != nil {
		t.Fatalf("schema_version 조회: %v", err)
	}
	if version != "24" {
		t.Fatalf("schema_version = %q, want 24", version)
	}

	if _, err := r.pool.Exec(ctx,
		`UPDATE knowledge SET content_hash = 'backfill-relapse-hash' WHERE id = $1`, invalidID); err != nil {
		t.Fatalf("재오염: %v", err)
	}
	if err := r.EnsureSchemaV24(ctx); err != nil {
		t.Fatalf("EnsureSchemaV24(재실행 멱등): %v", err)
	}
	if err := r.pool.QueryRow(ctx,
		`SELECT value FROM meta WHERE key = 'schema_version'`).Scan(&version); err != nil {
		t.Fatalf("schema_version 재조회: %v", err)
	}
	if version != "24" {
		t.Fatalf("재실행 후 schema_version = %q, want 24(멱등)", version)
	}
}
