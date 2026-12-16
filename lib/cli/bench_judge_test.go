package cli

import (
	"bytes"
	"testing"
)

func TestJudgeExactMatch(t *testing.T) {
	r := judgeBench([]ConditionLog{{Condition: "flint", ResolvedIDs: [][]int64{{1}}, MissedIDs: [][]int64{{}}, DupBlocked: 2}})
	if r.Resolved != 1 || r.DupBlocked != 2 {
		t.Fatalf("got %+v", r)
	}
}

func TestJudgeZeroTotal(t *testing.T) {
	r := judgeBench(nil)
	if r.Resolved != 0 || r.Total != 0 {
		t.Fatalf("got %+v", r)
	}
}

func TestJudgeExtraIDNotMatch(t *testing.T) {
	r := judgeBench([]ConditionLog{{Condition: "flint", ResolvedIDs: [][]int64{{1}}, MissedIDs: [][]int64{{2}}}})
	if r.Resolved != 0 {
		t.Fatalf("extra id counted as match: %+v", r)
	}
}

func TestRenderDeterministic(t *testing.T) {
	var a, b bytes.Buffer
	renderBench(judgeBench(nil), false, &a)
	renderBench(judgeBench(nil), false, &b)
	if a.String() != b.String() {
		t.Fatal("nondeterministic")
	}
}
