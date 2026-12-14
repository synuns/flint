package knowledge

import "strings"

var claimRules = []struct {
	claim    string
	keywords []string
}{
	{"decision", []string{"결정", "계약", "채택", "도입", "확정", "합의", "contract", "decide", "adopted"}},
	{"procedure", []string{"절차", "단계", "방법", "회로", "경로", "runbook", "procedure", "steps"}},
	{"lesson", []string{"교훈", "사고", "실패", "재발", "주의", "깨진", "플레이크", "회피", "lesson", "incident", "flake", "regression"}},
}

func SuggestClaim(topic string, summary string) string {
	text := strings.ToLower(topic + " " + summary)
	for _, rule := range claimRules {
		for _, keyword := range rule.keywords {
			if strings.Contains(text, keyword) {
				return rule.claim
			}
		}
	}
	return ""
}
