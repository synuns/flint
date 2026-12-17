package knowledge

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/store"
)

func synthRecurrenceRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	exec.Command("git", "init", dir).Run()
	commit := func(msg, dt string) {
		c := exec.Command("git", "-C", dir, "commit", "--allow-empty", "-m", msg, "--date", dt)
		c.Env = append(os.Environ(),
			"GIT_AUTHOR_DATE="+dt, "GIT_COMMITTER_DATE="+dt,
			"GIT_AUTHOR_NAME=demo", "GIT_AUTHOR_EMAIL=demo@example.com",
			"GIT_COMMITTER_NAME=demo", "GIT_COMMITTER_EMAIL=demo@example.com")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %s", msg, out)
		}
	}
	commit("fix: demo parser off-by-one add test", "2026-11-01T10:00:00")
	commit("feat: demo unrelated", "2026-11-05T10:00:00")
	commit("fix: demo parser off-by-one add test", "2026-12-10T10:00:00")
	return dir
}

func newTestStore(t *testing.T) *fakeStore {
	t.Helper()
	return &fakeStore{rows: [][]any{
		{int64(7), "retrospect:git:1111111", time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC),
			"fix demo parser off-by-one add test", "fix demo parser off-by-one add test 합성 데모 회귀 본문"},
		{int64(8), "retrospect:git:2222222", time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC),
			"demo unrelated deploy topic", "demo unrelated deploy topic 합성 데모 회고 본문"},
		{int64(9), "retrospect:git:3333333", time.Now().UTC().Add(-10 * 24 * time.Hour),
			"demo unrelated cache topic", "demo unrelated cache topic 합성 데모 회고 본문"},
	}}
}

func TestRecurrenceQuietRepoBlocked(t *testing.T) {
	dir := t.TempDir()
	exec.Command("git", "init", dir).Run()
	c := exec.Command("git", "-C", dir, "commit", "--allow-empty", "-m", "fix: demo parser off-by-one add test",
		"--date", time.Now().Add(-45*24*time.Hour).Format(time.RFC3339))
	c.Env = append(os.Environ(),
		"GIT_AUTHOR_DATE="+time.Now().Add(-45*24*time.Hour).Format(time.RFC3339),
		"GIT_COMMITTER_DATE="+time.Now().Add(-45*24*time.Hour).Format(time.RFC3339),
		"GIT_AUTHOR_NAME=demo", "GIT_AUTHOR_EMAIL=demo@example.com",
		"GIT_COMMITTER_NAME=demo", "GIT_COMMITTER_EMAIL=demo@example.com")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("commit 실패: %s", out)
	}
	f := &fakeStore{rows: [][]any{{
		int64(11), "retrospect:git:4444444", time.Now().UTC().Add(-40 * 24 * time.Hour),
		"fix demo parser off-by-one add test", "fix demo parser off-by-one add test 합성 데모 회귀 본문",
	}}}
	var b bytes.Buffer
	if code := runRecurrence(context.Background(), f, []string{dir}, store.DefaultThresholds(), &b); code != 0 {
		t.Fatalf("code %d out %s", code, b.String())
	}
	verdicts := recurrenceVerdicts(t, b.String())
	if verdicts["blocked"] == nil {
		t.Fatalf("정적 저장소 40일 lesson은 blocked여야 함: %s", b.String())
	}
}

func recurrenceVerdicts(t *testing.T, out string) map[string]map[string]any {
	t.Helper()
	verdicts := map[string]map[string]any{}
	for _, ln := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(ln), &m); err != nil {
			t.Fatalf("JSONL 파싱 실패: %q: %v", ln, err)
		}
		if v, ok := m["verdict"].(string); ok {
			verdicts[v] = m
		}
	}
	return verdicts
}

func TestRecurrenceVerdicts(t *testing.T) {
	dir := synthRecurrenceRepo(t)
	var b bytes.Buffer
	if code := runRecurrence(context.Background(), newTestStore(t), []string{dir}, store.DefaultThresholds(), &b); code != 0 || !strings.Contains(b.String(), "\"verdict\"") {
		t.Fatalf("code %d out %s", code, b.String())
	}
	verdicts := recurrenceVerdicts(t, b.String())
	rec := verdicts["recurred"]
	if rec == nil || rec["after_n"] != float64(1) || rec["before_n"] != float64(1) {
		t.Fatalf("recurred 판정 불일치: %s", b.String())
	}
	if verdicts["blocked"] == nil {
		t.Fatalf("blocked 판정 부재: %s", b.String())
	}
	if verdicts["insufficient"] == nil {
		t.Fatalf("insufficient 판정 부재: %s", b.String())
	}
}

func TestRecurrenceReadonly(t *testing.T) {
	dir := synthRecurrenceRepo(t)
	f := newTestStore(t)
	var b bytes.Buffer
	if code := runRecurrence(context.Background(), f, []string{dir}, store.DefaultThresholds(), &b); code != 0 {
		t.Fatalf("code %d out %s", code, b.String())
	}
	if len(f.inserted) != 0 || len(f.commits) != 0 {
		t.Fatalf("읽기 전용 위반: inserted=%d commits=%d", len(f.inserted), len(f.commits))
	}
	for _, q := range f.queries {
		trimmed := strings.TrimSpace(q)
		if !strings.HasPrefix(trimmed, "SELECT") && !strings.HasPrefix(trimmed, "INSERT INTO meta (key, value) VALUES ($1, $2)") {
			t.Fatalf("비SELECT 질의(카운터 제외): %s", q)
		}
	}
	t.Run("NoInsertsBeyondDailyCounters", func(t *testing.T) {
		dir := synthRecurrenceRepo(t)
		f := newTestStore(t)
		var b bytes.Buffer
		if code := runRecurrence(context.Background(), f, []string{dir}, store.DefaultThresholds(), &b); code != 0 {
			t.Fatalf("code %d out %s", code, b.String())
		}
		for _, qc := range f.queryLog {
			trimmed := strings.TrimSpace(qc.SQL)
			if !strings.HasPrefix(trimmed, "INSERT") {
				continue
			}
			key := ""
			if len(qc.Args) > 0 {
				key, _ = qc.Args[0].(string)
			}
			if !strings.HasPrefix(trimmed, "INSERT INTO meta") || !strings.HasPrefix(key, "daily:") {
				t.Fatalf("카운터 외 INSERT 관측: %s args %v", trimmed, qc.Args)
			}
		}
	})
}

func TestRecurrenceGitFailSkips(t *testing.T) {
	var b bytes.Buffer
	code := runRecurrence(context.Background(), newTestStore(t), []string{t.TempDir()}, store.DefaultThresholds(), &b)
	if code != 0 {
		t.Fatalf("code %d out %s", code, b.String())
	}
	if strings.Contains(b.String(), "\"reason\"") {
		t.Fatalf("git 실패가 에러로 노출됨: %s", b.String())
	}
	verdicts := recurrenceVerdicts(t, b.String())
	if len(verdicts) != 1 {
		t.Fatalf("판정 종류 = %d, want 1(insufficient): %s", len(verdicts), b.String())
	}
	if verdicts["insufficient"] == nil {
		t.Fatalf("커밋 미관측은 insufficient여야 함: %s", b.String())
	}
}

func TestParseRetrospectRecurrenceFlag(t *testing.T) {
	ra, ok, bad := parseRetrospectArgs([]string{"--recurrence"})
	if !ok || bad != "" || !ra.recurrence {
		t.Fatalf("ra=%+v ok=%v bad=%q", ra, ok, bad)
	}
}

func synthOneCommitRepo(t *testing.T, msg, dt string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	exec.Command("git", "init", dir).Run()
	c := exec.Command("git", "-C", dir, "commit", "--allow-empty", "-m", msg, "--date", dt)
	c.Env = append(os.Environ(),
		"GIT_AUTHOR_DATE="+dt, "GIT_COMMITTER_DATE="+dt,
		"GIT_AUTHOR_NAME=demo", "GIT_AUTHOR_EMAIL=demo@example.com",
		"GIT_COMMITTER_NAME=demo", "GIT_COMMITTER_EMAIL=demo@example.com")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%s: %s", msg, out)
	}
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--short=7", "HEAD").Output()
	if err != nil {
		t.Fatalf("rev-parse: %v", err)
	}
	hash := strings.TrimSpace(string(out))
	if len(hash) > 7 {
		hash = hash[:7]
	}
	return dir, hash
}

func TestRecurrenceSameDayOwnCommitNotRecurred(t *testing.T) {
	today := time.Now().UTC().Format("2006-01-02")
	dir, hash := synthOneCommitRepo(t, "fix: demo parser off-by-one add test", today+"T12:00:00Z")
	f := &fakeStore{rows: [][]any{{
		int64(31), "retrospect:git:git:" + hash, time.Now().UTC(),
		"fix demo parser off-by-one add test", "fix demo parser off-by-one add test 합성 데모 회귀 본문",
	}}}
	var b bytes.Buffer
	if code := runRecurrence(context.Background(), f, []string{dir}, store.DefaultThresholds(), &b); code != 0 {
		t.Fatalf("code %d out %s", code, b.String())
	}
	if v := recurrenceVerdicts(t, b.String())["recurred"]; v != nil {
		t.Fatalf("당일 채굴 lesson의 자기 원천 커밋은 recurred 아니어야 함: %s", b.String())
	}
}

func TestRecurrenceOwnOriginCommitAfterIngestNotRecurred(t *testing.T) {
	dir, hash := synthOneCommitRepo(t, "fix: demo parser off-by-one add test", "2026-12-12T10:00:00")
	f := &fakeStore{rows: [][]any{{
		int64(32), "retrospect:git:git:" + hash, time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC),
		"fix demo parser off-by-one add test", "fix demo parser off-by-one add test 합성 데모 회귀 본문",
	}}}
	var b bytes.Buffer
	if code := runRecurrence(context.Background(), f, []string{dir}, store.DefaultThresholds(), &b); code != 0 {
		t.Fatalf("code %d out %s", code, b.String())
	}
	if v := recurrenceVerdicts(t, b.String())["recurred"]; v != nil {
		t.Fatalf("lesson 자신의 origin 커밋은 recurred로 계산되지 않아야 함: %s", b.String())
	}
}

func TestRecurrenceJSONLOnlySourceExit3(t *testing.T) {
	jsonl := filepath.Join(t.TempDir(), "incidents.jsonl")
	if err := os.WriteFile(jsonl, []byte("{\"kind\":\"tool\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rows := newTestStore(t).rows
	f := &fakeStore{rows: rows}
	f.queryFn = func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM meta") {
			return [][]any{{jsonl}}, nil
		}
		return rows, nil
	}
	var b bytes.Buffer
	code := RunRetrospect(context.Background(), f, []string{"--recurrence"}, nil, &b)
	if code != 3 {
		t.Fatalf("code = %d, want 3: %s", code, b.String())
	}
	if !strings.Contains(b.String(), `"reason":"no git source"`) {
		t.Fatalf("no git source 안내 부재: %s", b.String())
	}
}

func TestRecurrenceNoSourceExit3(t *testing.T) {
	var b bytes.Buffer
	code := RunRetrospect(context.Background(), &fakeStore{}, []string{"--recurrence"}, nil, &b)
	if code != 3 {
		t.Fatalf("code = %d, want 3: %s", code, b.String())
	}
	if !strings.Contains(b.String(), `"reason":"no source"`) {
		t.Fatalf("no source 에러 부재: %s", b.String())
	}
}
