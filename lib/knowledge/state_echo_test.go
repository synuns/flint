package knowledge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

var errEchoProbe = errors.New("echo probe error")

var echoLandCalls []map[string]any

func injectLand(t *testing.T) {
	t.Helper()
	prev := landPatternCandidate
	landPatternCandidate = func(ctx context.Context, st wire.Store, rec map[string]any) (int, error) {
		echoLandCalls = append(echoLandCalls, rec)
		return 0, nil
	}
	t.Cleanup(func() { landPatternCandidate = prev })
}

func landCallsReset() []map[string]any {
	calls := echoLandCalls
	echoLandCalls = nil
	return calls
}

type echoStoreFake struct {
	stateStoreFake

	instances    int
	instanceErr  error
	procs        []db.ProcMatch
	procErr      error
	procLimits   []int
	recalled     [][]int
	recallErr    error
	evidence     []string
	evidenceTask []string
}

func (f *echoStoreFake) TaskInstanceCount(ctx context.Context, stateHash string) (int, error) {
	if f.instanceErr != nil {
		return 0, f.instanceErr
	}
	return f.instances, nil
}

func (f *echoStoreFake) ProceduresForTask(ctx context.Context, stateHash string, limit int) ([]db.ProcMatch, error) {
	if f.procErr != nil {
		return nil, f.procErr
	}
	f.procLimits = append(f.procLimits, limit)
	return f.procs, nil
}

func (f *echoStoreFake) MarkProceduresRecalled(ctx context.Context, ids []int) error {
	f.recalled = append(f.recalled, ids)
	return f.recallErr
}

func (f *echoStoreFake) PatternEvidence(ctx context.Context, task string) []string {
	f.evidenceTask = append(f.evidenceTask, task)
	return f.evidence
}

func echoFake(f *echoStoreFake) *echoStoreFake {
	f.queryFn = func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM meta") {
			return [][]any{{"task_repeat_min", "3"}, {"state_echo_max", "3"}}, nil
		}
		return nil, nil
	}
	return f
}

func echoOpen(t *testing.T, f *echoStoreFake, task string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if code := RunState(context.Background(), f, []string{"open", "--task", task}, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("open exit=%d, want 0; out=%s", code, out.String())
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &m); err != nil {
		t.Fatalf("open 출력이 단일 JSON 아님: %q (%v)", out.String(), err)
	}
	return m
}

func TestStateOpenEcho(t *testing.T) {
	task := "릴리스 게이트 확인"
	wantHash := db.WorkStateHash(db.NormalizeWorkTask(task))
	injectLand(t)

	t.Run("임계 미달이면 land 미호출", func(t *testing.T) {
		f := echoFake(&echoStoreFake{instances: 2})
		landCallsReset()
		m := echoOpen(t, f, task)
		calls := landCallsReset()
		if m["instances"] != float64(2) {
			t.Fatalf("instances=%v, want 2", m["instances"])
		}
		if len(calls) != 0 {
			t.Fatalf("land 호출=%d회, want 0", len(calls))
		}
		if len(f.recalled) != 0 {
			t.Fatalf("회상 계상=%d회, want 0", len(f.recalled))
		}
	})

	t.Run("noop 재오픈이면 임계여도 land 미호출", func(t *testing.T) {
		f := echoFake(&echoStoreFake{instances: 3})
		f.openStates = []string{"noop"}
		landCallsReset()
		m := echoOpen(t, f, task)
		calls := landCallsReset()
		if m["instances"] != float64(3) {
			t.Fatalf("instances=%v, want 3", m["instances"])
		}
		if procs, ok := m["procedures"].([]any); !ok || len(procs) != 0 {
			t.Fatalf("procedures=%v, want 빈 배열", m["procedures"])
		}
		if len(calls) != 0 {
			t.Fatalf("land 호출=%d회, want 0(noop은 신규 행 아님)", len(calls))
		}
	})

	t.Run("updated 재오픈이면 임계여도 land 미호출", func(t *testing.T) {
		f := echoFake(&echoStoreFake{instances: 3})
		f.openStates = []string{"updated"}
		landCallsReset()
		echoOpen(t, f, task)
		calls := landCallsReset()
		if len(calls) != 0 {
			t.Fatalf("land 호출=%d회, want 0(updated은 신규 행 아님)", len(calls))
		}
	})

	t.Run("임계 교차·절차 없음이면 land 1회", func(t *testing.T) {
		f := echoFake(&echoStoreFake{instances: 3, evidence: []string{"repeat-success:릴리스 게이트"}})
		landCallsReset()
		m := echoOpen(t, f, task)
		calls := landCallsReset()
		if m["instances"] != float64(3) {
			t.Fatalf("instances=%v, want 3", m["instances"])
		}
		procs, ok := m["procedures"].([]any)
		if !ok || len(procs) != 0 {
			t.Fatalf("procedures=%v, want 빈 배열", m["procedures"])
		}
		if len(calls) != 1 {
			t.Fatalf("land 호출=%d회, want 1", len(calls))
		}
		rec := calls[0]
		if rec["task"] != task || rec["task_hash"] != wantHash || rec["instances"] != 3 {
			t.Fatalf("land rec=%v", rec)
		}
		if ev, _ := rec["evidence"].([]string); len(ev) != 1 || ev[0] != "repeat-success:릴리스 게이트" {
			t.Fatalf("land evidence=%v", rec["evidence"])
		}
		if len(f.evidenceTask) != 1 || f.evidenceTask[0] != task {
			t.Fatalf("PatternEvidence task=%v", f.evidenceTask)
		}
		if len(f.recalled) != 0 {
			t.Fatalf("회상 계상=%d회, want 0", len(f.recalled))
		}
	})

	t.Run("echo 매칭 시 회상 계상 1회", func(t *testing.T) {
		f := echoFake(&echoStoreFake{
			instances: 4,
			procs:     []db.ProcMatch{{ID: 41, Topic: "릴리스 게이트 절차"}, {ID: 42, Topic: "게이트 후속"}},
		})
		landCallsReset()
		m := echoOpen(t, f, task)
		calls := landCallsReset()
		procs, ok := m["procedures"].([]any)
		if !ok || len(procs) != 2 {
			t.Fatalf("procedures=%v, want 2건", m["procedures"])
		}
		first, _ := procs[0].(map[string]any)
		if first["id"] != float64(41) || first["topic"] != "릴리스 게이트 절차" {
			t.Fatalf("procedures[0]=%v", procs[0])
		}
		if len(calls) != 0 {
			t.Fatalf("land 호출=%d회, want 0", len(calls))
		}
		if len(f.recalled) != 1 {
			t.Fatalf("회상 계상=%d회, want 1", len(f.recalled))
		}
		if got := f.recalled[0]; len(got) != 2 || got[0] != 41 || got[1] != 42 {
			t.Fatalf("회상 계상 ids=%v, want [41 42]", got)
		}
		if len(f.procLimits) != 1 || f.procLimits[0] != 3 {
			t.Fatalf("절차 조회 limit=%v, want StateEchoMax=3", f.procLimits)
		}
	})

	t.Run("인스턴스 조회 에러 시 기존 응답만", func(t *testing.T) {
		f := echoFake(&echoStoreFake{instanceErr: errEchoProbe})
		landCallsReset()
		m := echoOpen(t, f, task)
		calls := landCallsReset()
		if _, ok := m["instances"]; ok {
			t.Fatalf("instances 필드 존재=%v, want 생략", m)
		}
		if _, ok := m["procedures"]; ok {
			t.Fatalf("procedures 필드 존재=%v, want 생략", m)
		}
		if len(calls) != 0 || len(f.recalled) != 0 {
			t.Fatalf("land=%d 회상=%d, want 0/0", len(calls), len(f.recalled))
		}
	})

	t.Run("절차 조회 에러 시 procedures 생략", func(t *testing.T) {
		f := echoFake(&echoStoreFake{instances: 3, procErr: errEchoProbe})
		landCallsReset()
		m := echoOpen(t, f, task)
		calls := landCallsReset()
		if m["instances"] != float64(3) {
			t.Fatalf("instances=%v, want 3", m["instances"])
		}
		if _, ok := m["procedures"]; ok {
			t.Fatalf("procedures 필드 존재=%v, want 생략", m)
		}
		if len(calls) != 0 {
			t.Fatalf("land 호출=%d회, want 0(에러 시)", len(calls))
		}
	})

	t.Run("echo 미구현 store는 기존 응답 그대로", func(t *testing.T) {
		f := &stateStoreFake{openStates: []string{"noop"}}
		var out bytes.Buffer
		if code := RunState(context.Background(), f, []string{"open", "--task", task}, strings.NewReader(""), &out); code != 0 {
			t.Fatalf("open exit=%d, want 0", code)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &m); err != nil {
			t.Fatalf("JSON 아님: %q (%v)", out.String(), err)
		}
		if _, ok := m["instances"]; ok {
			t.Fatalf("instances 필드 존재=%v, want 생략", m)
		}
		if _, ok := m["procedures"]; ok {
			t.Fatalf("procedures 필드 존재=%v, want 생략", m)
		}
	})
}

func TestStateOpenDefaultsGuard(t *testing.T) {
	task := "릴리스 게이트 확인"
	injectLand(t)

	t.Run("메타 부재 신규 DB는 기본 임계로 echo·적립", func(t *testing.T) {
		f := &echoStoreFake{instances: 3}
		landCallsReset()
		m := echoOpen(t, f, task)
		calls := landCallsReset()
		if len(f.procLimits) != 1 || f.procLimits[0] != 3 {
			t.Fatalf("절차 조회 limit=%v, want 기본 state_echo_max=3", f.procLimits)
		}
		if len(calls) != 1 {
			t.Fatalf("land 호출=%d회, want 1(기본 task_repeat_min=3 적립)", len(calls))
		}
		if m["instances"] != float64(3) {
			t.Fatalf("instances=%v, want 3", m["instances"])
		}
	})

	t.Run("임계를 건너뛴 카운트도 적립", func(t *testing.T) {
		f := echoFake(&echoStoreFake{instances: 5})
		landCallsReset()
		echoOpen(t, f, task)
		calls := landCallsReset()
		if len(calls) != 1 {
			t.Fatalf("land 호출=%d회, want 1(5는 임계 3 이상)", len(calls))
		}
		if calls[0]["instances"] != 5 {
			t.Fatalf("land instances=%v, want 5", calls[0]["instances"])
		}
	})
}

func TestStateOpenEchoDisable(t *testing.T) {
	task := "릴리스 게이트 확인"
	injectLand(t)
	metaFake := func(min, echo string) *echoStoreFake {
		f := &echoStoreFake{
			instances: 5,
			procs:     []db.ProcMatch{{ID: 41, Topic: "릴리스 게이트 절차"}},
		}
		f.queryFn = func(sql string, args []any) ([][]any, error) {
			if strings.Contains(sql, "FROM meta") {
				return [][]any{{"task_repeat_min", min}, {"state_echo_max", echo}}, nil
			}
			return nil, nil
		}
		return f
	}
	assertEchoSilent := func(t *testing.T, f *echoStoreFake, m map[string]any) {
		t.Helper()
		if _, ok := m["instances"]; ok {
			t.Fatalf("instances 필드 존재=%v, want 생략", m)
		}
		if _, ok := m["procedures"]; ok {
			t.Fatalf("procedures 필드 존재=%v, want 생략", m)
		}
		if len(f.procLimits) != 0 {
			t.Fatalf("절차 조회=%d회, want 0(echo off)", len(f.procLimits))
		}
		if len(f.recalled) != 0 {
			t.Fatalf("회상 계상=%d회, want 0(recall_events 미적립)", len(f.recalled))
		}
	}
	t.Run("task_repeat_min=-1은 echo·적립 전부 차단", func(t *testing.T) {
		f := metaFake("-1", "3")
		landCallsReset()
		m := echoOpen(t, f, task)
		assertEchoSilent(t, f, m)
		if calls := landCallsReset(); len(calls) != 0 {
			t.Fatalf("land 호출=%d회, want 0", len(calls))
		}
	})
	t.Run("state_echo_max=-1도 echo 차단", func(t *testing.T) {
		restore := store.ThresholdMetasReplaceForTest(store.ThresholdMeta{
			Field: "StateEchoMax", Key: "state_echo_max", Default: 3,
			Type: "int-neg", Desc: "state open echo cap",
		})
		defer restore()
		f := metaFake("3", "-1")
		landCallsReset()
		m := echoOpen(t, f, task)
		assertEchoSilent(t, f, m)
		if calls := landCallsReset(); len(calls) != 0 {
			t.Fatalf("land 호출=%d회, want 0(echo 블록 전체 스킵)", len(calls))
		}
	})
	t.Run("state_echo_max=0은 기존 fresh-DB 폴백 유지", func(t *testing.T) {
		f := metaFake("3", "0")
		landCallsReset()
		m := echoOpen(t, f, task)
		if m["instances"] != float64(5) {
			t.Fatalf("instances=%v, want 5", m["instances"])
		}
		if len(f.procLimits) != 1 || f.procLimits[0] != 3 {
			t.Fatalf("절차 조회 limit=%v, want 폴백 기본 3", f.procLimits)
		}
	})
}
