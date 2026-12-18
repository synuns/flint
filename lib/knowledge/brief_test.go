package knowledge

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/synuns/flint/lib/query"
	"github.com/synuns/flint/lib/wire"
)

func briefRankedStore(rows [][]any) *fakeStore {
	return &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM knowledge") {
			return rows, nil
		}
		return nil, nil
	}}
}

func TestBriefRanksByEffectiveScore(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	rows := [][]any{

		{id(5), "저점", "요약5", ":a:", nil, "main", 0.9, "active", int32(1), int32(2), nil},
		{id(3), "고점미회상", "요약3", ":b:", nil, "main", 0.9, "active", int32(1), int32(8), nil},
		{id(7), "고점감쇠", "요약7", ":c:", nil, "main", 0.9, "active", int32(1), int32(10), now.Add(-10 * 24 * time.Hour)},
	}
	var out bytes.Buffer
	if code := RunBrief(ctx, briefRankedStore(rows), nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunBrief exit = %d: %s", code, out.String())
	}
	wantOrder := []string{"고점미회상", "저점", "고점감쇠"}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	for i, want := range wantOrder {
		if i+1 >= len(lines) || !strings.Contains(lines[i+1], want) {
			t.Errorf("본문 행 %d = %v, want %q 포함(유효 점수 내림 8·2·0)", i, lines, want)
		}
	}
}

func TestBriefOutputUnchangedWithClaimGate(t *testing.T) {
	ctx := context.Background()
	rows := briefKnowledgeRows()
	var gotSQL string
	f := &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM knowledge") {
			gotSQL = sql
			return rows, nil
		}
		return nil, nil
	}}
	var out bytes.Buffer
	if code := RunBrief(ctx, f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunBrief exit = %d: %s", code, out.String())
	}
	if !strings.Contains(gotSQL, "claim <> ''") {
		t.Errorf("조회 SQL에 claim 비공백 게이트 누락: %s", gotSQL)
	}
	want := briefHeader(len(rows)) + query.FormatRows(rows, "topic,summary,tags", false)
	if out.String() != want {
		t.Errorf("출력 = %q, want %q(claim 보유 행만으로 바이트 불변)", out.String(), want)
	}
}

func TestBriefExcludesUnclassified(t *testing.T) {
	ctx := context.Background()
	all := [][]any{
		{id(3), "분류됨행", "합성요약", ":a:", nil, "main", 0.9, "active", int32(1), int32(0), nil},
		{id(4), "미분류행", "공백클레임", ":b:", nil, "main", 0.8, "active", int32(1), int32(0), nil},
	}
	f := &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if !strings.Contains(sql, "FROM knowledge") {
			return nil, nil
		}
		if !strings.Contains(sql, "claim <> ''") {
			return all, nil
		}
		return all[:1], nil
	}}
	var out bytes.Buffer
	if code := RunBrief(ctx, f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunBrief exit = %d: %s", code, out.String())
	}
	got := out.String()
	if !strings.Contains(got, "분류됨행") {
		t.Errorf("claim 보유 활성 행 누락: %q", got)
	}
	if strings.Contains(got, "미분류행") {
		t.Errorf("claim 공백 활성 행 미노출 위반: %q", got)
	}
}

func TestBriefZeroScoresKeepExistingOrder(t *testing.T) {
	ctx := context.Background()
	base := [][]any{
		{id(3), "토픽A", "요약A", ":a:", nil, "main", 0.9, "active", int32(1)},
		{id(7), "토픽B", "요약B", ":b:", nil, "main", 0.8, "active", int32(0)},
	}
	withZero := [][]any{
		{id(3), "토픽A", "요약A", ":a:", nil, "main", 0.9, "active", int32(1), int32(0), nil},
		{id(7), "토픽B", "요약B", ":b:", nil, "main", 0.8, "active", int32(0), int32(0), nil},
	}
	for _, tc := range []struct {
		name string
		rows [][]any
	}{
		{"랭킹 열 부재(9열)", base},
		{"전원 0점", withZero},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if code := RunBrief(ctx, briefRankedStore(tc.rows), nil, strings.NewReader(""), &out); code != 0 {
				t.Fatalf("RunBrief exit = %d: %s", code, out.String())
			}
			want := briefHeader(len(tc.rows)) + query.FormatRows(tc.rows, "topic,summary,tags", false)
			if out.String() != want {
				t.Errorf("출력 = %q, want %q(기존 순서·포맷 불변)", out.String(), want)
			}
		})
	}
}

func TestBriefUnrecalledKeepsScore(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	rows := [][]any{
		{id(1), "회상있음", "요약", ":a:", nil, "main", 0.9, "active", int32(1), int32(6), now.Add(-3 * 24 * time.Hour)},
		{id(2), "미회상", "요약", ":b:", nil, "main", 0.9, "active", int32(1), int32(6), nil},
	}
	var out bytes.Buffer
	if code := RunBrief(ctx, briefRankedStore(rows), nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunBrief exit = %d: %s", code, out.String())
	}
	idxUn := strings.Index(out.String(), "미회상")
	idxRec := strings.Index(out.String(), "회상있음")
	if idxUn < 0 || idxRec < 0 || idxUn > idxRec {
		t.Errorf("순서 = 미회상@%d 회상있음@%d, want 미회상 선행(6 > 3): %q", idxUn, idxRec, out.String())
	}
}

func TestBriefRankedSQLShape(t *testing.T) {
	f := query.Filters{Status: "active", Limit: 5}
	base, args := query.BuildReadStatus("q", f)
	got := briefRankedSQL(base)
	for _, frag := range []string{
		"read_count, re.cnt, re.last_at FROM knowledge",
		"LEFT JOIN (SELECT knowledge_id, count(*)::int AS cnt, max(recalled_at) AS last_at FROM recall_events GROUP BY knowledge_id) re ON re.knowledge_id = knowledge.id",
		"status = $1",
		"invalid_at IS NULL",
	} {
		if !strings.Contains(got, frag) {
			t.Errorf("ranked SQL에 %q 누락: %s", frag, got)
		}
	}

	if strings.Contains(got, "recall_score") || strings.Contains(got, "last_recalled_at") {
		t.Errorf("v11 직접 열 참조 잔존: %s", got)
	}
	if !strings.HasSuffix(got, base[strings.LastIndex(base, " ORDER BY"):]) {
		t.Errorf("ORDER BY·LIMIT 절 미승계: %s", got)
	}
	if strings.Count(got, "$") != strings.Count(base, "$") {
		t.Errorf("placeholder 수 변화 = %q (원본 %q)", got, base)
	}
	if len(args) != 5 {
		t.Errorf("args = %v, want 5개(치환은 인자 불변)", args)
	}
	if got := briefRankedSQL("SELECT x FROM other"); got != "SELECT x FROM other" {
		t.Errorf("치환점 미발견 시 원본 반환 위반: %s", got)
	}
}

func TestBriefVolImmutableExempt(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	rows := [][]any{
		{id(9), "면제고점", "요약9", ":adr::vol:immutable:", nil, "main", 0.9, "active", int32(1), int32(10), now.Add(-10 * 24 * time.Hour)},
		{id(4), "조건부감쇠", "요약4", ":vol:conditional:", nil, "main", 0.9, "active", int32(1), int32(10), now.Add(-10 * 24 * time.Hour)},
		{id(3), "고점미회상", "요약3", ":b:", nil, "main", 0.9, "active", int32(1), int32(8), nil},
	}
	var out bytes.Buffer
	if code := RunBrief(ctx, briefRankedStore(rows), nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunBrief exit = %d: %s", code, out.String())
	}
	wantOrder := []string{"면제고점", "고점미회상", "조건부감쇠"}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	for i, want := range wantOrder {
		if i+1 >= len(lines) || !strings.Contains(lines[i+1], want) {
			t.Errorf("본문 행 %d = %v, want %q 포함(면제 10·8·감쇠 0 순)", i, lines, want)
		}
	}
}

func id(n int) any { return int32(n) }

type briefStateFake struct {
	*fakeStore
	openStates  []map[string]any
	projects    map[string]int
	lastSession string
}

func (f *briefStateFake) ListOpenWorkState(ctx context.Context, projectID int, limit int) []map[string]any {
	return f.openStates
}

func (f *briefStateFake) LatestProjectForSession(ctx context.Context, session string) (int, error) {
	f.lastSession = session
	return f.projects[session], nil
}

func briefStateStore(rows [][]any, open []map[string]any, projects map[string]int) *briefStateFake {
	return &briefStateFake{fakeStore: &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM knowledge") {
			return rows, nil
		}
		return nil, nil
	}}, openStates: open, projects: projects}
}

func briefIsolateConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	prev := wire.ConfigDir
	wire.ConfigDir = func() string { return dir }
	t.Cleanup(func() { wire.ConfigDir = prev })
	return dir
}

func briefKnowledgeRows() [][]any {
	return [][]any{
		{id(3), "합성토픽", "합성요약", ":a:", nil, "main", 0.9, "active", int32(1), int32(0), nil},
	}
}

func TestBriefIncludesWorkState(t *testing.T) {
	briefIsolateConfig(t)
	ctx := context.Background()
	now := time.Now().UTC()
	open := []map[string]any{
		synthState(1, 2, "합성 과업A", "다음A", now.Add(-time.Hour)),
		synthState(2, 3, "합성 과업B", "", now.Add(-2*time.Hour)),
	}
	f := briefStateStore(briefKnowledgeRows(), open, nil)
	var out bytes.Buffer
	if code := RunBrief(ctx, f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunBrief exit = %d: %s", code, out.String())
	}
	got := out.String()
	if !strings.Contains(got, "합성토픽") {
		t.Errorf("본문 지식 행 누락: %q", got)
	}
	wantSuffix := "state|합성 과업A|다음A\nstate|합성 과업B|\n"
	if !strings.HasSuffix(got, wantSuffix) {
		t.Errorf("말단 상태 블록 = %q, want 접미사 %q", got, wantSuffix)
	}
	if n := utf8.RuneCountInString(got); n > defaultBriefBudget {
		t.Errorf("총 rune 수 = %d, want ≤ %d(예산 내)", n, defaultBriefBudget)
	}
}

func TestBriefWorkStateProjectScope(t *testing.T) {
	dir := briefIsolateConfig(t)
	if err := os.WriteFile(filepath.Join(dir, "session-s7.label"), []byte("s-7\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	now := time.Now().UTC()
	open := []map[string]any{
		synthState(1, 9, "타프로젝트최신", "", now.Add(-time.Minute)),
		synthState(2, 7, "현재프로젝트오래됨", "", now.Add(-5*time.Hour)),
	}
	f := briefStateStore(briefKnowledgeRows(), open, map[string]int{"s-7": 7})
	var out bytes.Buffer
	if code := RunBrief(ctx, f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunBrief exit = %d: %s", code, out.String())
	}
	got := out.String()
	idxCur := strings.Index(got, "state|현재프로젝트오래됨")
	idxOther := strings.Index(got, "state|타프로젝트최신")
	if idxCur < 0 || idxOther < 0 || idxCur > idxOther {
		t.Errorf("상태 순서 = 현재@%d 타프로젝트@%d, want 현재 프로젝트 우선: %q", idxCur, idxOther, got)
	}
	if f.lastSession != "s-7" {
		t.Errorf("LatestProjectForSession 세션 = %q, want s-7(라벨 파일 해석)", f.lastSession)
	}
}

func TestBriefEmptyWorkStateUnchanged(t *testing.T) {
	briefIsolateConfig(t)
	ctx := context.Background()

	t.Run("본문 있음 — 골든 바이트 불변", func(t *testing.T) {
		rows := briefKnowledgeRows()
		f := briefStateStore(rows, nil, nil)
		var out bytes.Buffer
		if code := RunBrief(ctx, f, nil, strings.NewReader(""), &out); code != 0 {
			t.Fatalf("RunBrief exit = %d: %s", code, out.String())
		}
		want := briefHeader(len(rows)) + query.FormatRows(rows, "topic,summary,tags", false)
		if out.String() != want {
			t.Errorf("출력 = %q, want %q(work_state 0행 시 바이트 불변)", out.String(), want)
		}
	})

	t.Run("본문 없음 — 기존 메시지 그대로", func(t *testing.T) {
		f := briefStateStore(nil, nil, nil)
		var out bytes.Buffer
		if code := RunBrief(ctx, f, nil, strings.NewReader(""), &out); code != 0 {
			t.Fatalf("RunBrief exit = %d: %s", code, out.String())
		}
		want := "[flint] brief 0 — no matching knowledge\n"
		if out.String() != want {
			t.Errorf("출력 = %q, want %q", out.String(), want)
		}
	})
}

func TestBriefEmptyBodyShowsWorkState(t *testing.T) {
	briefIsolateConfig(t)
	ctx := context.Background()
	now := time.Now().UTC()
	open := []map[string]any{
		synthState(1, 2, "합성 과업A", "다음A", now.Add(-time.Hour)),
	}
	f := briefStateStore(nil, open, nil)
	var out bytes.Buffer
	if code := RunBrief(ctx, f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunBrief exit = %d: %s", code, out.String())
	}
	want := "[flint] brief 0 — no matching knowledge\nstate|합성 과업A|다음A\n"
	if out.String() != want {
		t.Errorf("출력 = %q, want %q(빈 본문 조기 반환에서도 상태 블록 표시)", out.String(), want)
	}
}

func TestBriefTwoSessionsParallel(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	prev := wire.ConfigDir
	t.Cleanup(func() { wire.ConfigDir = prev })

	dirA, dirB := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(dirA, "session-a.label"), []byte("s-a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirB, "session-b.label"), []byte("s-b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	open := []map[string]any{
		synthState(1, 1, "과업프로젝트1", "", now.Add(-time.Hour)),
		synthState(2, 2, "과업프로젝트2", "", now.Add(-2*time.Hour)),
	}
	projects := map[string]int{"s-a": 1, "s-b": 2}

	cases := []struct {
		name string
		dir  string
		want []string
	}{
		{"세션 A — 프로젝트 1 우선", dirA, []string{"state|과업프로젝트1|", "state|과업프로젝트2|"}},
		{"세션 B — 프로젝트 2 우선", dirB, []string{"state|과업프로젝트2|", "state|과업프로젝트1|"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wire.ConfigDir = func() string { return tc.dir }
			f := briefStateStore(briefKnowledgeRows(), open, projects)
			var out bytes.Buffer
			if code := RunBrief(ctx, f, nil, strings.NewReader(""), &out); code != 0 {
				t.Fatalf("RunBrief exit = %d: %s", code, out.String())
			}
			got := out.String()
			idxFirst := strings.Index(got, tc.want[0])
			idxSecond := strings.Index(got, tc.want[1])
			if idxFirst < 0 || idxSecond < 0 || idxFirst > idxSecond {
				t.Errorf("상태 순서 = %q@%d %q@%d, want %q 선행: %q", tc.want[0], idxFirst, tc.want[1], idxSecond, tc.want[0], got)
			}
		})
	}
}
