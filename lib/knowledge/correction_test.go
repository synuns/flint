package knowledge

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func scriptRegexLiteral(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../flint-plugin/hooks/correction_filter.sh")
	if err != nil {
		t.Fatalf("스크립트 읽기 실패: %v", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "regex='") && strings.HasSuffix(line, "'") {
			return strings.TrimSuffix(strings.TrimPrefix(line, "regex='"), "'")
		}
	}
	t.Fatal("correction_filter.sh에 regex= 리터럴 없음")
	return ""
}

func TestCorrectionPatternInSyncWithScript(t *testing.T) {
	got := scriptRegexLiteral(t)
	if got != CorrectionPattern {
		t.Errorf("패턴 드리프트: script=%q go=%q", got, CorrectionPattern)
	}
}

func TestCorrectionPatternCoversEightPhrases(t *testing.T) {
	re := regexp.MustCompile("(?i)" + CorrectionPattern)
	for _, phrase := range []string{
		"그게 아니라 이 방향이야",
		"아까 말 틀렸어",
		"그거 아니야",
		"다시 해줘",
		"actually the gate runs first",
		"no, the budget wins",
		"that's wrong",
		"correction: the flag defaults to dry-run",
	} {
		if !re.MatchString(phrase) {
			t.Errorf("패턴이 %q 미매치", phrase)
		}
	}
	if re.MatchString("no matching phrase here") {
		t.Error("패턴이 무관 문장 오탐")
	}
}
