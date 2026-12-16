package db_test

import (
	"context"
	"testing"

	"github.com/synuns/flint/internal/testengine"
	"github.com/synuns/flint/lib/db"
)

func v23PayloadRec(hash string) map[string]any {
	return map[string]any{
		"kind":         "knowledge",
		"topic":        "v23 데모 토픽 " + hash,
		"summary":      "합성 데모 요약",
		"tags":         ":a:",
		"confidence":   0.9,
		"content_hash": hash,
	}
}

func TestSchemaV23PayloadColumn(t *testing.T) {
	dsn := testengine.Scratch(t)
	ctx := context.Background()
	r, err := db.NewRepo(ctx, dsn)
	if err != nil {
		t.Fatalf("NewRepo: %v", err)
	}
	t.Cleanup(r.Close)
	if err := r.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	for _, g := range db.SchemaGates() {
		if g.Version > 22 {
			continue
		}
		if err := g.Ensure(ctx, r); err != nil {
			t.Fatalf("게이트 v%d(v22 사전 상태): %v", g.Version, err)
		}
	}

	ids, err := r.InsertBatch(ctx, []map[string]any{v23PayloadRec("v23-payload-pre")})
	if err != nil {
		t.Fatalf("pre-v23 InsertBatch: %v", err)
	}
	pre := ids[0]

	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer pool.Close()

	if err := r.EnsureSchemaV23(ctx); err != nil {
		t.Fatalf("EnsureSchemaV23: %v", err)
	}

	var n int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM information_schema.columns
		 WHERE table_name = 'knowledge' AND column_name = 'payload'`).Scan(&n); err != nil {
		t.Fatalf("columns 조회: %v", err)
	}
	if n != 1 {
		t.Fatalf("knowledge.payload 컬럼 부재 — v23 계약 위반")
	}
	var dataType, isNullable string
	if err := pool.QueryRow(ctx,
		`SELECT data_type, is_nullable FROM information_schema.columns
		 WHERE table_name = 'knowledge' AND column_name = 'payload'`).Scan(&dataType, &isNullable); err != nil {
		t.Fatalf("payload 정의 조회: %v", err)
	}
	if dataType != "jsonb" || isNullable != "NO" {
		t.Fatalf("payload 정의 = (%s,%s), want (jsonb,NO)", dataType, isNullable)
	}

	var payloadEq bool
	if err := pool.QueryRow(ctx,
		`SELECT payload = '{}'::jsonb FROM knowledge WHERE id = $1`, pre).Scan(&payloadEq); err != nil {
		t.Fatalf("기존 행 payload 조회: %v", err)
	}
	if !payloadEq {
		t.Fatal("기존 행 payload ≠ {} — 기본값 미적용")
	}

	ids2, err := r.InsertBatch(ctx, []map[string]any{v23PayloadRec("v23-payload-post")})
	if err != nil {
		t.Fatalf("post-v23 InsertBatch: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`SELECT payload = '{}'::jsonb FROM knowledge WHERE id = $1`, ids2[0]).Scan(&payloadEq); err != nil {
		t.Fatalf("신규 행 payload 조회: %v", err)
	}
	if !payloadEq {
		t.Fatal("미명시 신규 행 payload ≠ {} — 기본값 미적용")
	}

	if _, err := pool.Exec(ctx,
		`UPDATE knowledge SET payload = '{"task_hash":"demo-hash"}' WHERE id = $1`, ids2[0]); err != nil {
		t.Fatalf("payload 갱신: %v", err)
	}

	if err := r.EnsureSchemaV23(ctx); err != nil {
		t.Fatalf("재실행 EnsureSchemaV23(멱등): %v", err)
	}
	var version string
	var payloadHash string
	if err := pool.QueryRow(ctx,
		`SELECT value FROM meta WHERE key = 'schema_version'`).Scan(&version); err != nil {
		t.Fatalf("schema_version 조회: %v", err)
	}
	if version != "23" {
		t.Fatalf("schema_version = %q, want 23", version)
	}
	if err := pool.QueryRow(ctx,
		`SELECT payload->>'task_hash' FROM knowledge WHERE id = $1`, ids2[0]).Scan(&payloadHash); err != nil {
		t.Fatalf("멱등 재실행 후 payload 조회: %v", err)
	}
	if payloadHash != "demo-hash" {
		t.Fatalf("멱등 재실행 후 payload->>'task_hash' = %q, want demo-hash(기존값 보존)", payloadHash)
	}
}
