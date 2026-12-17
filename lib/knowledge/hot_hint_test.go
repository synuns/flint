package knowledge

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/store"
)

type hotHintFake struct {
	*fakeStore
	openStates  []map[string]any
	procsByHash map[string][]db.ProcMatch
	limits      []int
	recalled    int
}

func (f *hotHintFake) OpenWorkState(ctx context.Context, rec map[string]any) (int, string, error) {
	return 1, "open", nil
}

func (f *hotHintFake) ResolveWorkState(ctx context.Context, id int, byKnowledgeID int) error {
	return nil
}

func (f *hotHintFake) ListOpenWorkState(ctx context.Context, projectID int, limit int) []map[string]any {
	return f.openStates
}

func (f *hotHintFake) ProceduresForTask(ctx context.Context, stateHash string, limit int) ([]db.ProcMatch, error) {
	f.limits = append(f.limits, limit)
	return f.procsByHash[stateHash], nil
}

func (f *hotHintFake) MarkProceduresRecalled(ctx context.Context, ids []int) error {
	f.recalled++
	return nil
}

func newHotHintFake(t *testing.T, open []map[string]any, procs map[string][]db.ProcMatch) *hotHintFake {
	t.Helper()
	return &hotHintFake{
		fakeStore: &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
			return nil, nil
		}},
		openStates:  open,
		procsByHash: procs,
	}
}

func TestHotHintSuffix(t *testing.T) {
	injectHotSeams(t)
	now := time.Now().UTC()
	matched := "릴리스 게이트 확인"
	bare := "별개 일회 과업"
	hash := db.WorkStateHash(db.NormalizeWorkTask(matched))
	open := []map[string]any{
		synthState(1, 7, matched, "게이트 확인", now.Add(-time.Minute)),
		synthState(2, 7, bare, "", now.Add(-2*time.Minute)),
	}

	t.Run("매칭 시 접두 존재·무매칭 시 라인 불변", func(t *testing.T) {
		f := newHotHintFake(t, open, map[string][]db.ProcMatch{
			hash: {{ID: 41, Topic: "릴리스 게이트 절차"}, {ID: 42, Topic: "게이트 후속"}},
		})
		lines := hotSnapshotLines(store.DefaultThresholds(), DefaultHotBudget, open, 7, now, procedureHints{ctx: context.Background(), query: f})
		if len(lines) != 2 {
			t.Fatalf("행 수 = %d, want 2: %v", len(lines), lines)
		}
		if !strings.HasSuffix(lines[0], " procedure=#41,#42") {
			t.Errorf("매칭 라인 = %q, want 접두 \" procedure=#41,#42\"", lines[0])
		}
		if want := "state|별개 일회 과업|"; lines[1] != want {
			t.Errorf("무매칭 라인 = %q, want %q", lines[1], want)
		}
		if len(f.limits) != 2 {
			t.Fatalf("절차 조회 = %d회, want 2: %v", len(f.limits), f.limits)
		}
		for _, lim := range f.limits {
			if lim != 3 {
				t.Errorf("조회 limit = %d, want StateEchoMax=3", lim)
			}
		}
		if f.recalled != 0 {
			t.Errorf("회상 계상 = %d회, want 0(읽기 전용)", f.recalled)
		}
	})

	t.Run("RunHot 스냅샷 라인에 접두", func(t *testing.T) {
		f := newHotHintFake(t, open, map[string][]db.ProcMatch{
			hash: {{ID: 41, Topic: "릴리스 게이트 절차"}},
		})
		var out bytes.Buffer
		if code := RunHot(context.Background(), f, nil, strings.NewReader(""), &out); code != 0 {
			t.Fatalf("RunHot exit = %d: %s", code, out.String())
		}
		if !strings.Contains(out.String(), " procedure=#41") {
			t.Errorf("출력에 절차 힌트 없음: %q", out.String())
		}
		if f.recalled != 0 {
			t.Errorf("회상 계상 = %d회, want 0", f.recalled)
		}
	})

	t.Run("힌트 미제공 시 라인 불변·조회 없음", func(t *testing.T) {
		f := newHotHintFake(t, open, map[string][]db.ProcMatch{
			hash: {{ID: 41, Topic: "릴리스 게이트 절차"}},
		})
		lines := hotSnapshotLines(store.DefaultThresholds(), DefaultHotBudget, open, 7, now)
		if len(lines) != 2 {
			t.Fatalf("행 수 = %d, want 2: %v", len(lines), lines)
		}
		for i, ln := range lines {
			if strings.Contains(ln, "procedure=") {
				t.Errorf("라인 %d에 힌트 존재 = %q", i, ln)
			}
		}
		if len(f.limits) != 0 {
			t.Errorf("절차 조회 = %d회, want 0", len(f.limits))
		}
	})
}
