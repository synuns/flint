package doclint

import (
	"os"
	"strings"
	"testing"
)

func TestSkillMentionsUsedKnowledge(t *testing.T) {
	b, err := os.ReadFile("../../flint-plugin/skills/flint/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "used_knowledge") {
		t.Fatal("계약 누락")
	}
}
