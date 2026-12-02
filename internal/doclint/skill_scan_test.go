package doclint

import (
	"regexp"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/wire"
)

var skillCmdMentionRe = regexp.MustCompile("`flint ([a-z][a-z-]*)`")
var skillSourceVocabRe = regexp.MustCompile(`--source ([a-z_|]+)`)
var sourceRegistryLineRe = regexp.MustCompile(`var sourceRegistry = \[\]string\{([^}]*)\}`)

func sourceRegistryFromCode(t *testing.T) map[string]bool {
	t.Helper()
	m := sourceRegistryLineRe.FindStringSubmatch(read(t, "../lib/knowledge/write.go"))
	if m == nil {
		t.Fatal("lib/knowledge/write.go에 sourceRegistry 슬라이스 없음")
	}
	set := map[string]bool{}
	for _, part := range strings.Split(m[1], ",") {
		s := strings.Trim(strings.TrimSpace(part), `"`)
		if s != "" {
			set[s] = true
		}
	}
	if len(set) < 5 {
		t.Fatalf("sourceRegistry 파생 실패 — %v", set)
	}
	return set
}

func TestDoclintScansSkill(t *testing.T) {
	skill := docStr(t, "../flint-plugin/skills/flint/SKILL.md")

	registered := map[string]bool{}
	for _, name := range wire.Registered() {
		registered[name] = true
	}
	if len(registered) < 10 {
		t.Fatalf("등록 커맨드 %d종 — cli init 부작용 임포트 깨짐", len(registered))
	}
	mentions := skillCmdMentionRe.FindAllStringSubmatch(skill, -1)
	if len(mentions) < 10 {
		t.Fatalf("SKILL.md 커맨드 언급 %d건 — 스캔 부재·포맷 파손 의심", len(mentions))
	}
	for _, m := range mentions {
		if !registered[m[1]] {
			t.Errorf("SKILL.md의 `flint %s`은 등록 커맨드 아님 — 낡은 명령명", m[1])
		}
	}

	want := sourceRegistryFromCode(t)
	got := map[string]bool{}
	for _, m := range skillSourceVocabRe.FindAllStringSubmatch(skill, -1) {
		for _, s := range strings.Split(m[1], "|") {
			got[s] = true
		}
	}
	if len(got) < 5 {
		t.Fatalf("SKILL.md --source 어휘 %d종 — 스캔 부재·포맷 파손 의심", len(got))
	}
	for src := range got {
		if !want[src] {
			t.Errorf("SKILL.md --source 어휘의 미등록 항목 %q", src)
		}
	}
}
