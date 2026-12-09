package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const assetsDir = "../../dashboard/assets"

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
	raw, err := os.ReadFile(filepath.Join(assetsDir, name))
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
		raw, err := os.ReadFile(filepath.Join(assetsDir, name))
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
	if _, err := os.Stat(filepath.Join(assetsDir, "basecoat.css")); err == nil {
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

func cssBlock(t *testing.T, css, selector string) string {
	t.Helper()
	i := strings.Index(css, selector)
	if i < 0 {
		t.Fatalf("선택자 %q 없음", selector)
	}
	j := strings.Index(css[i:], "}")
	if j < 0 {
		t.Fatalf("선택자 %q 블록 종료 없음", selector)
	}
	return css[i : i+j]
}

func TestHeroHeadlinePencilValues(t *testing.T) {
	css := readCSSFile(t, "components/hero.css")

	headline := cssBlock(t, css, ".hero-headline {")
	for _, decl := range []string{
		"flex-direction: row",
		"gap: 10px",
		"align-items: center",
		"background: #161D19",
		"border-radius: 9px",
		"padding: 10px 14px",
		"border: 1px solid #2E3833",
		"margin: 0",
	} {
		if !strings.Contains(headline, decl) {
			t.Errorf(".hero-headline에 pencil 원본 선언 %q 없음", decl)
		}
	}

	code := cssBlock(t, css, ".hero-headline code {")
	for _, decl := range []string{
		"font-size: 12px",
		"font-weight: normal",
		"color: #C7D2CC",
		"line-height: normal",
	} {
		if !strings.Contains(code, decl) {
			t.Errorf(".hero-headline code에 pencil 원본 선언 %q 없음", decl)
		}
	}
	for _, stale := range []string{"28px", "letter-spacing", "overflow-wrap"} {
		if strings.Contains(code, stale) {
			t.Errorf(".hero-headline code에 이전 라운드 유물 %q 잔존", stale)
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

func TestSpacingPencilValues(t *testing.T) {
	mainBlock := cssBlock(t, readCSSFile(t, "base.css"), "main {")
	for _, decl := range []string{"padding: 28px"} {
		if !strings.Contains(mainBlock, decl) {
			t.Errorf("main에 pencil 원본 선언 %q 없음", decl)
		}
	}
	if strings.Contains(mainBlock, "20px 24px") {
		t.Errorf("main에 이전 패딩 %q 잔존", "20px 24px")
	}

	svg := cssBlock(t, readCSSFile(t, "components/grass.css"), ".heat-card svg {")
	if !strings.Contains(svg, "height: 125px") {
		t.Errorf(".heat-card svg에 height 125px 없음")
	}

	loopCSS := readCSSFile(t, "components/loop-band.css")
	stageBtn := cssBlock(t, loopCSS, ".loop-stage-btn {")
	if !strings.Contains(stageBtn, "padding: 5px 8px") {
		t.Errorf(".loop-stage-btn에 padding 5px 8px 없음")
	}
	if strings.Contains(stageBtn, "10px 12px") {
		t.Errorf(".loop-stage-btn에 이전 패딩 %q 잔존", "10px 12px")
	}
	stageName := cssBlock(t, loopCSS, ".loop-stage-name {")
	if !strings.Contains(stageName, "font-size: 12px") {
		t.Errorf(".loop-stage-name에 font-size 12px 없음")
	}
	stageSub := cssBlock(t, loopCSS, ".loop-stage-sub {")
	for _, decl := range []string{"font-size: 9px", "white-space: nowrap"} {
		if !strings.Contains(stageSub, decl) {
			t.Errorf(".loop-stage-sub에 pencil 원본 선언 %q 없음", decl)
		}
	}
	trans := cssBlock(t, loopCSS, ".loop-pipeline .loop-trans {")
	for _, decl := range []string{"width: 52px", "flex-shrink: 0"} {
		if !strings.Contains(trans, decl) {
			t.Errorf(".loop-trans에 pencil 원본 선언 %q 없음", decl)
		}
	}

	statValue := cssBlock(t, readCSSFile(t, "components/hero.css"), ".hero .hero-stat .stat-value {")
	if !strings.Contains(statValue, "line-height: 1.0") {
		t.Errorf(".stat-value에 line-height 1.0 없음")
	}
}
