package query

import (
	"fmt"
	"testing"
)

const recallGroundBytesCap = 2048

func recallGroundRows() [][]any {
	return [][]any{
		{int32(1), "flint 백업", "복구 절차", ":ops:", nil, "main", "decision", 0.9, "", "active", int32(5)},
		{int32(2), "백업 복구", "백업 복구 절차", ":ops:", nil, "main", "decision", 0.8, "", "pending", int32(9)},
		{int32(3), "백업 정책", "주기와 보존", ":ops:", nil, "main", "decision", 0.7, "", "active", int32(2)},
		{int32(4), "백업", "복구", ":ops:", nil, "main", "lesson", 0.6, "", "pending", int32(7)},
		{int32(5), "복구 절차", "백업 순서", ":ops:", nil, "main", "procedure", 0.7, "", "active", int32(1)},
	}
}

func recallRowStatus(row []any) string {
	idx := readColumnIndexOf("status")
	if idx < 0 || idx >= len(row) {
		return ""
	}
	s, _ := row[idx].(string)
	return s
}

func TestRecallRanksActiveAbovePending(t *testing.T) {
	rows := recallGroundRows()
	ReorderByFallbackCount(rows, []string{"백업", "복구"})
	lastActive := -1
	firstPending := len(rows)
	for i, row := range rows {
		if recallRowStatus(row) == "pending" {
			if i < firstPending {
				firstPending = i
			}
		} else if i > lastActive {
			lastActive = i
		}
	}
	if lastActive > firstPending {
		t.Fatalf("pending 행이 active 위: active 마지막=%d pending 첫=%d", lastActive, firstPending)
	}
}

func TestRecallGroundBytesCap(t *testing.T) {
	total := 0
	for _, row := range recallGroundRows() {
		for _, cell := range row {
			total += len(fmt.Sprint(cell))
		}
	}
	if total > recallGroundBytesCap {
		t.Fatalf("코퍼스 bytes=%d cap=%d 초과", total, recallGroundBytesCap)
	}
}
