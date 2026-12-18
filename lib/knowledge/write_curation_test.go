package knowledge

import (
	"context"
	"strings"
	"testing"
)

type curationFake struct {
	*fakeStore
	rows   []map[string]any
	byHash map[string]int
	nextID int
}

func newCurationFake(t *testing.T) *curationFake {
	t.Helper()
	return &curationFake{fakeStore: &fakeStore{}, byHash: map[string]int{}}
}

func (f *curationFake) DupRowByHash(ctx context.Context, hash string) (DupMeta, bool, error) {
	if id, ok := f.byHash[hash]; ok {
		return DupMeta{ID: id, State: "pending"}, true, nil
	}
	return DupMeta{}, false, nil
}

func (f *curationFake) InsertBatch(ctx context.Context, recs []map[string]any) ([]int, error) {
	ids := make([]int, 0, len(recs))
	for _, rec := range recs {
		f.rows = append(f.rows, rec)
		f.nextID++
		if h, ok := rec["content_hash"].(string); ok {
			f.byHash[h] = f.nextID
		}
		ids = append(ids, f.nextID)
	}
	return ids, nil
}

func TestLandCurationCandidateIdempotent(t *testing.T) {
	st := newCurationFake(t)
	rec := map[string]any{"source": "hook", "claim": "event", "count": 4, "evidence": []int{31}, "proposal": "최소 추출 강화"}
	id1, err := LandCurationCandidate(context.Background(), st, rec)
	if err != nil || id1 < 1 {
		t.Fatalf("첫 적립 실패: %v", err)
	}
	rec["count"] = 9
	id2, _ := LandCurationCandidate(context.Background(), st, rec)
	if id2 != id1 {
		t.Fatalf("멱등 위반: %d vs %d", id1, id2)
	}
}

func TestLandCurationCandidatesBatchCommit(t *testing.T) {
	st := newCurationFake(t)
	recs := []map[string]any{
		{"source": "hook", "claim": "event", "count": 4, "evidence": []int{31}, "proposal": "데모 제안 1"},
		{"source": "mcp", "claim": "event", "count": 5, "evidence": []int{41}, "proposal": "데모 제안 2"},
	}
	ids, err := LandCurationCandidates(context.Background(), st, recs)
	if err != nil {
		t.Fatalf("배치 적립: %v", err)
	}
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 2 {
		t.Fatalf("ids=%v, want [1 2]", ids)
	}
	if len(st.rows) != 2 {
		t.Fatalf("삽입 %d건, want 2", len(st.rows))
	}
	if len(st.commits) != 1 {
		t.Fatalf("커밋 %d회, want 1(다중 클러스터 적립 배치)", len(st.commits))
	}
}

func TestLandCurationCandidatesIdempotentMixed(t *testing.T) {
	st := newCurationFake(t)
	first := map[string]any{"source": "hook", "claim": "event", "count": 4, "evidence": []int{31}, "proposal": "데모"}
	if _, err := LandCurationCandidates(context.Background(), st, []map[string]any{first}); err != nil {
		t.Fatalf("첫 적립: %v", err)
	}
	dupRec := map[string]any{"source": "hook", "claim": "event", "count": 9, "evidence": []int{32}, "proposal": "변화"}
	fresh := map[string]any{"source": "mcp", "claim": "event", "count": 3, "evidence": []int{51}, "proposal": "신규"}
	ids, err := LandCurationCandidates(context.Background(), st, []map[string]any{dupRec, fresh})
	if err != nil {
		t.Fatalf("혼합 적립: %v", err)
	}
	if len(ids) != 2 || ids[0] != 1 {
		t.Fatalf("ids=%v, want 멱등 id 1 + 신규", ids)
	}
	if len(st.rows) != 2 {
		t.Fatalf("삽입 누적 %d건, want 2(dup 재적립 없음)", len(st.rows))
	}
	if len(st.commits) != 2 {
		t.Fatalf("커밋 %d회, want 실행당 1커밋 총 2", len(st.commits))
	}
}

func TestSourceTagAttachment(t *testing.T) {
	cases := []struct{ source, tag string }{
		{"hook", "hook"},
		{"mcp", "mcp"},
		{"vault_digest", "vault_digest"},
	}
	for _, c := range cases {
		f := &fakeStore{}
		in := `{"topic":"데모 캡처","summary":"합성 데모 표본 행","claim":"event","confidence":0.7,"tags":["demo"]}`
		out, code := run(t, f, []string{"knowledge", "--source", c.source}, in)
		if code != 0 {
			t.Fatalf("%s exit=%d, want 0; out=%s", c.source, code, out)
		}
		if len(f.inserted) != 1 {
			t.Fatalf("%s 삽입 %d건, want 1", c.source, len(f.inserted))
		}
		tags, _ := f.inserted[0]["tags"].(string)
		if !strings.Contains(tags, ":demo:") {
			t.Fatalf("%s tags=%q, want 기존 demo 태그 보존 병합", c.source, tags)
		}
		if !strings.Contains(tags, ":"+c.tag+":") {
			t.Fatalf("%s tags=%q, want 소스 태그 %q 부착", c.source, tags, c.tag)
		}
	}
}

func TestLandCurationCandidateShape(t *testing.T) {
	st := newCurationFake(t)
	id, err := LandCurationCandidate(context.Background(), st, map[string]any{
		"source": "hook", "claim": "event", "count": 4,
		"evidence": []int{31, 33, 35, 37, 39, 41},
		"proposal": `데모 "최소 추출" 강화 — 개행\n포함`,
	})
	if err != nil {
		t.Fatalf("적립 실패: %v", err)
	}
	if id != 1 {
		t.Fatalf("id=%d, want 1", id)
	}
	if len(st.rows) != 1 {
		t.Fatalf("적립 %d건, want 1", len(st.rows))
	}
	rec := st.rows[0]
	if rec["topic"] != "캡처 정책: hook event" {
		t.Fatalf("topic=%v, want 캡처 정책: hook event", rec["topic"])
	}
	if rec["status"] != "pending" || rec["claim"] != "decision" {
		t.Fatalf("status/claim=%v/%v, want pending/decision", rec["status"], rec["claim"])
	}
	if rec["confidence"] != 0.6 {
		t.Fatalf("confidence=%v, want 0.6", rec["confidence"])
	}
	tags, _ := rec["tags"].(string)
	if !strings.Contains(tags, "curation") {
		t.Fatalf("tags=%q, want curation 부착", tags)
	}
	pay, ok := rec["payload"].(map[string]any)
	if !ok {
		t.Fatalf("payload 부재: %v", rec["payload"])
	}
	axes, _ := pay["axes"].(map[string]any)
	if axes["source"] != "hook" || axes["claim"] != "event" {
		t.Fatalf("axes=%v, want source=hook·claim=event", axes)
	}
	if pay["count"] != 4 {
		t.Fatalf("count=%v, want 4", pay["count"])
	}
	ev, _ := pay["evidence"].([]int)
	if len(ev) != 5 || ev[0] != 31 || ev[4] != 39 {
		t.Fatalf("evidence=%v, want 상한 5·오름차순 [31..39]", pay["evidence"])
	}
	if pay["proposal"] != `데모 "최소 추출" 강화 — 개행\n포함` {
		t.Fatalf("proposal=%q, want 원문 보존(이스케이프 후 원복)", pay["proposal"])
	}
}

func TestCurationSourceDefaults(t *testing.T) {
	f := &fakeStore{}
	in := `{"topic":"데모 캡처 정책","summary":"hook 유입 event형 최소 추출","claim":"decision"}`
	out, code := run(t, f, []string{"knowledge", "--source", "curation"}, in)
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	if len(f.inserted) != 1 {
		t.Fatalf("삽입 %d건, want 1", len(f.inserted))
	}
	rec := f.inserted[0]
	if rec["confidence"] != 0.6 {
		t.Fatalf("confidence=%v, want 0.6(기본값)", rec["confidence"])
	}
	tags, _ := rec["tags"].(string)
	if !strings.Contains(tags, "curation") {
		t.Fatalf("tags=%q, want curation 부착", tags)
	}
}

func TestCurationSourceConfidenceClamp(t *testing.T) {
	f := &fakeStore{}
	in := `{"topic":"데모 캡처 정책","summary":"명시 confidence","claim":"decision","confidence":0.9}`
	out, code := run(t, f, []string{"knowledge", "--source", "curation"}, in)
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	if got := f.inserted[0]["confidence"]; got != 0.79 {
		t.Fatalf("confidence=%v, want 0.79(클램프)", got)
	}
}
