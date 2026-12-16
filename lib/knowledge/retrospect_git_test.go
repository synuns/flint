package knowledge

import (
	"strings"
	"testing"
)

func gitRecord(hash, date, subject, body string) string {
	return hash + "\x1f" + date + "\x1f" + subject + "\x1f" + body
}

func TestParseGitLogKeepsDate(t *testing.T) {
	items := ParseGitLog("\x1eabc1234\x1f2026-11-01\x1ffix: demo parser off-by-one test\x1f본문\n")
	if items[0].Date != "2026-11-01" {
		t.Fatalf("got %q", items[0].Date)
	}
}

func TestParseGitLogEmptyDate(t *testing.T) {
	items := ParseGitLog("\x1eabc1234\x1f\x1ffix: demo parser test\x1f본문\n")
	if len(items) != 1 || items[0].Date != "" {
		t.Fatalf("got %+v", items)
	}
}

func TestParseGitLogClassifies(t *testing.T) {
	log := strings.Join([]string{
		gitRecord("abc1234567", "2026-12-01", "fix: 인코딩 회귀 테스트 추가", "재발 방지 회귀 테스트"),
		gitRecord("def9876543", "2026-12-02", "adr: 저장소 구조 계획 확정", "구조 결정 기록"),
		gitRecord("aaa1112223", "2026-12-03", "runbook: 배포 절차 갱신", "배포 런북 본문"),
		gitRecord("bbb2223334", "2026-12-04", "plan: fix 회귀 테스트 정리", "본문"),
	}, "\x1e")
	got := ParseGitLog(log)
	if len(got) != 4 {
		t.Fatalf("items = %d, want 4", len(got))
	}
	if got[0].Source != "git" || got[0].Claim != "lesson" || got[0].Ref != "git:abc1234" {
		t.Errorf("first = %+v, want Source=git Claim=lesson Ref=git:abc1234", got[0])
	}
	if got[1].Claim != "decision" || got[1].Ref != "git:def9876" {
		t.Errorf("second = %+v, want Claim=decision Ref=git:def9876", got[1])
	}
	if got[2].Claim != "procedure" || got[2].Ref != "git:aaa1112" {
		t.Errorf("third = %+v, want Claim=procedure Ref=git:aaa1112", got[2])
	}
	if got[3].Claim != "lesson" {
		t.Errorf("fourth = %+v, want Claim=lesson (fix+회귀가 plan보다 우선)", got[3])
	}
}

func TestParseGitLogTopicWordsAndSummaryCap(t *testing.T) {
	subject := "fix parser crash add regression test coverage now"
	body := strings.Repeat("가", 200)
	log := gitRecord("abc1234567", "2026-12-01", subject, body)
	got := ParseGitLog(log)
	if len(got) != 1 {
		t.Fatalf("items = %d, want 1", len(got))
	}
	if want := "fix parser crash add regression test"; got[0].Topic != want {
		t.Errorf("Topic = %q, want %q", got[0].Topic, want)
	}
	full := []rune(subject + " " + body)
	if want := string(full[:120]); got[0].Summary != want {
		t.Errorf("Summary rune len = %d, want 120 cap", len([]rune(got[0].Summary)))
	}
}

func TestParseGitLogDropsUnclassified(t *testing.T) {
	log := strings.Join([]string{
		gitRecord("ccc3334445", "2026-12-05", "docs: README 갱신", "문서 본문"),
		gitRecord("ddd4445556", "2026-12-06", "chore: 의존성 정리", "본문"),
		gitRecord("eee5556667", "2026-12-07", "fix: 버그 수정", "본문"),
	}, "\x1e")
	if got := ParseGitLog(log); len(got) != 0 {
		t.Errorf("items = %+v, want empty", got)
	}
}

func TestParseGitLogEmptyFields(t *testing.T) {
	log := strings.Join([]string{
		gitRecord("fff6667778", "2026-12-08", "", "본문 있음"),
		gitRecord("ggg7778889", "2026-12-09", "fix 회귀 테스트 추가", ""),
		"hhh8889990\x1f2026-12-10",
		"",
	}, "\x1e")
	if got := ParseGitLog(log); len(got) != 0 {
		t.Errorf("items = %+v, want empty", got)
	}
}
