package knowledge

import (
	"context"
	"strings"
	"testing"
)

type sharpenFake struct {
	*fakeStore
	rows      []map[string]any
	byHash    map[string]int
	nextID    int
	status    map[int]string
	summaries map[int]string
	updated   []int
}

func newSharpenFake(t *testing.T) *sharpenFake {
	t.Helper()
	return &sharpenFake{
		fakeStore: &fakeStore{},
		byHash:    map[string]int{},
		status:    map[int]string{},
		summaries: map[int]string{},
	}
}

func (f *sharpenFake) DupRowByHash(ctx context.Context, hash string) (DupMeta, bool, error) {
	if id, ok := f.byHash[hash]; ok {
		return DupMeta{ID: id, State: "pending"}, true, nil
	}
	return DupMeta{}, false, nil
}

func (f *sharpenFake) InsertBatch(ctx context.Context, recs []map[string]any) ([]int, error) {
	ids := make([]int, 0, len(recs))
	for _, rec := range recs {
		f.rows = append(f.rows, rec)
		f.nextID++
		if h, ok := rec["content_hash"].(string); ok {
			f.byHash[h] = f.nextID
		}
		f.status[f.nextID] = "pending"
		ids = append(ids, f.nextID)
	}
	return ids, nil
}

func (f *sharpenFake) UpdatePendingSummary(ctx context.Context, id int, summary string) (int64, error) {
	if f.status[id] != "pending" {
		return 0, nil
	}
	f.updated = append(f.updated, id)
	f.summaries[id] = summary
	return 1, nil
}

func TestRefreshCurationCandidate(t *testing.T) {
	st := newSharpenFake(t)
	st.status[1] = "pending"
	st.status[2] = "active"
	n, err := RefreshCurationCandidate(context.Background(), st, 1, 7, "2026-12-18")
	if err != nil {
		t.Fatalf("pending 갱신 실패: %v", err)
	}
	if n != 1 {
		t.Fatalf("갱신 행=%d, want 1", n)
	}
	if !strings.Contains(st.summaries[1], "7") || !strings.Contains(st.summaries[1], "2026-12-18") {
		t.Fatalf("summary=%q, want count·최신 관측일 인코딩", st.summaries[1])
	}
	n, err = RefreshCurationCandidate(context.Background(), st, 2, 9, "2026-12-18")
	if err != nil {
		t.Fatalf("active 거부가 에러로 전파됨: %v", err)
	}
	if n != 0 {
		t.Fatalf("active 갱신 행=%d, want 0(거부)", n)
	}
	if _, ok := st.summaries[2]; ok {
		t.Fatalf("active summary 갱신됨: %q", st.summaries[2])
	}
	n, err = RefreshCurationCandidate(context.Background(), st, 99, 5, "2026-12-18")
	if err != nil || n != 0 {
		t.Fatalf("부재 id no-op 위반: (%d, %v), want (0, nil)", n, err)
	}
}

func TestLandCurationSubCandidate(t *testing.T) {
	st := newSharpenFake(t)
	rec := map[string]any{
		"source": "hook", "claim": "event", "subpattern": "릴리스 게이트",
		"topics": []string{"릴리스 게이트 확인", "릴리스 게이트 절차"},
		"count":  3, "evidence": []int{41, 42}, "parent_id": 77,
	}
	id1, err := LandCurationSubCandidate(context.Background(), st, rec)
	if err != nil || id1 < 1 {
		t.Fatalf("첫 적립 실패: %v", err)
	}
	if len(st.rows) != 1 {
		t.Fatalf("적립 %d건, want 1", len(st.rows))
	}
	row := st.rows[0]
	if row["topic"] != "캡처 정책: hook event — 릴리스 게이트" {
		t.Fatalf("topic=%v, want 세분류 토픽", row["topic"])
	}
	if row["status"] != "pending" || row["claim"] != "decision" {
		t.Fatalf("status/claim=%v/%v, want pending/decision", row["status"], row["claim"])
	}
	pay, ok := row["payload"].(map[string]any)
	if !ok {
		t.Fatalf("payload 부재: %v", row["payload"])
	}
	if pay["subpattern"] != "릴리스 게이트" || pay["parent_id"] != 77 {
		t.Fatalf("subpattern/parent_id=%v/%v, want 릴리스 게이트/77", pay["subpattern"], pay["parent_id"])
	}
	if len(st.linkInserts) != 0 {
		t.Fatalf("relation 자동 첨부 금지 위반: %v", st.linkInserts)
	}
	rec["topics"] = []string{"릴리스 게이트 확인", "릴리스 게이트 절차", "릴리스 게이트 서명"}
	rec["count"] = 6
	id2, _ := LandCurationSubCandidate(context.Background(), st, rec)
	if id2 != id1 {
		t.Fatalf("멱등 위반: %d vs %d(topics·count 변화에 재적립 없음)", id2, id1)
	}
	if len(st.rows) != 1 {
		t.Fatalf("재적립 %d건, want 1", len(st.rows))
	}
}

func TestLandCurationSubCandidateHashDistinctFromParent(t *testing.T) {
	subSt := newSharpenFake(t)
	if _, err := LandCurationSubCandidate(context.Background(), subSt, map[string]any{
		"source": "hook", "claim": "event", "subpattern": "릴리스 게이트",
		"topics": []string{}, "count": 3, "evidence": nil, "parent_id": 77,
	}); err != nil {
		t.Fatalf("파생 적립 실패: %v", err)
	}
	parentSt := newSharpenFake(t)
	if _, err := LandCurationCandidate(context.Background(), parentSt, map[string]any{
		"source": "hook", "claim": "event", "count": 3, "evidence": nil, "proposal": "데모",
	}); err != nil {
		t.Fatalf("부모 적립 실패: %v", err)
	}
	hSub, _ := subSt.rows[0]["content_hash"].(string)
	hParent, _ := parentSt.rows[0]["content_hash"].(string)
	if hSub == "" || hSub == hParent {
		t.Fatalf("subpattern 해시 미포함: sub=%q parent=%q", hSub, hParent)
	}
}
