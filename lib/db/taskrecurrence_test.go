package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/synuns/flint/internal/testengine"
	"github.com/synuns/flint/lib/db"
)

func taskRecSetup(t *testing.T) (*db.Repo, string) {
	t.Helper()
	scratchDSN := testengine.Scratch(t)
	ctx := context.Background()
	r, err := db.NewRepo(ctx, scratchDSN)
	if err != nil {
		t.Fatalf("NewRepo: %v", err)
	}
	t.Cleanup(r.Close)
	if err := r.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	for _, g := range db.SchemaGates() {
		if err := g.Ensure(ctx, r); err != nil {
			t.Fatalf("schema gate v%d: %v", g.Version, err)
		}
	}
	return r, scratchDSN
}

func taskRecCount(t *testing.T, scratchDSN, sql string, args ...any) int {
	t.Helper()
	pool, err := db.Connect(context.Background(), scratchDSN)
	if err != nil {
		t.Fatalf("connect scratch: %v", err)
	}
	defer pool.Close()
	var n int
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("query %q: %v", sql, err)
	}
	return n
}

func TestTaskRecurrenceQueries(t *testing.T) {
	r, _ := taskRecSetup(t)
	ctx := context.Background()
	task := "릴리스 게이트 확인 demo"
	h := db.WorkStateHash(db.NormalizeWorkTask(task))

	for i := 0; i < 3; i++ {
		id, _, err := r.OpenWorkState(ctx, map[string]any{
			"task": task, "session_label": fmt.Sprintf("demo-session-%d", i)})
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		if err := r.ResolveWorkState(ctx, id, 0); err != nil {
			t.Fatalf("resolve %d: %v", i, err)
		}
	}
	if n, err := r.TaskInstanceCount(ctx, h); err != nil || n != 3 {
		t.Fatalf("TaskInstanceCount = (%d, %v), want (3, nil)", n, err)
	}
	if n, _ := r.TaskInstanceCount(ctx, db.WorkStateHash("전혀 다른 합성 과업")); n != 0 {
		t.Fatalf("미매치 해시 인스턴스 수 = %d, want 0", n)
	}

	openID, _, err := r.OpenWorkState(ctx, map[string]any{"task": task, "session_label": "demo-session-latest"})
	if err != nil {
		t.Fatalf("최신 open: %v", err)
	}
	got, err := r.LatestOpenTaskHash(ctx, "")
	if err != nil || got != h {
		t.Fatalf("LatestOpenTaskHash(전체) = (%q, %v), want (%q, nil)", got, err, h)
	}
	got, err = r.LatestOpenTaskHash(ctx, "demo-session-latest")
	if err != nil || got != h {
		t.Fatalf("LatestOpenTaskHash(세션) = (%q, %v), want (%q, nil)", got, err, h)
	}
	got, err = r.LatestOpenTaskHash(ctx, "demo-session-없는세션")
	if err != nil || got != "" {
		t.Fatalf("LatestOpenTaskHash(미매치) = (%q, %v), want (빈 문자열, nil)", got, err)
	}
	if err := r.ResolveWorkState(ctx, openID, 0); err != nil {
		t.Fatalf("정리 resolve: %v", err)
	}
}

func TestProcedureMatchingAndRecall(t *testing.T) {
	r, scratch := taskRecSetup(t)
	ctx := context.Background()
	task := "절차 매칭 합성 데모"
	h := db.WorkStateHash(db.NormalizeWorkTask(task))
	uniq := time.Now().UnixNano()

	seed := []map[string]any{
		{"kind": "knowledge", "topic": "자주 회상된 절차 demo", "summary": "합성",
			"tags": ":demo:", "confidence": 0.9, "content_hash": fmt.Sprintf("demo-recall-%d", uniq),
			"status": "active", "claim": "procedure",
			"payload": map[string]any{"task_hash": h}},
		{"kind": "knowledge", "topic": "덜 회상된 절차 demo", "summary": "합성",
			"tags": ":demo:", "confidence": 0.9, "content_hash": fmt.Sprintf("demo-cold-%d", uniq),
			"status": "active", "claim": "procedure",
			"payload": map[string]any{"task_hash": h}},
		{"kind": "knowledge", "topic": "대기 절차 demo", "summary": "합성",
			"tags": ":demo:", "confidence": 0.9, "content_hash": fmt.Sprintf("demo-pending-%d", uniq),
			"status": "pending", "claim": "procedure",
			"payload": map[string]any{"task_hash": h}},
		{"kind": "knowledge", "topic": "무효 절차 demo", "summary": "합성",
			"tags": ":demo:", "confidence": 0.9, "content_hash": fmt.Sprintf("demo-invalid-%d", uniq),
			"status": "active", "claim": "procedure", "invalid_at": time.Now(),
			"payload": map[string]any{"task_hash": h}},
		{"kind": "knowledge", "topic": "stub 후보 demo", "summary": "합성",
			"tags": ":demo:", "confidence": 0.9, "content_hash": fmt.Sprintf("demo-stub-%d", uniq),
			"status": "active", "claim": "procedure",
			"payload": map[string]any{"task_hash": h, "stub": true}},
		{"kind": "knowledge", "topic": "다른 과업 절차 demo", "summary": "합성",
			"tags": ":demo:", "confidence": 0.9, "content_hash": fmt.Sprintf("demo-other-%d", uniq),
			"status": "active", "claim": "procedure",
			"payload": map[string]any{"task_hash": db.WorkStateHash("다른 합성 과업")}},
		{"kind": "knowledge", "topic": "사건 행 demo", "summary": "합성",
			"tags": ":demo:", "confidence": 0.9, "content_hash": fmt.Sprintf("demo-event-%d", uniq),
			"status": "active", "claim": "event",
			"payload": map[string]any{"task_hash": h}},
	}
	t.Cleanup(func() {
		realExec(t, scratch, fmt.Sprintf(`DELETE FROM knowledge WHERE content_hash LIKE 'demo-%%-%d'`, uniq))
	})
	ids, err := r.InsertBatch(ctx, seed)
	if err != nil {
		t.Fatalf("시딩: %v", err)
	}
	hotID, coldID, pendingID := ids[0], ids[1], ids[2]
	realExec(t, scratch, fmt.Sprintf(
		`INSERT INTO recall_events (knowledge_id) SELECT %d FROM generate_series(1,2)`, hotID))

	got, err := r.ProceduresForTask(ctx, h, 10)
	if err != nil {
		t.Fatalf("ProceduresForTask: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("매칭 수 = %d, want 2(pending·invalid·stub·다른해시·event 제외)", len(got))
	}
	if got[0].ID != hotID || got[1].ID != coldID {
		t.Fatalf("정렬 = [%d %d], want 회상 많은[%d] 먼저·동률 id DESC", got[0].ID, got[1].ID, hotID)
	}
	if got[0].Topic != "자주 회상된 절차 demo" {
		t.Fatalf("topic 미반환: %+v", got[0])
	}
	if limited, _ := r.ProceduresForTask(ctx, h, 1); len(limited) != 1 || limited[0].ID != hotID {
		t.Fatalf("LIMIT 1 결과 = %+v, want [%d]", limited, hotID)
	}
	if none, _ := r.ProceduresForTask(ctx, db.WorkStateHash("미매치 과업"), 3); len(none) != 0 {
		t.Fatalf("미매치 결과 = %+v, want 빈", none)
	}

	base := taskRecCount(t, scratch, `SELECT count(*) FROM recall_events WHERE knowledge_id = ANY($1)`, []int{hotID, coldID})
	if err := r.MarkProceduresRecalled(ctx, []int{hotID, coldID, pendingID}); err != nil {
		t.Fatalf("MarkProceduresRecalled: %v", err)
	}
	after := taskRecCount(t, scratch, `SELECT count(*) FROM recall_events WHERE knowledge_id = ANY($1)`, []int{hotID, coldID})
	if after != base+1 {
		t.Fatalf("적립 후 recall_events = %d, want %d(hotID는 시딩 직후 24h 내라 쿨다운 skip·coldID만 적립·pending 제외)", after, base+1)
	}
	if err := r.MarkProceduresRecalled(ctx, []int{hotID, coldID}); err != nil {
		t.Fatalf("재호출: %v", err)
	}
	if again := taskRecCount(t, scratch, `SELECT count(*) FROM recall_events WHERE knowledge_id = ANY($1)`, []int{hotID, coldID}); again != after {
		t.Fatalf("24h 쿨다운 위반: %d -> %d", after, again)
	}

	stale := coldID
	realExec(t, scratch, fmt.Sprintf(
		`DELETE FROM recall_events WHERE knowledge_id = %d`, stale))
	realExec(t, scratch, fmt.Sprintf(
		`INSERT INTO recall_events (knowledge_id, recalled_at) VALUES (%d, now() - interval '25 hours')`, stale))
	if err := r.MarkProceduresRecalled(ctx, []int{stale}); err != nil {
		t.Fatalf("쿨다운 경과 호출: %v", err)
	}
	if n := taskRecCount(t, scratch,
		`SELECT count(*) FROM recall_events WHERE knowledge_id = $1 AND recalled_at >= now() - interval '24 hours'`, stale); n != 1 {
		t.Fatalf("24h 경과 후 적립 = %d, want 1", n)
	}
	if err := r.MarkProceduresRecalled(ctx, nil); err != nil {
		t.Fatalf("빈 ids 호출: %v", err)
	}
}
