package ops

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

func responsiveMediaBlock(t *testing.T, css, query string) string {
	t.Helper()
	start := strings.Index(css, query)
	if start < 0 {
		t.Fatalf("미디어쿼리 %q 없음", query)
	}
	open := strings.Index(css[start:], "{")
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

func responsiveFixture(t *testing.T, port int) http.Handler {
	t.Helper()
	if os.Getenv("SUPERLITE_REAL") != "1" {
		savedCollect := collectReportFn
		savedHandshake := dbHandshakeFn
		t.Cleanup(func() {
			collectReportFn = savedCollect
			dbHandshakeFn = savedHandshake
		})
		collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
			return fakeServeOutput(), nil
		}
		dbHandshakeFn = func(ctx context.Context, st wire.Store) (db.EngineInfo, error) {
			return db.EngineInfo{Kind: "doltgres", Version: "1.32.0"}, nil
		}
	}
	s := newServeTestServer(t, 7, port)
	return s.Handler()
}

func responsiveGet(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	rec := serveHTMLGet(t, h, path)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
	}
	return rec.Body.String()
}

func responsiveAllMediaBlocks(t *testing.T, css, query string) string {
	t.Helper()
	var b strings.Builder
	out := css
	for {
		idx := strings.Index(out, query)
		if idx < 0 {
			break
		}
		block := responsiveMediaBlock(t, out, query)
		b.WriteString(block)
		out = out[:idx] + out[idx+len(block):]
	}
	if b.Len() == 0 {
		t.Fatalf("미디어쿼리 %q 없음", query)
	}
	return b.String()
}

func responsiveGetCascadeCSS(t *testing.T, h http.Handler) string {
	t.Helper()
	var b strings.Builder
	for _, name := range cssCascadeFiles {
		b.WriteString(responsiveGet(t, h, "/assets/"+name))
		b.WriteString("\n")
	}
	return b.String()
}

func TestServeResponsiveCSSAsset(t *testing.T) {
	css := responsiveGetCascadeCSS(t, responsiveFixture(t, 17520))
	for _, query := range []string{"@media (max-width: 768px)", "@media (max-width: 390px)"} {
		block := responsiveAllMediaBlocks(t, css, query)
		if !strings.Contains(block, ".panel-grid") {
			t.Errorf("%s 블록에 .panel-grid 규칙 없음", query)
		}
	}
	tablet := responsiveAllMediaBlocks(t, css, "@media (max-width: 768px)")
	if !strings.Contains(tablet, `"recall approval"`) || !strings.Contains(tablet, `"token token"`) {
		t.Error("태블릿 패널 배치(회상+승인 2열·토큰 경제 하단)가 서빙 CSS에 없음")
	}
	mobile := responsiveAllMediaBlocks(t, css, "@media (max-width: 390px)")
	if !strings.Contains(mobile, `"recall"`) || !strings.Contains(mobile, `"approval"`) {
		t.Error("모바일 패널 세로 스택이 서빙 CSS에 없음")
	}
}

func TestServeResponsiveMarkupAnchors(t *testing.T) {
	body := responsiveGet(t, responsiveFixture(t, 17521), "/")
	for _, anchor := range []string{
		`class="panel-grid"`,
		`data-area="recall-quality"`,
		`data-area="token-economy"`,
		`data-area="approval"`,
		`class="panel-head"`,
		`class="panel-metab mono"`,
		`class="hero-stats"`,
		`class="tab-bar"`,
		`for="flint-tab-maintain"`,
		`for="flint-tab-ops"`,
	} {
		if !strings.Contains(body, anchor) {
			t.Errorf("반응형 앵커 마크업 누락: %s", anchor)
		}
	}
	if strings.Contains(body, `pending-row-id`) {
		for _, anchor := range []string{`vb vb--`, `pbtn pbtn--approve`, `pbtn pbtn--hold`} {
			if !strings.Contains(body, anchor) {
				t.Errorf("승인 행 앵커 마크업 누락: %s", anchor)
			}
		}
	}
}

func TestServeResponsiveAlertMarkup(t *testing.T) {
	h := responsiveFixture(t, 17522)
	body := responsiveGet(t, h, "/")
	if !strings.Contains(body, `hero-banner is-alert`) {
		t.Error("진단 있음에도 hero-banner is-alert 변주 미출력")
	}
	if !strings.Contains(body, `badge badge--alert`) {
		t.Error("경보 배지(badge--alert) 미출력")
	}
	css := responsiveGetCascadeCSS(t, h)
	for _, sel := range []string{
		".hero .hero-banner.is-alert",
		".hero .hero-stat.is-alert",
		".badge.is-alert",
		".card.is-alert",
	} {
		if !strings.Contains(css, sel) {
			t.Errorf("경보 톤 선택자 %s 가 CSS에 없음", sel)
		}
	}
}
