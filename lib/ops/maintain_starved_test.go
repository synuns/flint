package ops

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func starvedQueryFn(rows [][]any, captured *[]any) func(string, []any) ([][]any, error) {
	return func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM meta") {
			return nil, nil
		}
		if strings.Contains(sql, "recall_events") {
			if captured != nil {
				*captured = args
			}
			return rows, nil
		}
		return nil, nil
	}
}

func TestStarvedNeverRecalledSuggestsInvalidate(t *testing.T) {
	f := &fakeMaintStore{fakeStore: &fakeStore{}}
	ing := time.Now().Add(-(45*24 + 1) * time.Hour)
	f.queryFn = starvedQueryFn([][]any{{int64(91), "데모 배포 절차", nil, ing}}, nil)
	out, code := runMaintainArgs(t, f, "--recall-starved")
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	for _, want := range []string{`"id":91`, `"suggest":"invalidate"`, `"age_days":45`, `"last_recalled_at":null`, `"days":30`} {
		if !strings.Contains(out, want) {
			t.Errorf("출력에 %s 부재: %s", want, out)
		}
	}
	if len(f.invalidatedIDs) != 0 || len(f.commits) != 0 {
		t.Errorf("권고 모드에서 적용 위임 실행 — invalidate=%v commits=%v", f.invalidatedIDs, f.commits)
	}
}

func TestStarvedOldRecallSuggestsReaffirm(t *testing.T) {
	f := &fakeMaintStore{fakeStore: &fakeStore{}}
	last := time.Now().Add(-(45*24 + 1) * time.Hour).UTC()
	f.queryFn = starvedQueryFn([][]any{{int64(7), "데모 계약", last, last}}, nil)
	out, code := runMaintainArgs(t, f, "--recall-starved")
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	for _, want := range []string{`"id":7`, `"suggest":"reaffirm"`, `"age_days":45`} {
		if !strings.Contains(out, want) {
			t.Errorf("출력에 %s 부재: %s", want, out)
		}
	}
	if strings.Contains(out, `"last_recalled_at":null`) {
		t.Errorf("회상 이력 있는데 null 출력: %s", out)
	}
	if !strings.Contains(out, `"last_recalled_at":"`+last.Format(time.RFC3339)+`"`) {
		t.Errorf("last_recalled_at RFC3339 부재: %s", out)
	}
}

func TestDaysOverride(t *testing.T) {
	f := &fakeMaintStore{fakeStore: &fakeStore{}}
	ing := time.Now().Add(-(45*24 + 1) * time.Hour)
	var captured []any
	f.queryFn = starvedQueryFn([][]any{{int64(91), "데모 토픽", nil, ing}}, &captured)
	out, code := runMaintainArgs(t, f, "--recall-starved", "--days", "60")
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	if !strings.Contains(out, `"days":60`) {
		t.Errorf("override 일수 미반영: %s", out)
	}
	if strings.Contains(out, `"suggest":"invalidate"`) {
		t.Errorf("60일 창에서 45일 미회상이 invalidate — override 미적용: %s", out)
	}
	if len(captured) < 2 {
		t.Fatalf("cutoff/limit 인자 미전달: %v", captured)
	}
	cutoff, ok := captured[0].(time.Time)
	if !ok || time.Since(cutoff) < 59*24*time.Hour || time.Since(cutoff) > 61*24*time.Hour {
		t.Errorf("cutoff=%v(%T), want 약 60일 전", captured[0], captured[0])
	}
}

func TestLimit(t *testing.T) {
	f := &fakeMaintStore{fakeStore: &fakeStore{}}
	var captured []any
	f.queryFn = starvedQueryFn(nil, &captured)
	_, code := runMaintainArgs(t, f, "--recall-starved", "--limit", "5")
	if code != 0 {
		t.Fatalf("exit 코드=%d, want 0", code)
	}
	if len(captured) < 2 {
		t.Fatalf("limit 인자 미전달: %v", captured)
	}
	if got, ok := captured[1].(int); !ok || got != 5 {
		t.Errorf("limit 인자=%v, want 5", captured[1])
	}
}

func TestStarvedRecentRecallFilteredInGo(t *testing.T) {
	f := &fakeMaintStore{fakeStore: &fakeStore{}}
	recent := time.Now().Add(-1 * time.Hour).UTC()
	ing := time.Now().Add(-(45 * 24) * time.Hour)
	f.queryFn = starvedQueryFn([][]any{
		{int64(8), "데모 최근 회상", recent, recent},
		{int64(9), "데모 미회상", nil, ing},
	}, nil)
	out, code := runMaintainArgs(t, f, "--recall-starved")
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	if strings.Contains(out, `"id":8`) {
		t.Errorf("창 내 최근 회상 행이 목록에 남음: %s", out)
	}
	if !strings.Contains(out, `"id":9`) {
		t.Errorf("미회상 행 누락: %s", out)
	}
	if !strings.Contains(out, `"count":1`) {
		t.Errorf("count=1 기대: %s", out)
	}
}

func TestStarvedThresholdLoadErrorPropagates(t *testing.T) {
	f := &fakeMaintStore{fakeStore: &fakeStore{}}
	f.queryFn = func(sql string, _ []any) ([][]any, error) {
		if strings.Contains(sql, "FROM meta") {
			return nil, errors.New("meta unreachable")
		}
		return nil, nil
	}
	out, code := runMaintainArgs(t, f, "--recall-starved")
	if code == 0 {
		t.Fatalf("exit=0, want non-zero; out=%s", out)
	}
	if !strings.Contains(out, "meta unreachable") {
		t.Errorf("에러 미출력: %s", out)
	}
}
