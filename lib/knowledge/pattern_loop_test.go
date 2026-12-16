package knowledge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/render"
)

func plOpen(t *testing.T, st *writeRealStore, task string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if code := RunState(context.Background(), st, []string{"open", "--task", task}, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("open exit=%d, want 0; out=%s", code, out.String())
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &m); err != nil {
		t.Fatalf("open 출력이 단일 JSON 아님: %q (%v)", out.String(), err)
	}
	return m
}

func plResolve(t *testing.T, st *writeRealStore, id int) {
	t.Helper()
	var out bytes.Buffer
	if code := RunState(context.Background(), st, []string{"resolve", "--id", fmt.Sprint(id)}, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("resolve exit=%d, want 0; out=%s", code, out.String())
	}
}

func plCount(t *testing.T, st *writeRealStore, sql string, args ...any) int {
	t.Helper()
	rows, err := st.Query(context.Background(), sql, args...)
	if err != nil || len(rows) == 0 {
		t.Fatalf("조회 실패 %s: %v", sql, err)
	}
	n, _ := render.CellToInt(rows[0][0])
	return n
}

func plScalar(t *testing.T, st *writeRealStore, sql string, args ...any) string {
	t.Helper()
	rows, err := st.Query(context.Background(), sql, args...)
	if err != nil || len(rows) == 0 {
		t.Fatalf("조회 실패 %s: %v", sql, err)
	}
	s, _ := rows[0][0].(string)
	return s
}

func plWrite(t *testing.T, st *writeRealStore, args []string, payload string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := RunWrite(context.Background(), st, args, strings.NewReader(payload), &out)
	return code, out.String()
}

func TestPatternLoopEndToEnd(t *testing.T) {
	st := t5ScratchStore(t)
	ctx := context.Background()
	for _, g := range db.SchemaGates() {
		if err := g.Ensure(ctx, st.Repo); err != nil {
			t.Fatalf("schema gate v%d: %v", g.Version, err)
		}
	}
	if _, err := st.pool.Exec(ctx,
		`INSERT INTO meta (key, value) VALUES ('task_repeat_min','3'),('state_echo_max','3')`); err != nil {
		t.Fatalf("임계값 meta 시딩: %v", err)
	}
	task := "릴리스 게이트 데모 확인"
	hash := db.WorkStateHash(db.NormalizeWorkTask(task))

	m1 := plOpen(t, st, task)
	id1, _ := render.CellToInt(fmt.Sprint(m1["id"]))
	plResolve(t, st, id1)
	m2 := plOpen(t, st, task)
	id2, _ := render.CellToInt(fmt.Sprint(m2["id"]))
	plResolve(t, st, id2)

	m3 := plOpen(t, st, task)
	if m3["instances"] != float64(3) {
		t.Fatalf("3차 open instances=%v, want 3 (out=%v)", m3["instances"], m3)
	}
	if procs, ok := m3["procedures"].([]any); !ok || len(procs) != 0 {
		t.Fatalf("3차 open procedures=%v, want 빈 배열", m3["procedures"])
	}
	stubN := plCount(t, st,
		`SELECT count(*) FROM knowledge WHERE status = 'pending' AND claim = 'procedure' AND payload->>'stub' = 'true' AND payload->>'task_hash' = $1`, hash)
	if stubN != 1 {
		t.Fatalf("stub 후보 적립=%d건, want 1", stubN)
	}
	stubID := plCount(t, st,
		`SELECT id FROM knowledge WHERE payload->>'stub' = 'true' AND payload->>'task_hash' = $1`, hash)

	m3b := plOpen(t, st, task)
	if m3b["status"] != "noop" {
		t.Fatalf("재오픈 status=%v, want noop", m3b["status"])
	}
	if n := plCount(t, st,
		`SELECT count(*) FROM knowledge WHERE payload->>'stub' = 'true' AND payload->>'task_hash' = $1`, hash); n != 1 {
		t.Fatalf("noop 재오픈 재적립=%d건, want 1(재발화 없음)", n)
	}

	procJSON := fmt.Sprintf(`{"topic":"릴리스 게이트 절차","summary":"릴리스 전 게이트 확인 절차","claim":"procedure","confidence":0.7,"task_hash":%q,"trigger":"릴리스 직전","steps":"게이트 확인 후 서명","guards":"서명 누락 주의"}`, hash)
	code, out := plWrite(t, st, []string{"knowledge", "--source", "pattern"}, procJSON+"\n")
	if code != 0 {
		t.Fatalf("절차 write exit=%d, want 0; out=%s", code, out)
	}
	procID := plCount(t, st, `SELECT id FROM knowledge WHERE topic = '릴리스 게이트 절차'`)
	if got := plScalar(t, st, `SELECT payload->>'task_hash' FROM knowledge WHERE id = $1`, procID); got != hash {
		t.Fatalf("절차 payload.task_hash=%q, want %q", got, hash)
	}
	for _, k := range []string{"trigger", "steps", "guards"} {
		if got := plScalar(t, st, fmt.Sprintf(`SELECT payload->>'%s' FROM knowledge WHERE id = $1`, k), procID); got == "" {
			t.Fatalf("절차 payload.%s 부재", k)
		}
	}
	if got := plScalar(t, st, `SELECT status FROM knowledge WHERE id = $1`, procID); got != "pending" {
		t.Fatalf("절차 초기 status=%q, want pending", got)
	}

	var aout bytes.Buffer
	if code := RunApprove(ctx, st, []string{"--id", fmt.Sprint(stubID)}, strings.NewReader(""), &aout); code != 3 {
		t.Fatalf("stub approve exit=%d, want 3; out=%s", code, aout.String())
	}
	if !strings.Contains(aout.String(), "stub_procedure") {
		t.Fatalf("stub approve 출력=%q, want stub_procedure", aout.String())
	}

	code, out = plWrite(t, st, []string{"knowledge", "--source", "pattern"},
		`{"topic":"계약 위반 절차","summary":"s","claim":"procedure","task_hash":"deadbeef"}`+"\n")
	if code != 3 {
		t.Fatalf("계약 미충족 write exit=%d, want 3; out=%s", code, out)
	}

	code, out = plWrite(t, st, []string{"knowledge", "--source", "manual"},
		`{"topic":"수동 절차","summary":"s","claim":"procedure","confidence":0.8}`+"\n")
	if code != 0 {
		t.Fatalf("타 소스 procedure write exit=%d, want 0(계약 완화); out=%s", code, out)
	}

	aout.Reset()
	if code := RunApprove(ctx, st, []string{"--id", fmt.Sprint(procID)}, strings.NewReader(""), &aout); code != 0 {
		t.Fatalf("절차 approve exit=%d, want 0; out=%s", code, aout.String())
	}
	if got := plScalar(t, st, `SELECT status FROM knowledge WHERE id = $1`, procID); got != "active" {
		t.Fatalf("승격 후 status=%q, want active", got)
	}

	id3, _ := render.CellToInt(fmt.Sprint(m3["id"]))
	plResolve(t, st, id3)
	m4 := plOpen(t, st, task)
	if m4["instances"] != float64(4) {
		t.Fatalf("4차 open instances=%v, want 4", m4["instances"])
	}
	procs, ok := m4["procedures"].([]any)
	if !ok || len(procs) != 1 {
		t.Fatalf("4차 open procedures=%v, want 1건 echo", m4["procedures"])
	}
	first, _ := procs[0].(map[string]any)
	if first["id"] != float64(procID) || first["topic"] != "릴리스 게이트 절차" {
		t.Fatalf("echo 절차=%v, want {id:%d, topic:절차}", procs[0], procID)
	}
	if n := plCount(t, st, `SELECT count(*) FROM recall_events WHERE knowledge_id = $1`, procID); n != 1 {
		t.Fatalf("recall_events=%d건, want 1", n)
	}

	m4b := plOpen(t, st, task)
	if m4b["status"] != "noop" {
		t.Fatalf("4차 재오픈 status=%v, want noop", m4b["status"])
	}
	if procs, ok := m4b["procedures"].([]any); !ok || len(procs) != 1 {
		t.Fatalf("재오픈 echo=%v, want 1건", m4b["procedures"])
	}
	if n := plCount(t, st, `SELECT count(*) FROM recall_events WHERE knowledge_id = $1`, procID); n != 1 {
		t.Fatalf("쿨다운 위반 recall_events=%d건, want 1", n)
	}

	var hout bytes.Buffer
	injectHotSeams(t)
	if code := RunHot(ctx, st, []string{}, strings.NewReader(""), &hout); code != 0 {
		t.Fatalf("hot exit=%d, want 0; out=%s", code, hout.String())
	}
	want := fmt.Sprintf(" procedure=#%d", procID)
	if !strings.Contains(hout.String(), want) {
		t.Fatalf("hot 스냅샷에 %q 부재: %s", want, hout.String())
	}

	if n := plCount(t, st,
		`SELECT count(*) FROM knowledge WHERE payload->>'stub' = 'true' AND payload->>'task_hash' = $1`, hash); n != 1 {
		t.Fatalf("최종 stub 후보=%d건, want 1(중복 적립 없음)", n)
	}
}
