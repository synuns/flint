package knowledge

import (
	"context"
	"strings"
	"testing"
)

func TestLandReadTrailCandidate(t *testing.T) {
	st := newSharpenFake(t)
	id, err := LandReadTrailCandidate(context.Background(), st, map[string]any{
		"a": 41, "b": 42,
		"topic_a": "릴리스 게이트 절차", "topic_b": "릴리스 서명 절차",
		"sessions": 3,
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
	if row["topic"] != "탐색 이정표: 릴리스 게이트 절차 · 릴리스 서명 절차" {
		t.Fatalf("topic=%v, want 탐색 이정표 접두·쌍 토픽", row["topic"])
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
	if axes["kind"] != "read-trail" {
		t.Fatalf("axes.kind=%v, want read-trail", axes["kind"])
	}
	ids, _ := axes["ids"].([]int)
	if len(ids) != 2 || ids[0] != 41 || ids[1] != 42 {
		t.Fatalf("axes.ids=%v, want [41 42]", axes["ids"])
	}
	if pay["sessions"] != 3 {
		t.Fatalf("sessions=%v, want 3", pay["sessions"])
	}
	if pay["proposal"] != "이 지식들은 함께 읽히는 흐름 — 이 과업군의 출발점 후보" {
		t.Fatalf("proposal=%v, want 고정 문구", pay["proposal"])
	}
}

func TestLandReadTrailCandidateIdempotent(t *testing.T) {
	st := newSharpenFake(t)
	rec := map[string]any{
		"a": 41, "b": 42,
		"topic_a": "릴리스 게이트 절차", "topic_b": "릴리스 서명 절차",
		"sessions": 3,
	}
	id1, err := LandReadTrailCandidate(context.Background(), st, rec)
	if err != nil || id1 < 1 {
		t.Fatalf("첫 적립 실패: %v", err)
	}
	rec["sessions"] = 9
	id2, _ := LandReadTrailCandidate(context.Background(), st, rec)
	if id2 != id1 {
		t.Fatalf("멱등 위반: %d vs %d(sessions 변화에 재적립 없음)", id2, id1)
	}
	if len(st.rows) != 1 {
		t.Fatalf("재적립 %d건, want 1", len(st.rows))
	}
}

func TestLandReadTrailCandidateReobserveAfterExpiry(t *testing.T) {
	st := &gapcatStateFake{sharpenFake: newSharpenFake(t), states: map[string]string{}}
	rec := map[string]any{
		"a": 41, "b": 42,
		"topic_a": "릴리스 게이트 절차", "topic_b": "릴리스 서명 절차",
		"sessions": 3,
	}
	id1, err := LandReadTrailCandidate(context.Background(), st, rec)
	if err != nil || id1 < 1 {
		t.Fatalf("첫 적립 실패: %v", err)
	}
	firstHash, _ := st.rows[0]["content_hash"].(string)
	st.states[firstHash] = "expired"
	id2, err := LandReadTrailCandidate(context.Background(), st, rec)
	if err != nil {
		t.Fatalf("만료 후 재실행 실패: %v", err)
	}
	if id2 == id1 || len(st.rows) != 2 {
		t.Fatalf("만료 후 재적립 = %d행(id %d→%d), want 신규 1행", len(st.rows), id1, id2)
	}
	secondHash, _ := st.rows[1]["content_hash"].(string)
	if secondHash == "" || secondHash == firstHash {
		t.Fatalf("재적립 content_hash = %q, want 관측일 추가 해시", secondHash)
	}
	id3, err := LandReadTrailCandidate(context.Background(), st, rec)
	if err != nil || id3 != id2 || len(st.rows) != 2 {
		t.Fatalf("동일 재실행 멱등 위반: 행 %d·id %d→%d (%v)", len(st.rows), id2, id3, err)
	}
}
