package ops

import (
	"testing"
	"time"
)

func TestCollectUsedPctFloor(t *testing.T) {
	if got := collectUsedPct([]RecallRow{{Kind: "hot"}, {Kind: "hot"}, {Kind: "hot"}, {Kind: "used"}}); got != 33 {
		t.Fatalf("got %d", got)
	}
}

func TestCollectUsedPctZeroDen(t *testing.T) {
	if got := collectUsedPct(nil); got != 0 {
		t.Fatalf("got %d", got)
	}
}

func TestReportEffectHasUsedPct(t *testing.T) {
	now, today := v1200Today()
	t0 := now.Add(-time.Hour)
	s := &v1200Store{
		daily: map[string]string{"daily:read:" + today: "1"},
		kreads: [][]any{
			{1, t0, "used"},
			{2, t0, "hot"},
			{3, t0, "hot"},
			{4, t0, "hot"},
			{5, t0, "hot"},
			{6, t0, "read"},
		},
	}
	m := runReportV1200(t, s, "--days", "1")
	e := effectOf(t, m)
	if _, ok := e["used_pct"]; !ok {
		t.Fatalf("effect.used_pct 없음: %v", e)
	}
	numEq(t, "used_pct", e["used_pct"], 25)
}
