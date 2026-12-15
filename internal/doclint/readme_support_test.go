package doclint

import (
	"os"
	"strings"
	"testing"
)

func TestV09ReadmeAdapterDocs(t *testing.T) {
	harnesses := []string{"codex", "gemini", "copilot", "opencode", "cursor"}
	for _, readme := range []string{"../README.md", "../README.ko.md"} {
		doc := read(t, readme)
		if !strings.Contains(doc, "(docs/adapters/)") {
			t.Errorf("%s에 어댑터 문서 링크 없음 — 하니스 나열 대신 디렉터리 링크 구조", readme)
		}
		for _, h := range harnesses {
			link := "docs/adapters/" + h + ".md"
			if _, err := os.Stat(docPath(link)); err != nil {
				t.Errorf("어댑터 문서 부재: %s", link)
			}
		}
	}
}