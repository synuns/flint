package knowledge

import (
	"context"
	"strings"
	"testing"
)

func TestValidateProcedureContract(t *testing.T) {
	ok := map[string]any{"claim": "procedure", "trigger": "릴리스 전", "steps": "게이트 확인", "guards": "서명 누락 주의"}
	if err := validateProcedureContract(ok); err != nil {
		t.Fatalf("충족 계약 거부: %v", err)
	}
	if err := validateProcedureContract(map[string]any{"claim": "procedure", "stub": true}); err != nil {
		t.Fatalf("stub 후보 거부: %v", err)
	}
	if err := validateProcedureContract(map[string]any{"claim": "procedure"}); err == nil {
		t.Fatal("계약 미충족 통과")
	}
}

type patternHashFake struct {
	*fakeStore
	taskHash string
	sessions []string
}

func (f *patternHashFake) LatestOpenTaskHash(ctx context.Context, session string) (string, error) {
	f.sessions = append(f.sessions, session)
	return f.taskHash, nil
}

func TestPatternSourceDefaults(t *testing.T) {
	f := &patternHashFake{fakeStore: &fakeStore{}, taskHash: "e3b0c0"}
	in := `{"topic":"데모 릴리스 절차","summary":"릴리스 전 게이트 확인","claim":"procedure",` +
		`"trigger":"릴리스 전","steps":"게이트 확인","guards":"서명 누락 주의","session_label":"s-1"}`
	out, code := run(t, f, []string{"knowledge", "--source", "pattern"}, in)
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
	if !strings.Contains(tags, "pattern") {
		t.Fatalf("tags=%q, want pattern 부착", tags)
	}
	pay, ok := rec["payload"].(map[string]any)
	if !ok {
		t.Fatalf("payload 부재: %v", rec["payload"])
	}
	if pay["task_hash"] != "e3b0c0" {
		t.Fatalf("payload.task_hash=%v, want 자동 부착(e3b0c0)", pay["task_hash"])
	}
	for _, k := range []string{"trigger", "steps", "guards"} {
		if _, ok := pay[k]; !ok {
			t.Fatalf("payload에 %s 키 없음: %v", k, pay)
		}
	}
	if len(f.sessions) != 1 || f.sessions[0] != "s-1" {
		t.Fatalf("조회 세션=%v, want [s-1](session_label 우선)", f.sessions)
	}
}

func TestPatternWriteContractGate(t *testing.T) {
	f := &fakeStore{}
	in := `{"topic":"데모 절차","summary":"계약 미충족","claim":"procedure","trigger":"릴리스 전"}`
	out, code := run(t, f, []string{"knowledge", "--source", "pattern"}, in)
	if code != 3 {
		t.Fatalf("exit=%d, want 3(계약 미충족); out=%s", code, out)
	}
	if len(f.inserted) != 0 {
		t.Fatalf("미충족 write가 삽입됨: %v", f.inserted)
	}
}

func TestLandPatternCandidate(t *testing.T) {
	f := &fakeStore{}
	id, err := LandPatternCandidate(context.Background(), f, map[string]any{
		"task": "릴리스 게이트 확인", "task_hash": "e3b0", "instances": 3, "evidence": []string{},
	})
	if err != nil {
		t.Fatalf("적립 실패: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id=%d, want 양수", id)
	}
	if len(f.inserted) != 1 {
		t.Fatalf("삽입 %d건, want 1", len(f.inserted))
	}
	rec := f.inserted[0]
	if !strings.HasPrefix(rec["topic"].(string), "절차 후보: 릴리스 게이트 확인") {
		t.Fatalf("topic=%v, want 절차 후보 접두", rec["topic"])
	}
	if rec["status"] != "pending" || rec["claim"] != "procedure" {
		t.Fatalf("status/claim=%v/%v, want pending/procedure", rec["status"], rec["claim"])
	}
	if rec["confidence"] != 0.6 {
		t.Fatalf("confidence=%v, want 0.6", rec["confidence"])
	}
	pay, ok := rec["payload"].(map[string]any)
	if !ok {
		t.Fatalf("payload 부재: %v", rec["payload"])
	}
	if pay["stub"] != true || pay["task_hash"] != "e3b0" {
		t.Fatalf("payload stub/task_hash=%v/%v, want true/e3b0", pay["stub"], pay["task_hash"])
	}
	ev, ok := pay["evidence"].(map[string]any)
	if !ok || ev["instances"] != 3 {
		t.Fatalf("evidence=%v, want instances=3", pay["evidence"])
	}
}

func TestLandPatternCandidateHashStable(t *testing.T) {
	f3 := &fakeStore{}
	if _, err := LandPatternCandidate(context.Background(), f3, map[string]any{
		"task": "릴리스 게이트 확인", "task_hash": "e3b0", "instances": 3, "evidence": []string{"a"},
	}); err != nil {
		t.Fatalf("적립 실패: %v", err)
	}
	f5 := &fakeStore{}
	if _, err := LandPatternCandidate(context.Background(), f5, map[string]any{
		"task": "릴리스 게이트 확인", "task_hash": "e3b0", "instances": 5,
		"evidence": []string{"a", "b", "c"},
	}); err != nil {
		t.Fatalf("적립 실패: %v", err)
	}
	h3, _ := f3.inserted[0]["content_hash"].(string)
	h5, _ := f5.inserted[0]["content_hash"].(string)
	if h3 == "" || h3 != h5 {
		t.Fatalf("content_hash=%q vs %q — evidence가 해시에 유입되면 안 됨", h3, h5)
	}
	fDup := &fakeStore{exists: true}
	id, err := LandPatternCandidate(context.Background(), fDup, map[string]any{
		"task": "릴리스 게이트 확인", "task_hash": "e3b0", "instances": 7, "evidence": nil,
	})
	if err != nil {
		t.Fatalf("중복 skip 실패: %v", err)
	}
	if id != 0 || len(fDup.inserted) != 0 {
		t.Fatalf("중복 시 skip — id=%d·삽입=%d, want 0·0", id, len(fDup.inserted))
	}
}

func TestNonPatternSourceProcedureExempt(t *testing.T) {
	for _, src := range []string{"manual", "hook", "vault_digest"} {
		f := &fakeStore{}
		in := `{"topic":"데모 회고 절차","summary":"retrospect 계열 회고 기록","claim":"procedure","confidence":0.9}`
		out, code := run(t, f, []string{"knowledge", "--source", src}, in)
		if code != 0 {
			t.Fatalf("%s exit=%d, want 0(계약 강제는 pattern 채널 전용); out=%s", src, code, out)
		}
		if len(f.inserted) != 1 {
			t.Fatalf("%s 삽입 %d건, want 1", src, len(f.inserted))
		}
	}
}

func TestPatternConfidenceClamp(t *testing.T) {
	f := &fakeStore{}
	in := `{"topic":"데모 절차","summary":"명시 confidence","claim":"procedure",` +
		`"trigger":"릴리스 전","steps":"게이트 확인","guards":"서명 누락 주의","confidence":0.9}`
	out, code := run(t, f, []string{"knowledge", "--source", "pattern"}, in)
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	if got := f.inserted[0]["confidence"]; got != 0.79 {
		t.Fatalf("confidence=%v, want 0.79(클램프)", got)
	}
}

func TestPatternSessionFlagFallback(t *testing.T) {
	f := &patternHashFake{fakeStore: &fakeStore{}, taskHash: "e3b0c0"}
	in := `{"topic":"데모 릴리스 절차","summary":"릴리스 전 게이트 확인","claim":"procedure",` +
		`"trigger":"릴리스 전","steps":"게이트 확인","guards":"서명 누락 주의"}`
	out, code := run(t, f, []string{"knowledge", "--source", "pattern", "--session", "s-flag"}, in)
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	if len(f.sessions) != 1 || f.sessions[0] != "s-flag" {
		t.Fatalf("조회 세션=%v, want [s-flag](--session 폴백)", f.sessions)
	}
	pay, ok := f.inserted[0]["payload"].(map[string]any)
	if !ok || pay["task_hash"] != "e3b0c0" {
		t.Fatalf("payload.task_hash=%v, want e3b0c0", f.inserted[0]["payload"])
	}
}

func TestPatternSuggestedClaimContractGate(t *testing.T) {
	t.Run("제안 claim은 계약 게이트 우회 불가", func(t *testing.T) {
		f := &fakeStore{}
		in := `{"topic":"데모 릴리스 절차","summary":"게이트 미충족"}`
		out, code := run(t, f, []string{"knowledge", "--source", "pattern"}, in)
		if code != 3 {
			t.Fatalf("exit=%d, want 3(제안 claim에도 게이트); out=%s", code, out)
		}
		if len(f.inserted) != 0 {
			t.Fatalf("미충족 write가 삽입됨: %v", f.inserted)
		}
	})
	t.Run("제안 claim 충족 시 3키 패킹·pending 강등", func(t *testing.T) {
		f := &fakeStore{}
		in := `{"topic":"데모 릴리스 절차","summary":"릴리스 전 게이트 확인",` +
			`"trigger":"릴리스 전","steps":"게이트 확인","guards":"서명 누락 주의"}`
		out, code := run(t, f, []string{"knowledge", "--source", "pattern"}, in)
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		if len(f.inserted) != 1 {
			t.Fatalf("삽입 %d건, want 1", len(f.inserted))
		}
		rec := f.inserted[0]
		if rec["claim"] != "procedure" {
			t.Fatalf("claim=%v, want procedure(제안)", rec["claim"])
		}
		if rec["status"] != "pending" {
			t.Fatalf("status=%v, want pending(제안 claim 강등)", rec["status"])
		}
		pay, ok := rec["payload"].(map[string]any)
		if !ok {
			t.Fatalf("payload 부재: %v", rec["payload"])
		}
		for _, k := range []string{"trigger", "steps", "guards"} {
			if _, ok := pay[k]; !ok {
				t.Fatalf("payload에 %s 없음(3키 삭제): %v", k, pay)
			}
			if _, ok := rec[k]; ok {
				t.Fatalf("최상위 %s 잔존: %v", k, rec)
			}
		}
	})
}
