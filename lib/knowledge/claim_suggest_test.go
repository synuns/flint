package knowledge

import "testing"

func TestSuggestClaim(t *testing.T) {
	t.Run("test_decision_keywords", func(t *testing.T) {
		cases := []struct {
			topic   string
			summary string
		}{
			{"뷰 정의 단일 소스 계약", ""},
			{"마이그레이션 방향 결정", "세부 내용"},
			{"Chart.js 채택", ""},
			{"전용 엔진 도입", ""},
			{"브랜딩 flint 확정", ""},
			{"single source contract", ""},
			{"decide on storage", ""},
			{"일지", "계약 갱신 완료"},
		}
		for _, c := range cases {
			if got := SuggestClaim(c.topic, c.summary); got != "decision" {
				t.Errorf("SuggestClaim(%q,%q)=%q, want decision", c.topic, c.summary, got)
			}
		}
	})
	t.Run("test_lesson_keywords", func(t *testing.T) {
		cases := []struct {
			topic   string
			summary string
		}{
			{"훅이 bash 3.2에서 깨진다", ""},
			{"OOM 교훈", ""},
			{"디스크 점유 사고", ""},
			{"마이그레이션 실패", ""},
			{"드리프트 재발 방지", ""},
			{"오탐 bounds 주의", ""},
			{"플레이크 대응", ""},
			{"flake in CI", ""},
			{"incident review", ""},
			{"lesson learned", ""},
			{"일지", "그때 실패했음"},
		}
		for _, c := range cases {
			if got := SuggestClaim(c.topic, c.summary); got != "lesson" {
				t.Errorf("SuggestClaim(%q,%q)=%q, want lesson", c.topic, c.summary, got)
			}
		}
	})
	t.Run("test_no_signal_empty", func(t *testing.T) {
		cases := []struct {
			topic   string
			summary string
		}{
			{"일지", ""},
			{"", ""},
			{"주간 회고", "내용 없음"},
			{"memo", "notes only"},
		}
		for _, c := range cases {
			if got := SuggestClaim(c.topic, c.summary); got != "" {
				t.Errorf("SuggestClaim(%q,%q)=%q, want empty", c.topic, c.summary, got)
			}
		}
	})
	t.Run("test_event_never_returned", func(t *testing.T) {
		cases := []struct {
			topic   string
			summary string
		}{
			{"event log", ""},
			{"이벤트 기록", "세션 종료"},
			{"incident 없음", "일지"},
		}
		for _, c := range cases {
			if got := SuggestClaim(c.topic, c.summary); got == "event" {
				t.Errorf("SuggestClaim(%q,%q)=event, must never return event", c.topic, c.summary)
			}
		}
		valid := map[string]bool{"": true, "decision": true, "procedure": true, "lesson": true}
		for _, c := range []string{"결정", "절차", "교훈", "일지", "event", "이벤트"} {
			got := SuggestClaim(c, "")
			if !valid[got] {
				t.Errorf("SuggestClaim(%q)=%q, outside allowed set", c, got)
			}
		}
	})
	t.Run("test_expanded_decision_keywords", func(t *testing.T) {
		cases := []struct {
			topic   string
			summary string
		}{
			{"운영 방침 합의", ""},
			{"일지", "이번 판은 합의로 끝남"},
			{"pilot adopted", ""},
			{"일지", "the encoding is adopted"},
		}
		for _, c := range cases {
			if got := SuggestClaim(c.topic, c.summary); got != "decision" {
				t.Errorf("SuggestClaim(%q,%q)=%q, want decision", c.topic, c.summary, got)
			}
		}
	})
	t.Run("test_expanded_procedure_keywords", func(t *testing.T) {
		cases := []struct {
			topic   string
			summary string
		}{
			{"롤백 경로", ""},
			{"일지", "지정 경로로 복사"},
			{"release steps", ""},
			{"일지", "steps are documented"},
		}
		for _, c := range cases {
			if got := SuggestClaim(c.topic, c.summary); got != "procedure" {
				t.Errorf("SuggestClaim(%q,%q)=%q, want procedure", c.topic, c.summary, got)
			}
		}
	})
	t.Run("test_expanded_lesson_keywords", func(t *testing.T) {
		cases := []struct {
			topic   string
			summary string
		}{
			{"전체 삭제 회피", ""},
			{"일지", "격리로 회피함"},
			{"regression slipped", ""},
			{"일지", "caught a regression"},
		}
		for _, c := range cases {
			if got := SuggestClaim(c.topic, c.summary); got != "lesson" {
				t.Errorf("SuggestClaim(%q,%q)=%q, want lesson", c.topic, c.summary, got)
			}
		}
	})
	t.Run("test_expanded_priority_order", func(t *testing.T) {
		cases := []struct {
			topic string
			want  string
		}{
			{"합의된 절차", "decision"},
			{"adopted runbook", "decision"},
			{"경로 재발", "procedure"},
			{"regression steps", "procedure"},
		}
		for _, c := range cases {
			if got := SuggestClaim(c.topic, ""); got != c.want {
				t.Errorf("우선순위: SuggestClaim(%q)=%q, want %q", c.topic, got, c.want)
			}
		}
	})
	t.Run("priority_and_case", func(t *testing.T) {
		if got := SuggestClaim("계약 절차", ""); got != "decision" {
			t.Errorf("우선순위: got %q, want decision", got)
		}
		if got := SuggestClaim("단계별 교훈", ""); got != "procedure" {
			t.Errorf("우선순위: got %q, want procedure", got)
		}
		if got := SuggestClaim("RUNBOOK", ""); got != "procedure" {
			t.Errorf("대소문자: got %q, want procedure", got)
		}
		if got := SuggestClaim("CONTRACT", ""); got != "decision" {
			t.Errorf("대소문자: got %q, want decision", got)
		}
	})
}
