package web

import (
	"os"
	"strings"
	"testing"
)

func loadBasecoatCSS(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("basecoat.css")
	if err != nil {
		t.Fatalf("basecoat.css 읽기 실패: %v", err)
	}
	return string(raw)
}

func mediaBlock(t *testing.T, css, query string) string {
	t.Helper()
	start := strings.Index(css, query)
	if start < 0 {
		t.Fatalf("미디어쿼리 %q 없음", query)
	}
	open := strings.Index(css[start:], "{")
	if open < 0 {
		t.Fatalf("미디어쿼리 %q 여는 중괄호 없음", query)
	}
	depth := 0
	for i := start + open; i < len(css); i++ {
		switch css[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[start : i+1]
			}
		}
	}
	t.Fatalf("미디어쿼리 %q 닫는 중괄호 없음", query)
	return ""
}

func TestBasecoatAlertTokens(t *testing.T) {
	css := loadBasecoatCSS(t)
	for _, tok := range []string{
		"--alert-bg: #FBEDE9",
		"--alert-line: #E8C5BC",
		"--alert-dot: #B3261E",
		"--alert-muted: #8A4A3A",
		"--alert-accent: #9A3F2E",
	} {
		if !strings.Contains(css, tok) {
			t.Errorf("라이트 alert 토큰 누락: %s", tok)
		}
	}
	for _, tok := range []string{
		"--alert-bg: #3B201B",
		"--alert-line: #543029",
		"--alert-dot: #E06A4A",
		"--alert-muted: #D9A08F",
		"--alert-accent: #E8A090",
	} {
		if !strings.Contains(css, tok) {
			t.Errorf("다크 alert 토큰 누락: %s", tok)
		}
	}
}

func TestBasecoatAlertStateClasses(t *testing.T) {
	css := loadBasecoatCSS(t)
	badge := ".badge.is-alert"
	if !strings.Contains(css, badge) {
		t.Errorf("경보 배지 클래스 %s 없음", badge)
	}
	if !strings.Contains(css, "var(--alert-bg)") || !strings.Contains(css, "var(--alert-line)") {
		t.Error("경보 상태 클래스가 alert 토큰을 소비하지 않음")
	}
	cardAlert := ".card.is-alert"
	if !strings.Contains(css, cardAlert) {
		t.Errorf("경보 보더 변조 규칙 %s 없음", cardAlert)
	}
}

func TestBasecoatResponsiveTablet768(t *testing.T) {
	css := loadBasecoatCSS(t)
	block := mediaBlock(t, css, "@media (max-width: 768px)")
	if !strings.Contains(block, ".panel-grid") {
		t.Error("768 블록에 .panel-grid 규칙 없음")
	}
	if !strings.Contains(block, "grid-template-columns: 1fr") {
		t.Error("768 블록에 패널 스택(1열) 규칙 없음")
	}
	if !strings.Contains(block, ".hero") {
		t.Error("768 블록에 .hero 축소 규칙 없음")
	}
}

func TestBasecoatResponsiveMobile390(t *testing.T) {
	css := loadBasecoatCSS(t)
	block := mediaBlock(t, css, "@media (max-width: 390px)")
	for _, sel := range []string{".tabbar", ".hero", ".chip"} {
		if !strings.Contains(block, sel) {
			t.Errorf("390 블록에 %s 규칙 없음", sel)
		}
	}
	if !strings.Contains(block, "flex-wrap: wrap") {
		t.Error("390 블록에 칩 랩 규칙 없음")
	}
}
