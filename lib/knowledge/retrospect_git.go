package knowledge

import "strings"

const (
	gitRecordSep       = "\x1e"
	gitFieldSep        = "\x1f"
	gitSource          = "git"
	gitRefPrefix       = "git:"
	gitTopicMaxWords   = 6
	gitSummaryMaxRunes = 120
	gitRefHashLen      = 7
)

var (
	gitLessonFixTerms  = []string{"fix", "수리"}
	gitLessonTestTerms = []string{"test", "회귀"}
	gitDecisionTerms   = []string{"adr", "계획", "plan"}
	gitProcedureTerms  = []string{"runbook", "런북"}
)

func gitContainsAny(s string, terms []string) bool {
	for _, term := range terms {
		if strings.Contains(s, term) {
			return true
		}
	}
	return false
}

func classifyGitSubject(subject string) string {
	s := strings.ToLower(subject)
	if gitContainsAny(s, gitLessonFixTerms) && gitContainsAny(s, gitLessonTestTerms) {
		return "lesson"
	}
	if gitContainsAny(s, gitDecisionTerms) {
		return "decision"
	}
	if gitContainsAny(s, gitProcedureTerms) {
		return "procedure"
	}
	return ""
}

func gitTopic(subject string) string {
	words := strings.Fields(subject)
	if len(words) > gitTopicMaxWords {
		words = words[:gitTopicMaxWords]
	}
	return strings.Join(words, " ")
}

func gitSummary(subject string, body string) string {
	summary := subject + " " + body
	if runes := []rune(summary); len(runes) > gitSummaryMaxRunes {
		return string(runes[:gitSummaryMaxRunes])
	}
	return summary
}

func ParseGitLog(log string) []SourcedItem {
	var items []SourcedItem
	for _, record := range strings.Split(log, gitRecordSep) {
		fields := strings.SplitN(record, gitFieldSep, 4)
		if len(fields) != 4 {
			continue
		}
		hash, date, subject, body := fields[0], fields[1], fields[2], fields[3]
		if subject == "" || body == "" {
			continue
		}
		claim := classifyGitSubject(subject)
		if claim == "" {
			continue
		}
		if len(hash) > gitRefHashLen {
			hash = hash[:gitRefHashLen]
		}
		items = append(items, SourcedItem{
			Source:  gitSource,
			Ref:     gitRefPrefix + hash,
			Topic:   gitTopic(subject),
			Summary: gitSummary(subject, body),
			Claim:   claim,
			Date:    date,
		})
	}
	return items
}
