package knowledge

import (
	"context"
	"strings"
	"testing"
)

func TestLandGapCategoryCandidate(t *testing.T) {
	st := newSharpenFake(t)
	id, err := LandGapCategoryCandidate(context.Background(), st, map[string]any{
		"anchor":   "릴리스",
		"queries":  []string{"릴리스 게이트 확인", "릴리스 서명", "릴리스 태그", "릴리스 절차", "릴리스 대시보드", "릴리스 문서"},
		"count":    6,
		"evidence": []int{201, 205, 209, 211, 213, 215},
	})
	if err != nil {
		t.Fatalf("적립 실패: %v", err)
	}
	if id < 1 {
		t.Fatalf("id=%d, want 양수", id)
	}
	if len(st.rows) != 1 {
		t.Fatalf("적립 %d건, want 1", len(st.rows))
	}
	row := st.rows[0]
	if row["topic"] != "회상 격차: 릴리스" {
		t.Fatalf("topic=%v, want 회상 격차: 릴리스", row["topic"])
	}
	if row["status"] != "pending" || row["claim"] != "decision" {
		t.Fatalf("status/claim=%v/%v, want pending/decision", row["status"], row["claim"])
	}
	if row["confidence"] != 0.6 {
		t.Fatalf("confidence=%v, want 0.6(CurationConfidence)", row["confidence"])
	}
	tags, _ := row["tags"].(string)
	if !strings.Contains(tags, "curation") {
		t.Fatalf("tags=%q, want curation 채널 재사용", tags)
	}
	pay, ok := row["payload"].(map[string]any)
	if !ok {
		t.Fatalf("payload 부재: %v", row["payload"])
	}
	axes, _ := pay["axes"].(map[string]any)
	if axes["kind"] != "recall-gap" || axes["anchor"] != "릴리스" {
		t.Fatalf("axes=%v, want kind=recall-gap·anchor=릴리스", axes)
	}
	queries, _ := pay["queries"].([]string)
	if len(queries) != 5 || queries[0] != "릴리스 게이트 확인" {
		t.Fatalf("queries=%v, want 상한 5", pay["queries"])
	}
	ev, _ := pay["evidence"].([]int)
	if len(ev) != 5 || ev[0] != 201 {
		t.Fatalf("evidence=%v, want 상한 5·오름차순", pay["evidence"])
	}
	if pay["count"] != 6 {
		t.Fatalf("count=%v, want 6", pay["count"])
	}
	if pay["proposal"] != "이 주제는 반복 회상 실패 — 문서화·적립 검토" {
		t.Fatalf("proposal=%v, want 고정 문구", pay["proposal"])
	}
}

func TestLandGapCategoryCandidateIdempotent(t *testing.T) {
	st := newSharpenFake(t)
	rec := map[string]any{
		"anchor": "릴리스", "queries": []string{"릴리스 게이트 확인"},
		"count": 3, "evidence": []int{201},
	}
	id1, err := LandGapCategoryCandidate(context.Background(), st, rec)
	if err != nil || id1 < 1 {
		t.Fatalf("첫 적립 실패: %v", err)
	}
	rec["count"] = 9
	rec["queries"] = []string{"릴리스 게이트 확인", "릴리스 서명"}
	id2, _ := LandGapCategoryCandidate(context.Background(), st, rec)
	if id2 != id1 {
		t.Fatalf("멱등 위반: %d vs %d(count·queries 변화에 재적립 없음)", id2, id1)
	}
	if len(st.rows) != 1 {
		t.Fatalf("재적립 %d건, want 1", len(st.rows))
	}
}
