package doclint

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestReadmeHighlightLinesRemoved(t *testing.T) {
	hl := regexp.MustCompile(`(?m)^> v[0-9]+\.[0-9]+\.[0-9]+ `)
	for _, path := range []string{"../README.md", "../README.ko.md"} {
		raw, err := os.ReadFile(docPath(path))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if lines := hl.FindAllString(string(raw), -1); len(lines) > 0 {
			t.Errorf("%s: 하이라이트 줄 %d건 잔존 — 이력 노출은 Further reading의 changelog 링크로만(0건이 기본)", path, len(lines))
		}
	}
}

func TestReadmeChangelogLinkParityENKO(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"../README.md", "[Full changelog](docs/HISTORY.md)"},
		{"../README.ko.md", "[전체 변경 이력](docs/HISTORY.md)"},
	} {
		s := docStr(t, tc.path)
		if !strings.Contains(s, tc.want) {
			t.Errorf("%s: changelog 링크 부재 — %q", tc.path, tc.want)
		}
	}
}