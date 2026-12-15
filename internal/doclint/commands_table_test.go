package doclint

import (
	"regexp"
	"sort"
	"strings"
	"testing"

	_ "github.com/synuns/flint/lib/cli"
	"github.com/synuns/flint/lib/mcp"
	"github.com/synuns/flint/lib/wire"
)

var tableCmdRe = regexp.MustCompile("(?m)^\\| `flint ([a-z][a-z-]*)")

func diffNames(t *testing.T, label string, got, want map[string]bool) {
	t.Helper()
	var missing, extra []string
	for name := range want {
		if !got[name] {
			missing = append(missing, name)
		}
	}
	for name := range got {
		if !want[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if len(missing) > 0 {
		t.Errorf("%s 표에 없는 등록 커맨드: %s", label, strings.Join(missing, ", "))
	}
	if len(extra) > 0 {
		t.Errorf("%s 표의 미등록(또는 훅 전용) 커맨드: %s", label, strings.Join(extra, ", "))
	}
}

func TestCommandTableMatchesRegistry(t *testing.T) {
	registered := map[string]bool{}
	for _, name := range wire.Registered() {
		if wire.HiddenFromUsage(name) {
			continue
		}
		registered[name] = true
	}
	if len(registered) < 10 {
		t.Fatalf("등록 커맨드 %d종 — cli init 부작용 임포트 깨짐", len(registered))
	}
	for _, p := range []string{"../README.md", "../README.ko.md"} {
		doc := docStr(t, p)
		if !strings.Contains(doc, "docs/contracts/cli.md") {
			t.Errorf("%s가 CLI 계약으로 명령을 넘기지 않음", p)
		}
		if tableCmdRe.MatchString(doc) {
			t.Errorf("%s에 커맨드 표가 남아 있음", p)
		}
	}
}

var skillToolRe = regexp.MustCompile("flint_[a-z_]+")

func TestSkillToolListMatchesMCP(t *testing.T) {
	want := map[string]bool{}
	for _, td := range mcp.ToolsManifest() {
		want[td.Name] = true
	}
	if len(want) != 6 {
		t.Fatalf("mcp 도구 %d종 — 6종 계약 위반(도구맵 확장 시 가드 갱신)", len(want))
	}
	got := map[string]bool{}
	for _, name := range skillToolRe.FindAllString(docStr(t, "../flint-plugin/skills/flint/SKILL.md"), -1) {
		got[name] = true
	}
	diffNames(t, "SKILL.md 도구", got, want)
}
