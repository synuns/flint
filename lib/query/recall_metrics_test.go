package query

import (
	"testing"
)

const recallMRRBaseline = 1.0

func recallActiveIDs(rows [][]any, tokens []string) []int32 {
	ReorderByFallbackCount(rows, tokens)
	out := make([]int32, 0, len(rows))
	for _, row := range rows {
		if recallRowStatus(row) != "pending" {
			id, _ := row[0].(int32)
			out = append(out, id)
		}
	}
	return out
}

func TestRecallActiveOrderUnchanged(t *testing.T) {
	mixed := recallGroundRows()
	activeOnly := make([][]any, 0, len(mixed))
	for _, row := range mixed {
		if recallRowStatus(row) != "pending" {
			activeOnly = append(activeOnly, append([]any{}, row...))
		}
	}
	tokens := []string{"백업", "복구"}
	got := recallActiveIDs(mixed, tokens)
	want := recallActiveIDs(activeOnly, tokens)
	if len(got) != len(want) {
		t.Fatalf("active 행 수 불일치: got=%d want=%d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("활성 간 순서 교란 pos=%d: got=%v want=%v", i, got, want)
		}
	}
}

func TestRecallMRRBaseline(t *testing.T) {
	rows := recallGroundRows()
	ReorderByFallbackCount(rows, []string{"백업", "복구"})
	rank := 0
	for i, row := range rows {
		if id, _ := row[0].(int32); id == 1 {
			rank = i + 1
			break
		}
	}
	if rank == 0 {
		t.Fatal("정답 행 미발견")
	}
	mrr := 1.0 / float64(rank)
	if mrr < recallMRRBaseline {
		t.Fatalf("mrr=%v baseline=%v 미달", mrr, recallMRRBaseline)
	}
	if recallRowStatus(rows[0]) == "pending" {
		t.Fatalf("최상위 행이 pending: id=%v", rows[0][0])
	}
}
