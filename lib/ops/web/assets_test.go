package web

import (
	"os"
	"strings"
	"testing"
)

var cssCascadeFiles = []string{
	"tokens.css",
	"base.css",
	"components/topbar.css",
	"components/hero.css",
	"components/loop-band.css",
	"components/grass.css",
	"components/panels.css",
	"components/tabs.css",
	"components/graph.css",
	"components/settings.css",
}

func readCSSFile(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("CSS 파일 %s 읽기 실패: %v", name, err)
	}
	return string(raw)
}

func loadCascadeCSS(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	for _, name := range cssCascadeFiles {
		b.WriteString(readCSSFile(t, name))
		b.WriteString("\n")
	}
	return b.String()
}

func TestAssetsSplitFilesExist(t *testing.T) {
	for _, name := range cssCascadeFiles {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Errorf("분리 CSS 파일 %s 없음: %v", name, err)
			continue
		}
		if name == "components/settings.css" {
			continue
		}
		if len(raw) == 0 {
			t.Errorf("분리 CSS 파일 %s 비어 있음", name)
		}
	}
	if _, err := os.Stat("basecoat.css"); err == nil {
		t.Error("구판 통합 basecoat.css 잔존 — 분리 완료 후 제거되어야 함")
	}
}

func TestTokensCSSOnlyVariables(t *testing.T) {
	css := readCSSFile(t, "tokens.css")
	rest := css
	for _, block := range []string{":root {", "[data-theme=\"dark\"] {"} {
		if !strings.Contains(rest, block) {
			t.Errorf("tokens.css에 %s 블록 없음", block)
		}
		rest = removeRuleBlock(t, rest, block)
	}
	if strings.TrimSpace(rest) != "" {
		t.Errorf("tokens.css에 변수 외 규칙 잔존: %q", strings.TrimSpace(rest))
	}
}

func removeRuleBlock(t *testing.T, css, selector string) string {
	t.Helper()
	idx := strings.Index(css, selector)
	if idx < 0 {
		return css
	}
	open := strings.Index(css[idx:], "{")
	depth := 0
	for i := idx + open; i < len(css); i++ {
		switch css[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[:idx] + css[i+1:]
			}
		}
	}
	t.Fatalf("선택자 %q 블록 닫는 중괄호 없음", selector)
	return css
}

func TestBaseCSSGlobalUtilities(t *testing.T) {
	css := readCSSFile(t, "base.css")
	for _, sel := range []string{
		"box-sizing",
		"body {",
		".card {",
		".chip {",
		".chip--on",
		".btn {",
		".badge {",
		".badge--alert",
		".card.is-alert",
		".badge.is-alert",
	} {
		if !strings.Contains(css, sel) {
			t.Errorf("base.css 전역 유틸 %q 없음", sel)
		}
	}
	for _, comp := range []string{
		".topbar",
		".hero",
		".loop-",
		".panel-",
		"tab-bar",
		".heat-",
		".tooltip",
	} {
		if strings.Contains(css, comp) {
			t.Errorf("base.css에 컴포넌트 고유 선택자 %q 존재 — components/로 이동해야 함", comp)
		}
	}
}

func TestComponentFilesOwnSelectors(t *testing.T) {
	cases := []struct {
		file string
		sels []string
	}{
		{"components/topbar.css", []string{".topbar {", ".db-popover", ".db-row.is-current", ".topbar #db-chip", ".poll-secs"}},
		{"components/hero.css", []string{".hero {", ".hero .hero-banner.is-warn", ".hero-headline code", ".hero .hero-stat.is-alert"}},
		{"components/loop-band.css", []string{".band {", ".loop-pipeline", ".loop-stage-btn", ".loop-return", ".loop-help"}},
		{"components/grass.css", []string{".heat-c", ".band .heat-foot", ".band .heat-controls button + button"}},
		{"components/panels.css", []string{".panel-grid", ".panel-head", ".pending-row", "section.panels", ".pending-wide-hint"}},
		{"components/tabs.css", []string{"#flint-tabs .tab-bar .badge", "section.tabs[data-slot]", "input#flint-tab-health:checked"}},
		{"components/graph.css", []string{".tooltip"}},
	}
	for _, tc := range cases {
		css := readCSSFile(t, tc.file)
		for _, sel := range tc.sels {
			if !strings.Contains(css, sel) {
				t.Errorf("%s에 선택자 %q 없음", tc.file, sel)
			}
		}
	}
}

func TestHeadLinkCascadeOrder(t *testing.T) {
	raw, err := os.ReadFile("../serve_page.tmpl.html")
	if err != nil {
		t.Fatalf("serve_page.tmpl.html 읽기 실패: %v", err)
	}
	page := string(raw)
	if strings.Contains(page, "/assets/basecoat.css") {
		t.Error("head에 구판 /assets/basecoat.css 링크 잔존")
	}
	wantOrder := append([]string{"/assets/tokens.css", "/assets/base.css"},
		"/assets/components/topbar.css",
		"/assets/components/hero.css",
		"/assets/components/loop-band.css",
		"/assets/components/grass.css",
		"/assets/components/panels.css",
		"/assets/components/tabs.css",
		"/assets/components/graph.css",
		"/assets/components/settings.css",
	)
	last := -1
	for _, href := range wantOrder {
		idx := strings.Index(page, href)
		if idx < 0 {
			t.Errorf("head에 %s 링크 없음", href)
			continue
		}
		if idx < last {
			t.Errorf("head 링크 순서 위반: %s가 이전 링크보다 앞에 있음", href)
		}
		last = idx
	}
}
