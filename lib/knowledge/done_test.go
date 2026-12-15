package knowledge

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/backup"
	"github.com/synuns/flint/lib/wire"
)

type doneFake struct {
	*fakeStore

	stubbed bool
	runs    int
	runsErr error

	gotAgent string

	updatedSessions  []int
	updatedSummaries []string

	usedReads []usedReadCall
}

type usedReadCall struct {
	ids     []int
	session string
	kind    string
}

func (d *doneFake) StaleSessionRuns(ctx context.Context, agent string) (int, error) {
	d.gotAgent = agent
	if d.runsErr != nil {
		return 0, d.runsErr
	}
	return d.runs, nil
}

func (d *doneFake) UpdateSessionSummary(ctx context.Context, id int, summary, tasks string) (int64, error) {
	d.updatedSessions = append(d.updatedSessions, id)
	d.updatedSummaries = append(d.updatedSummaries, summary)
	return 1, nil
}

func (d *doneFake) RecordKnowledgeReads(ctx context.Context, ids []int, session, kind string) error {
	d.usedReads = append(d.usedReads, usedReadCall{ids: ids, session: session, kind: kind})
	return nil
}

func mustDone(t *testing.T, st wire.Store, args []string) (string, int) {
	t.Helper()
	stubAutoBackup(t)
	var out bytes.Buffer
	code := RunDone(context.Background(), st, args, strings.NewReader(""), &out)
	return out.String(), code
}

func stubAutoBackup(t *testing.T) {
	t.Helper()
	prev := AutoBackupFn

	AutoBackupFn = func(ctx context.Context, st wire.Store) {}
	t.Cleanup(func() { AutoBackupFn = prev })
}

func TestDoneTriggersAutoBackupHook(t *testing.T) {
	for _, runs := range []int{0, 3} {
		f := &fakeStore{}
		d := &doneFake{fakeStore: f, stubbed: true, runs: runs}
		called := 0
		prev := AutoBackupFn
		AutoBackupFn = func(ctx context.Context, st wire.Store) { called++ }
		t.Cleanup(func() { AutoBackupFn = prev })
		var out bytes.Buffer
		code := RunDone(context.Background(), d,
			[]string{"--session", "claude"}, strings.NewReader(""), &out)
		if code != 0 {
			t.Fatalf("runs=%d exit=%d, want 0; out=%s", runs, code, out.String())
		}
		if called != 1 {
			t.Fatalf("runs=%d 자동 백업 훅 %d회, want 1", runs, called)
		}
	}
}

func TestDoneStaleBoundary(t *testing.T) {
	cases := []struct {
		runs   int
		status string
	}{
		{2, "ok"},
		{3, "stale"},
	}
	for _, c := range cases {
		f := &fakeStore{}
		d := &doneFake{fakeStore: f, stubbed: true, runs: c.runs}
		out, code := mustDone(t, d, []string{"--session", "claude"})
		if code != 0 {
			t.Fatalf("runs=%d exit=%d, want 0(종료 불가 원칙); out=%s", c.runs, code, out)
		}
		m := decode(t, out)
		if m["status"] != c.status {
			t.Fatalf("runs=%d status=%v, want %s; out=%s", c.runs, m["status"], c.status, out)
		}
		if c.status == "stale" {
			if m["runs"] != float64(c.runs) {
				t.Fatalf("runs=%v, want %d", m["runs"], c.runs)
			}
			w, _ := m["warning"].(string)
			if !strings.Contains(w, "3 consecutive sessions unrecorded") {
				t.Fatalf("warning=%q, want 3 consecutive sessions unrecorded", w)
			}
		}
		if d.gotAgent != "claude" {
			t.Fatalf("집계 agent=%q, want claude", d.gotAgent)
		}
	}
}

func TestDoneUsesMetaThreshold(t *testing.T) {
	cases := []struct {
		meta   string
		runs   int
		status string
	}{
		{"5", 3, "ok"},
		{"2", 2, "stale"},
	}
	for _, c := range cases {
		f := &fakeStore{}
		f.queryFn = func(sql string, args []any) ([][]any, error) {
			if strings.Contains(sql, "FROM meta") {
				return [][]any{{"stale_sessions", c.meta}}, nil
			}
			return nil, nil
		}
		d := &doneFake{fakeStore: f, stubbed: true, runs: c.runs}
		out, code := mustDone(t, d, []string{"--session", "claude"})
		if code != 0 {
			t.Fatalf("meta=%s exit=%d, want 0; out=%s", c.meta, code, out)
		}
		if m := decode(t, out); m["status"] != c.status {
			t.Fatalf("meta=%s runs=%d status=%v, want %s", c.meta, c.runs, m["status"], c.status)
		}
	}
}

func TestDoneErrorStillExit0(t *testing.T) {
	f := &fakeStore{queryErr: errors.New("meta blew up")}
	d := &doneFake{fakeStore: f, stubbed: true, runsErr: errors.New("stale blew up")}
	out, code := mustDone(t, d, []string{"--session", "claude"})
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	decode(t, out)
}

func TestDoneStoreWithoutStaleImpl(t *testing.T) {
	f := &fakeStore{}
	out, code := mustDone(t, f, []string{"--session", "claude"})
	if code != 0 {
		t.Fatalf("exit=%d, want 0", code)
	}
	if m := decode(t, out); m["status"] != "ok" {
		t.Fatalf("status=%v, want ok", m["status"])
	}
}

func TestDoneAgentLookupBySessionID(t *testing.T) {
	f := &fakeStore{}
	f.queryFn = func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM sessions") {
			return [][]any{{"claude"}}, nil
		}
		return nil, nil
	}
	d := &doneFake{fakeStore: f, stubbed: true, runs: 3}
	out, code := mustDone(t, d, []string{"--session", "7"})
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	if d.gotAgent != "claude" {
		t.Fatalf("agent=%q, want claude(sessions 조회 결과)", d.gotAgent)
	}
	if m := decode(t, out); m["status"] != "stale" {
		t.Fatalf("status=%v, want stale", m["status"])
	}
}

func TestDoneSessionRecord(t *testing.T) {
	d := &DoneResult{Agent: "claude", Unrecorded: 2}
	rec := d.SessionRecord()
	if rec["kind"] != "session" || rec["agent"] != "claude" {
		t.Fatalf("kind/agent=%v/%v, want session/claude", rec["kind"], rec["agent"])
	}
	if rec["summary"] != "session end (unrecorded 2)" {
		t.Fatalf("summary=%v, want session end (unrecorded 2)", rec["summary"])
	}
	if rec["tasks"] != "[]" {
		t.Fatalf("tasks=%v, want []", rec["tasks"])
	}
}

func TestDoneWritesSession(t *testing.T) {
	f := &fakeStore{}
	d := &doneFake{fakeStore: f, stubbed: true, runs: 1}
	out, code := mustDone(t, d, []string{"--session", "claude"})
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	if m := decode(t, out); m["status"] != "ok" {
		t.Fatalf("status=%v, want ok(출력 불변)", m["status"])
	}

	sessions, knowledge := 0, 0
	for _, rec := range f.inserted {
		if rec["kind"] == "session" {
			sessions++
		} else if rec["kind"] == "knowledge" {
			knowledge++
		}
	}
	if sessions != 1 {
		t.Fatalf("세션 레코드 삽입 %d건, want 1; inserted=%v", sessions, f.inserted)
	}
	if knowledge > 1 {
		t.Fatalf("지식 적립 %d건, want ≤1(빈도 상한)", knowledge)
	}
	if got := f.inserted[0]["summary"]; got != "session end (unrecorded 1)" {
		t.Fatalf("삽입 summary=%v, want session end (unrecorded 1)", got)
	}
	if got := f.inserted[0]["agent"]; got != "claude" {
		t.Fatalf("삽입 agent=%v, want claude", got)
	}
}

func TestDoneStaleWarningReachable(t *testing.T) {
	sessions := []string{
		"3f2a1c9e-6b7d-4c8e-9f0a-1b2c3d4e5f67",
		"8e1d0b7a-4c2f-4a9b-b3c5-7d6e5f4a3b21",
		"c5b9a2d4-7e3f-4d1a-8f2b-9a1b2c3d4e5f",
	}
	f := &fakeStore{}
	d := &doneFake{fakeStore: f, stubbed: true}

	for i, sid := range sessions {
		d.runs = i
		d.gotAgent = ""
		out, code := mustDone(t, d, []string{"--session", sid})
		if code != 0 {
			t.Fatalf("%d세션 exit=%d, want 0; out=%s", i+1, code, out)
		}
		if d.gotAgent != "claude" {
			t.Fatalf("%d세션 집계 agent=%q, want claude(세션 UUID가 새면 누적 불가)", i+1, d.gotAgent)
		}
		if m := decode(t, out); m["status"] != "ok" {
			t.Fatalf("%d세션 status=%v, want ok(임계값 직전); out=%s", i+1, m["status"], out)
		}
	}

	uuid4 := "d1c2b3a4-9f8e-4d7c-b6a5-4e3f2d1c0b9a"
	d.runs = 3
	out, code := mustDone(t, d, []string{"--session", uuid4})
	if code != 0 {
		t.Fatalf("4번째 exit=%d, want 0(경고여도 종료); out=%s", code, out)
	}
	if d.gotAgent != "claude" {
		t.Fatalf("4번째 집계 agent=%q, want claude", d.gotAgent)
	}
	m := decode(t, out)
	if m["status"] != "stale" || m["runs"] != float64(3) {
		t.Fatalf("4번째 출력=%v, want stale/3(경고 실제 발화)", m)
	}

	for i, rec := range f.inserted {
		if rec["kind"] == "session" && rec["agent"] != "claude" {
			t.Fatalf("삽입 %d건째 agent=%v, want claude", i, rec["agent"])
		}
	}
}

func TestAgentForSessionUUIDMapsClaude(t *testing.T) {
	f := &fakeStore{}
	d := &doneFake{fakeStore: f, stubbed: true}
	for _, sid := range []string{
		"3f2a1c9e-6b7d-4c8e-9f0a-1b2c3d4e5f67",
		"D1C2B3A4-9F8E-4D7C-B6A5-4E3F2D1C0B9A",
	} {
		if got := agentForSession(context.Background(), d, sid); got != "claude" {
			t.Fatalf("UUID %s agent=%q, want claude", sid, got)
		}
	}
}

func TestAgentForSessionNonUUIDStaysOwn(t *testing.T) {
	f := &fakeStore{}
	d := &doneFake{fakeStore: f, stubbed: true}
	for _, sid := range []string{
		"e2e-backup-probe",
		"codex-xyz",
		"done-seam-probe",
		"42",
	} {
		if got := agentForSession(context.Background(), d, sid); got != sid {
			t.Fatalf("비-UUID %q agent=%q, want 원본 문자열(고립 행)", sid, got)
		}
	}
}

func TestDoneUpdatesExistingSession(t *testing.T) {
	f := &fakeStore{}
	f.queryFn = func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM sessions") && strings.Contains(sql, "LIMIT 1") {
			return [][]any{{int64(7), "세션 종료(미기록 0)"}}, nil
		}
		return nil, nil
	}
	for i := 0; i < 2; i++ {
		d := &doneFake{fakeStore: f, stubbed: true, runs: i + 1}
		out, code := mustDone(t, d, []string{"--session", "claude"})
		if code != 0 {
			t.Fatalf("%d회차 exit=%d, want 0; out=%s", i+1, code, out)
		}
		decode(t, out)

		if len(d.updatedSessions) != 1 || d.updatedSessions[0] != 7 {
			t.Fatalf("%d회차 UPDATE sessions 미실행(위임 캡처=%v)", i+1, d.updatedSessions)
		}
	}

	for _, rec := range f.inserted {
		if rec["kind"] == "session" {
			t.Fatalf("갱신 경로에서 세션 INSERT 발생(중복 행 금지 위반): %v", rec)
		}
	}
}

func stubBackupKeyFns(t *testing.T, keyPath string, keyErr error) {
	t.Helper()
	prevPath := BackupKeyPathFn
	prevEnsure := ensureKeyFn
	BackupKeyPathFn = func() string { return keyPath }
	ensureKeyFn = func(string) (*backup.Key, error) { return nil, keyErr }
	t.Cleanup(func() {
		BackupKeyPathFn = prevPath
		ensureKeyFn = prevEnsure
	})
}

func TestLazyDumpFileMkdirErrCarriesRootCause(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "notadir")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("블록 파일 생성: %v", err)
	}
	lf := &lazyDumpFile{dir: filepath.Join(blocker, "sub")}
	_, werr := lf.Write([]byte("dump"))
	if werr == nil {
		t.Fatal("Write err=nil, want mkdir 실패 근원 에러")
	}
	if !strings.Contains(werr.Error(), "mkdir") || !strings.Contains(werr.Error(), blocker) {
		t.Fatalf("Write err=%v, want mkdir+근원 경로 포함", werr)
	}
	cerr := lf.close()
	if cerr == nil || !strings.Contains(cerr.Error(), "mkdir") {
		t.Fatalf("close err=%v, want 동일 근원 포함", cerr)
	}
}

func TestLazyDumpFileKeyLoadErrCarriesRootCause(t *testing.T) {
	root := errors.New("age key unreadable")
	stubBackupKeyFns(t, "/nonexistent/flint.key", root)
	lf := &lazyDumpFile{dir: t.TempDir(), encrypt: true}
	_, werr := lf.Write([]byte("dump"))
	if werr == nil || !strings.Contains(werr.Error(), root.Error()) {
		t.Fatalf("Write err=%v, want 키 로드 근원 에러 포함", werr)
	}
	if _, werr2 := lf.Write([]byte("more")); werr2 == nil || !strings.Contains(werr2.Error(), root.Error()) {
		t.Fatalf("재시도 Write err=%v, want 동일 근원 유지", werr2)
	}
	cerr := lf.close()
	if cerr == nil || !strings.Contains(cerr.Error(), root.Error()) {
		t.Fatalf("close err=%v, want 동일 근원 포함", cerr)
	}
}

func TestLazyDumpFileCreateErrCarriesRootCause(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root는 권한 거부 미발생")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	lf := &lazyDumpFile{dir: dir}
	_, werr := lf.Write([]byte("dump"))
	if werr == nil {
		t.Fatal("Write err=nil, want 파일 생성 실패 근원 에러")
	}
	if !strings.Contains(werr.Error(), "create dump file") || !strings.Contains(werr.Error(), dir) {
		t.Fatalf("Write err=%v, want create dump file+경로 포함", werr)
	}
	if !strings.Contains(werr.Error(), "permission denied") {
		t.Errorf("Write err=%v, want 근원 os 에러 문자열 포함", werr)
	}
}

func TestDoneAutoBackupNoExtraPool(t *testing.T) {
	t.Setenv("FLINT_BACKUP_DIR", t.TempDir())
	t.Setenv("FLINT_DSN", "postgresql://flint@127.0.0.1:1/flint?sslmode=disable&connect_timeout=1")
	f := &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM meta") {

			return [][]any{{time.Now().UTC().Format(time.RFC3339)}}, nil
		}
		return nil, nil
	}}
	maybeAutoBackup(context.Background(), f)
	metaSeen := false
	for _, q := range f.queries {
		if strings.Contains(q, "FROM meta") {
			metaSeen = true
		}
	}
	if !metaSeen {
		t.Fatalf("meta 조회가 주입 st를 경유하지 않음(queries=%d) — 자체 풀 경로 잔존 의심", len(f.queries))
	}
}

func TestDoneSessionEndSeams(t *testing.T) {
	t.Run("test_summary_sanitized_on_write", func(t *testing.T) {
		dirty := "<analysis>h</analysis>ok " + "/Use" + "rs/demo/a.yml a@example.com"

		f := &fakeStore{}
		writeSessionRecord(context.Background(), f, map[string]any{
			"kind": "session", "agent": "claude", "summary": dirty, "tasks": "[]",
		})
		if len(f.inserted) != 1 {
			t.Fatalf("세션 INSERT %d건, want 1", len(f.inserted))
		}
		if got := f.inserted[0]["summary"]; got != "ok [home]/a.yml [email]" {
			t.Fatalf("INSERT summary=%q, want 정화본", got)
		}

		fu := &fakeStore{}
		fu.queryFn = func(sql string, args []any) ([][]any, error) {
			if strings.Contains(sql, "FROM sessions") && strings.Contains(sql, "LIMIT 1") {
				return [][]any{{int64(7)}}, nil
			}
			return nil, nil
		}
		du := &doneFake{fakeStore: fu}
		writeSessionRecord(context.Background(), du, map[string]any{
			"kind": "session", "agent": "claude", "summary": dirty, "tasks": "[]",
		})
		if len(du.updatedSummaries) != 1 {
			t.Fatalf("UPDATE 요약 캡처 %d건, want 1", len(du.updatedSummaries))
		}
		if got := du.updatedSummaries[0]; got != "ok [home]/a.yml [email]" {
			t.Fatalf("UPDATE summary=%q, want 정화본", got)
		}
	})

	t.Run("test_used_ids_recorded", func(t *testing.T) {
		if got := parseUsedIDs(map[string]any{"used_knowledge": []any{float64(12), float64(34)}}); len(got) != 2 || got[0] != 12 || got[1] != 34 {
			t.Fatalf("parseUsedIDs=%v, want [12 34]", got)
		}
		if got := parseUsedIDs(map[string]any{"used_knowledge": []any{float64(12), "x", float64(34)}}); len(got) != 2 || got[0] != 12 || got[1] != 34 {
			t.Fatalf("parseUsedIDs 혼입=%v, want [12 34](문자열 스킵)", got)
		}
		if got := parseUsedIDs(map[string]any{"used_knowledge": []any{float64(12), float64(-3), float64(0), float64(2.5), float64(34)}}); len(got) != 2 || got[0] != 12 || got[1] != 34 {
			t.Fatalf("parseUsedIDs 비정수·비양수=%v, want [12 34]", got)
		}

		f := &fakeStore{}
		d := &doneFake{fakeStore: f, stubbed: true}
		stubAutoBackup(t)
		var out bytes.Buffer
		code := RunDone(context.Background(), d, []string{"--session", "claude"},
			strings.NewReader(`{"compact_summary":"s","used_knowledge":[12,34]}`), &out)
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out.String())
		}
		if len(d.usedReads) != 1 {
			t.Fatalf("knowledge_reads 기록 %d건, want 1", len(d.usedReads))
		}
		hit := d.usedReads[0]
		if len(hit.ids) != 2 || hit.ids[0] != 12 || hit.ids[1] != 34 {
			t.Fatalf("기록 ids=%v, want [12 34]", hit.ids)
		}
		if hit.session != "claude" {
			t.Fatalf("기록 session=%q, want claude", hit.session)
		}
		if hit.kind != "used" {
			t.Fatalf("기록 kind=%q, want used", hit.kind)
		}
	})

	t.Run("test_missing_field_no_rows", func(t *testing.T) {
		if got := parseUsedIDs(map[string]any{}); len(got) != 0 {
			t.Fatalf("parseUsedIDs(빈 payload)=%v, want 빈", got)
		}
		if got := parseUsedIDs(map[string]any{"used_knowledge": []any{}}); len(got) != 0 {
			t.Fatalf("parseUsedIDs(빈 배열)=%v, want 빈", got)
		}

		f := &fakeStore{}
		d := &doneFake{fakeStore: f, stubbed: true}
		stubAutoBackup(t)
		var out bytes.Buffer
		code := RunDone(context.Background(), d, []string{"--session", "claude"},
			strings.NewReader(`{"compact_summary":"s"}`), &out)
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out.String())
		}
		if len(d.usedReads) != 0 {
			t.Fatalf("필드 없는데 knowledge_reads 기록 발생: %+v", d.usedReads)
		}
	})
}
