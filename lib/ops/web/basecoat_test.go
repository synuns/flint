package web

import (
	"strings"
	"testing"
)

func loadBasecoatCSS(t *testing.T) string {
	t.Helper()
	return loadCascadeCSS(t)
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
	if !strings.Contains(css, "var(--alert-bg)") || !strings.Contains(css, "var(--alert-line)") {
		t.Error("경보 상태 클래스가 alert 토큰을 소비하지 않음")
	}
	cardAlert := ".card.is-alert"
	if !strings.Contains(css, cardAlert) {
		t.Errorf("경보 보더 변조 규칙 %s 없음", cardAlert)
	}
}

func stripMediaBlocks(t *testing.T, css string) string {
	t.Helper()
	out := css
	for _, query := range []string{"@media (max-width: 768px)", "@media (max-width: 390px)"} {
		for {
			idx := strings.Index(out, query)
			if idx < 0 {
				break
			}
			block := mediaBlock(t, out, query)
			out = out[:idx] + out[idx+len(block):]
		}
	}
	return out
}

func allMediaBlocks(t *testing.T, css, query string) string {
	t.Helper()
	var b strings.Builder
	out := css
	for {
		idx := strings.Index(out, query)
		if idx < 0 {
			break
		}
		block := mediaBlock(t, out, query)
		b.WriteString(block)
		out = out[:idx] + out[idx+len(block):]
	}
	if b.Len() == 0 {
		t.Fatalf("미디어쿼리 %q 없음", query)
	}
	return b.String()
}

func TestBasecoatResponsiveTablet768(t *testing.T) {
	css := loadBasecoatCSS(t)
	block := allMediaBlocks(t, css, "@media (max-width: 768px)")
	if !strings.Contains(block, "grid-template-columns: repeat(2, 1fr)") {
		t.Error("768 블록에 2열 그리드 규칙 없음")
	}
	if !strings.Contains(block, `"recall token"`) || !strings.Contains(block, `"approval approval"`) {
		t.Error("768 블록에 패널 영역 배치(회상+토큰 2열·승인 하단 전체 폭) 없음")
	}
	for _, area := range []string{`[data-area="recall-quality"]`, `[data-area="token-economy"]`, `[data-area="approval"]`} {
		if !strings.Contains(block, area) {
			t.Errorf("768 블록에 %s grid-area 규칙 없음", area)
		}
	}
	if !strings.Contains(block, ".hero .hero-stats") || !strings.Contains(block, "repeat(2, 1fr)") {
		t.Error("768 블록에 히어로 스탯 2x2 규칙 없음")
	}
	if !strings.Contains(block, ".tab-bar label") {
		t.Error("768 블록에 Tabs Slim 규칙 없음")
	}
	for _, sel := range []string{".topbar", ".chip", ".btn"} {
		if !strings.Contains(block, sel) {
			t.Errorf("768 블록에 Topbar 축소형(%s) 규칙 없음", sel)
		}
	}
}

func TestBasecoatResponsiveMobile390(t *testing.T) {
	css := loadBasecoatCSS(t)
	block := allMediaBlocks(t, css, "@media (max-width: 390px)")
	for _, sel := range []string{".hero", ".chip"} {
		if !strings.Contains(block, sel) {
			t.Errorf("390 블록에 %s 규칙 없음", sel)
		}
	}
	if !strings.Contains(block, "flex-wrap: wrap") {
		t.Error("390 블록에 칩 랩 규칙 없음")
	}
	if !strings.Contains(block, "flex-direction: column") {
		t.Error("390 블록에 탭 아코디언(세로 스택) 규칙 없음")
	}
	if !strings.Contains(block, `"recall"`) || !strings.Contains(block, `"token"`) || !strings.Contains(block, `"approval"`) {
		t.Error("390 블록에 패널 세로 스택(Chart+Mini+Lg 순서) 규칙 없음")
	}
	if !strings.Contains(block, ".topbar .meta") {
		t.Error("390 블록에 Topbar 최소화(meta 숨김) 규칙 없음")
	}
}

func TestBasecoatDesktopNoRegression(t *testing.T) {
	css := loadBasecoatCSS(t)
	desktop := stripMediaBlocks(t, css)
	if !strings.Contains(desktop, "grid-template-columns: repeat(3, 1fr)") {
		t.Error("데스크톱 .panel-grid 3열 규칙 소실")
	}
	if !strings.Contains(desktop, "grid-template-columns: repeat(4, 1fr)") {
		t.Error("데스크톱 .hero-stats 4열 규칙 소실")
	}
	if !strings.Contains(desktop, ".hero .hero-banner.is-alert") {
		t.Error("데스크톱 경보 배너 규칙 소실")
	}
}

func TestBasecoatAlertToneVariants(t *testing.T) {
	css := loadBasecoatCSS(t)
	if !strings.Contains(css, ".hero .hero-banner.is-alert") {
		t.Error("히어로 진단 배너 경보 변주 규칙 없음")
	}
	banner := mediaBlockAgnostic(t, css, ".hero .hero-banner.is-alert")
	if !strings.Contains(banner, "var(--banner-alert)") {
		t.Error("경보 배너 다크 틴트(#3B201B) 없음 — 상태색은 배경·도트·텍스트만")
	}
	if strings.Contains(banner, "border-left") {
		t.Error("경보 배너 좌측 강조 보더 잔존 — 라운드4 상태색 규칙 위반")
	}
	for _, tok := range []string{"--banner-warn: #3A2D14", "--banner-alert: #3B201B"} {
		if !strings.Contains(css, tok) {
			t.Errorf("배너 상태 틴트 토큰 %s 없음", tok)
		}
	}
	if !strings.Contains(css, ".hero .hero-stat.is-alert") {
		t.Error("히어로 스탯 경보 변주 규칙 없음")
	}
	stat := mediaBlockAgnostic(t, css, ".hero .hero-stat.is-alert")
	if !strings.Contains(stat, "border-color") {
		t.Error("히어로 스탯 경보 보더 없음")
	}
}

func TestBasecoatPanelComponents(t *testing.T) {
	css := loadBasecoatCSS(t)
	for _, sel := range []string{
		".panel-head",
		".panel-foot",
		".pending-rows",
		".pending-row",
		".pending-row--more",
	} {
		if !strings.Contains(css, sel) {
			t.Errorf("패널 컴포넌트 클래스 %s 없음", sel)
		}
	}
	for _, dead := range []string{".chart-box--donut", ".donut-center", ".donut-count"} {
		if strings.Contains(css, dead) {
			t.Errorf("구판 도넛 데드 CSS %s 잔존", dead)
		}
	}
	head := mediaBlockAgnostic(t, css, ".panel-head h2,\n.panel-head .panel-title")
	for _, decl := range []string{"font-size: 14px", "font-weight: 600"} {
		if !strings.Contains(head, decl) {
			t.Errorf(".panel-head 헤드라인 스타일(%s) 없음", decl)
		}
	}
	if !strings.Contains(css, ".panel-metab") || !strings.Contains(mediaBlockAgnostic(t, css, ".panel-metab"), "var(--font-mono)") {
		t.Error("패널 헤드 메타 mono 규칙 없음")
	}
	row := mediaBlockAgnostic(t, css, ".pending-row")
	for _, decl := range []string{"border-radius", "border: 1px solid var(--line)", "display: flex"} {
		if !strings.Contains(row, decl) {
			t.Errorf(".pending-row 행 카드 스타일(%s) 없음", decl)
		}
	}
	if !strings.Contains(css, ".pending-row .pending-row-meta") || !strings.Contains(mediaBlockAgnostic(t, css, ".pending-row .pending-row-meta"), "margin-left: auto") {
		t.Error(".pending-row age 우측 정렬 규칙 없음")
	}
	more := mediaBlockAgnostic(t, css, ".pending-row--more")
	if !strings.Contains(more, "var(--accent)") || !strings.Contains(more, "cursor: pointer") {
		t.Error(".pending-row--more 링크형(+N) 규칙 없음")
	}
}

func TestBasecoatLoopPipeline(t *testing.T) {
	css := loadBasecoatCSS(t)
	for _, sel := range []string{
		".loop-pipeline",
		".loop-stage",
		".loop-stage-btn",
		".loop-stage-head",
		".loop-stage-name",
		".loop-stage-sub",
		".loop-trans",
		".loop-trans-btn",
		".loop-trans-pct",
		".loop-rate-label",
		".loop-reinject",
		".loop-return",
		".loop-reinject-tail",
	} {
		if !strings.Contains(css, sel) {
			t.Errorf("루프 파이프라인 클래스 %s 없음", sel)
		}
	}
	pipeline := mediaBlockAgnostic(t, css, ".loop-pipeline")
	if !strings.Contains(pipeline, "display: flex") || !strings.Contains(pipeline, "gap") {
		t.Error(".loop-pipeline 가로 플렉스 규칙 없음")
	}
	stage := mediaBlockAgnostic(t, css, ".loop-pipeline .loop-stage")
	if !strings.Contains(stage, "flex: 1") {
		t.Error(".loop-stage 균등분할(flex: 1) 규칙 없음")
	}
	head := mediaBlockAgnostic(t, css, ".loop-stage-head")
	if !strings.Contains(head, "flex-direction: row") {
		t.Error(".loop-stage-head 한 줄(가로) 규칙 없음")
	}
	pct := mediaBlockAgnostic(t, css, ".loop-trans-pct")
	for _, decl := range []string{"font-weight: 600", "font-size: 11px"} {
		if !strings.Contains(pct, decl) {
			t.Errorf(".loop-trans-pct 전환율 수치(%s) 없음", decl)
		}
	}
	ret := mediaBlockAgnostic(t, css, ".loop-return")
	if !strings.Contains(ret, "display") || !strings.Contains(ret, "gap") {
		t.Error(".loop-return 여백·정렬 규칙 없음")
	}
	tail := mediaBlockAgnostic(t, css, ".loop-reinject-tail")
	if !strings.Contains(tail, "var(--text-muted)") {
		t.Error(".loop-reinject-tail muted 규칙 없음")
	}
	tablet := allMediaBlocks(t, css, "@media (max-width: 768px)")
	if !strings.Contains(tablet, ".loop-pipeline") || !strings.Contains(tablet, "flex-direction: column") {
		t.Error("768 블록에 루프 파이프라인 세로 스택 규칙 없음")
	}
}

func TestBasecoatTopbarComponents(t *testing.T) {
	css := loadBasecoatCSS(t)
	for _, sel := range []string{
		".btn--icon",
		".brand-mark",
		".pr-row",
		".poll-secs",
	} {
		if !strings.Contains(css, sel) {
			t.Errorf("탑바 컴포넌트 클래스 %s 없음", sel)
		}
	}
	icon := mediaBlockAgnostic(t, css, ".btn--icon")
	for _, decl := range []string{"border-radius: 50%", "width: 34px", "height: 34px"} {
		if !strings.Contains(icon, decl) {
			t.Errorf(".btn--icon 원형 버튼(%s) 없음", decl)
		}
	}
	brand := mediaBlockAgnostic(t, css, ".topbar .brand")
	if !strings.Contains(brand, "font-weight: 600") {
		t.Error(".topbar .brand font-weight 600 아님")
	}
	if strings.Contains(brand, "font-weight: 700") {
		t.Error(".topbar .brand font-weight 700 잔존")
	}
	secs := mediaBlockAgnostic(t, css, ".poll-secs")
	if !strings.Contains(secs, "var(--font-mono)") {
		t.Error(".poll-secs 모노 소형 규칙 없음")
	}
}

func TestBasecoatPopoverComponents(t *testing.T) {
	css := loadBasecoatCSS(t)
	for _, sel := range []string{
		".db-popover",
		".popover-body",
		".caret",
		".chip-dot",
		".brand-name",
	} {
		if !strings.Contains(css, sel) {
			t.Errorf("팝오버 컴포넌트 클래스 %s 없음", sel)
		}
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".db-popover"), "position: relative") {
		t.Error(".db-popover 앵커(상대 배치) 규칙 없음")
	}
	body := mediaBlockAgnostic(t, css, ".popover-body")
	for _, decl := range []string{"position: absolute", "var(--card)", "var(--line)", "box-shadow"} {
		if !strings.Contains(body, decl) {
			t.Errorf(".popover-body 팝오버 외관(%s) 없음", decl)
		}
	}
	if !strings.Contains(css, ".db-popover[open] .caret") || !strings.Contains(css, "rotate(90deg)") {
		t.Error(".caret 열림 회전 규칙 없음")
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".chip-dot"), "border-radius: 50%") {
		t.Error(".chip-dot 상태 점 규칙 없음")
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".brand-name"), "font-weight: 600") {
		t.Error(".brand-name 정렬·웨이트 규칙 없음")
	}
}

func TestBasecoatPendingWideTablet(t *testing.T) {
	css := loadBasecoatCSS(t)
	tablet := allMediaBlocks(t, css, "@media (max-width: 768px)")
	if strings.Contains(tablet, ".pending-wide") {
		t.Error("768 블록에 .pending-wide 노출 규칙 존재 — pending-wide는 탭 패널로 이관되어 hidden 유지")
	}
	if strings.Contains(stripMediaBlocks(t, css), "panels .pending-wide") || strings.Contains(stripMediaBlocks(t, css), ".pending-wide {") {
		t.Error("데스크톱 범위에 .pending-wide 노출 규칙 존재 — hidden 유지 위반")
	}
	mobile := allMediaBlocks(t, css, "@media (max-width: 390px)")
	if strings.Contains(mobile, ".pending-wide") {
		t.Error("390 블록에 .pending-wide 노출 규칙 존재 — 모바일 hidden 위반")
	}
	for _, sel := range []string{".pending-wide-hint", ".pending-rows--wide"} {
		if !strings.Contains(css, sel) {
			t.Errorf("pending-wide 간격 클래스 %s 없음", sel)
		}
	}
}

func TestBasecoatVisualParity1(t *testing.T) {
	css := loadBasecoatCSS(t)
	chip := mediaBlockAgnostic(t, css, ".chip")
	if !strings.Contains(chip, "var(--fill-muted)") {
		t.Error(".chip 알약(fill-muted 배경) 규칙 없음")
	}
	if !strings.Contains(css, "#db-chip") || !strings.Contains(css, "#db-chip::before") {
		t.Error("DB 칩 accent 틴트·상태 도트 규칙 없음")
	}
	stage := mediaBlockAgnostic(t, css, ".loop-stage-btn")
	if !strings.Contains(stage, "padding: 10px 12px") {
		t.Error(".loop-stage-btn 카드 패딩(10 12) 규칙 없음")
	}
	if !strings.Contains(css, ".loop-pipeline .loop-trans::before") || !strings.Contains(css, "height: 1px") {
		t.Error("루프 커넥터(얇은 라인) 규칙 없음")
	}
	if !strings.Contains(css, ".loop-pipeline .loop-trans::after") {
		t.Error("루프 커넥터 캐럿 규칙 없음")
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".panel-grid"), "gap: 12px") {
		t.Error(".panel-grid 갭 24px 규칙 없음")
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".card"), "border-radius: 12px") {
		t.Error(".card radius 12 통일 규칙 없음")
	}
	if !strings.Contains(css, "#flint-tabs .tab-bar .badge") {
		t.Error("탭 카운트 배지 알약 규칙 없음")
	}
	tabBadge := mediaBlockAgnostic(t, css, "#flint-tabs .tab-bar .badge")
	if !strings.Contains(tabBadge, "var(--font-mono)") || !strings.Contains(tabBadge, "padding: 1px 6px") {
		t.Error("탭 카운트 배지 모노·축소 패딩 규칙 없음")
	}
	if !strings.Contains(css, ".band .heat-controls button + button") {
		t.Error("잔디 세그먼트 1px 구분 규칙 없음")
	}
}

func TestBasecoatVisualParity2(t *testing.T) {
	css := loadBasecoatCSS(t)
	if got := strings.Count(css, "--hero-bg:"); got != 2 {
		t.Errorf("--hero-bg 정의 %d건 — 이중(light #FFFFFF·dark #0F1411)이어야 함", got)
	}
	if !strings.Contains(css, "--hero-bg: #FFFFFF") || !strings.Contains(css, "--hero-bg: #0F1411") {
		t.Error("--hero-bg 이중 정의(light #FFFFFF·dark #0F1411) 누락")
	}
	if got := strings.Count(css, "--topbar-bg:"); got != 2 {
		t.Errorf("--topbar-bg 정의 %d건 — 이중(light #FFFFFF·dark #191D1A)이어야 함", got)
	}
	if !strings.Contains(css, "--topbar-bg: #FFFFFF") || !strings.Contains(css, "--topbar-bg: #191D1A") {
		t.Error("--topbar-bg 이중 정의(light #FFFFFF·dark #191D1A) 누락")
	}
	topbar := mediaBlockAgnostic(t, css, ".topbar")
	for _, decl := range []string{"var(--topbar-bg)", "padding: 12px 18px", "border-bottom: 1px solid var(--line)"} {
		if !strings.Contains(topbar, decl) {
			t.Errorf(".topbar 설계 정합(%s) 없음", decl)
		}
	}
	hero := mediaBlockAgnostic(t, css, ".hero")
	if !strings.Contains(hero, "padding: 22px") {
		t.Error(".hero 패딩 22 규칙 없음")
	}
	if !strings.Contains(hero, "margin-bottom: 28px") {
		t.Error(".hero 섹션 리듬(28px) 규칙 없음")
	}
	if !strings.Contains(hero, "gap: 18px") || !strings.Contains(hero, "flex-direction: column") {
		t.Error(".hero 내부 gap 18(flex column) 전환 규칙 없음")
	}
	if !strings.Contains(hero, "border-radius: var(--radius-xl)") {
		t.Error(".hero radius xl 규칙 없음")
	}
	value := mediaBlockAgnostic(t, css, ".hero .value")
	if !strings.Contains(value, "font-size: 30px") {
		t.Error(".hero .value 스케일 업(30px) 규칙 없음")
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".hero .hero-stat"), "var(--line-alt)") {
		t.Error("히어로 스탯 구분선 규칙 없음")
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".heat-c"), "rx: 3px") {
		t.Error(".heat-c 셀 radius 3px 규칙 없음")
	}
	band := mediaBlockAgnostic(t, css, ".band")
	if !strings.Contains(band, "margin-bottom: 24px") {
		t.Error(".band 섹션 리듬(24px) 규칙 없음")
	}
	if !strings.Contains(band, "display: flex") || !strings.Contains(band, "gap: 12px") {
		t.Error(".band flex column gap 12(마진→gap) 규칙 없음")
	}
	if !strings.Contains(css, "section.panels") {
		t.Error("패널 섹션 리듬 규칙 없음")
	}
	head := mediaBlockAgnostic(t, css, ".panel-head h2,\n.panel-head .panel-title")
	if !strings.Contains(head, "font-size: 14px") {
		t.Error(".panel-head h2 타이틀 14/600 규칙 없음")
	}
	tabbar := mediaBlockAgnostic(t, css, "section.tabs[data-slot] #flint-tabs > .tab-bar")
	if !strings.Contains(tabbar, "background: var(--surface-sunken)") {
		t.Error(".tab-bar 배경 var(--surface-sunken) 규칙 없음")
	}
	if !strings.Contains(css, "section.tabs[data-slot]") {
		t.Error("탭바 명시성 상향([data-slot]) 없음 — 템플릿 동일 선택자 경합 패배")
	}
}

func TestBasecoatLoopDots(t *testing.T) {
	css := loadBasecoatCSS(t)
	dot := mediaBlockAgnostic(t, css, ".loop-dot")
	for _, decl := range []string{"width: 8px", "height: 8px", "border-radius: 50%"} {
		if !strings.Contains(dot, decl) {
			t.Errorf(".loop-dot 도트 형태(%s) 없음", decl)
		}
	}
	for _, c := range []struct{ mod, token string }{
		{"chart-blue", "var(--chart-blue)"},
		{"chart-green", "var(--chart-green)"},
		{"chart-amber", "var(--chart-amber)"},
		{"chart-gray", "var(--chart-gray)"},
		{"accent", "var(--accent)"},
	} {
		block := mediaBlockAgnostic(t, css, ".loop-dot--"+c.mod)
		if !strings.Contains(block, c.token) {
			t.Errorf(".loop-dot--%s 배경(%s) 없음", c.mod, c.token)
		}
	}
}

func TestBasecoatLoopDetail(t *testing.T) {
	css := loadBasecoatCSS(t)
	stage := mediaBlockAgnostic(t, css, ".loop-stage-btn")
	for _, decl := range []string{"padding: 10px 12px", "var(--surface-raised)", "var(--line-alt)", "var(--text-primary)"} {
		if !strings.Contains(stage, decl) {
			t.Errorf(".loop-stage-btn 카드 존재감(%s) 없음", decl)
		}
	}
	trans := mediaBlockAgnostic(t, css, ".loop-pipeline .loop-trans")
	if !strings.Contains(trans, "min-width: 56px") {
		t.Error(".loop-trans 커넥터 세그먼트 폭(56px+) 없음")
	}
	ret := mediaBlockAgnostic(t, css, ".loop-return")
	for _, decl := range []string{"font-size: 14px", "font-weight: 600", "var(--accent)"} {
		if !strings.Contains(ret, decl) {
			t.Errorf(".loop-return 강조(%s) 없음", decl)
		}
	}
}

func TestBasecoatHeroRound3(t *testing.T) {
	css := loadBasecoatCSS(t)
	banner := mediaBlockAgnostic(t, css, ".hero .hero-banner")
	for _, decl := range []string{"border-radius: var(--radius-lg)", "padding: 10px 14px", "gap: 12px", "outline: 1px solid var(--alert-line)"} {
		if !strings.Contains(banner, decl) {
			t.Errorf(".hero-banner 진단 배너(%s) 없음", decl)
		}
	}
	if !strings.Contains(banner, "var(--banner-alert)") {
		t.Error(".hero-banner 다크 칩/알약 스타일 폐기 누락(bg #3B201B)")
	}
	dot := mediaBlockAgnostic(t, css, ".hero .banner-dot")
	for _, decl := range []string{"width: 9px", "height: 9px", "border-radius: var(--radius-xs)", "var(--alert-dot)"} {
		if !strings.Contains(dot, decl) {
			t.Errorf(".banner-dot 도트(%s) 없음", decl)
		}
	}
	dt := mediaBlockAgnostic(t, css, ".hero .banner-dt")
	if !strings.Contains(dt, "flex-direction: column") || !strings.Contains(dt, "gap: 2px") {
		t.Error(".banner-dt 2행 텍스트 컬럼 규칙 없음")
	}
	title := mediaBlockAgnostic(t, css, ".hero .banner-title")
	for _, decl := range []string{"font-size: 14px", "font-weight: 600", "var(--banner-title)"} {
		if !strings.Contains(title, decl) {
			t.Errorf(".banner-title 제목(%s) 없음", decl)
		}
	}
	sub := mediaBlockAgnostic(t, css, ".hero .hero-diagnosis")
	if !strings.Contains(sub, "var(--alert-muted)") {
		t.Error(".hero-diagnosis 보조 텍스트 #D9A08F 규칙 없음")
	}
	link := mediaBlockAgnostic(t, css, ".hero .banner-link")
	for _, decl := range []string{"border-radius: var(--radius-sm)", "padding: 4px 8px", "font-size: 11px", "font-weight: 600", "var(--alert-accent)"} {
		if !strings.Contains(link, decl) {
			t.Errorf(".banner-link 칩(%s) 없음", decl)
		}
	}
	if !strings.Contains(css, ".hero .hero-banner.is-warn") {
		t.Error("warn 배너 변형 규칙 없음")
	}
	warn := mediaBlockAgnostic(t, css, ".hero .hero-banner.is-warn")
	if !strings.Contains(warn, "var(--banner-warn)") {
		t.Error("warn 배너 배경 토큰 없음")
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".hero .hero-banner.is-warn .banner-dot"), "var(--process)") {
		t.Error("warn 도트 process 톤 없음")
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".hero .hero-banner.is-warn .banner-link"), "var(--process)") {
		t.Error("warn 링크 텍스트 process 톤 승계 없음")
	}
	stat := mediaBlockAgnostic(t, css, ".hero .hero-stat")
	if !strings.Contains(stat, "flex-direction: column") {
		t.Error(".hero-stat 세로 스택(값 상단·캡션 하단) 없음")
	}
	sub2 := mediaBlockAgnostic(t, css, ".hero .hero-sub")
	if !strings.Contains(sub2, "font-size: 12px") {
		t.Error(".hero-sub 폰트 규칙 없음")
	}
}

func TestBasecoatTopbarNowrap(t *testing.T) {
	css := loadBasecoatCSS(t)
	topbar := mediaBlockAgnostic(t, css, ".topbar")
	if strings.Contains(topbar, "flex-wrap: wrap") {
		t.Error("데스크톱 .topbar flex-wrap wrap 잔존 — 단일 행 위반")
	}
	if !strings.Contains(topbar, "flex-wrap: nowrap") {
		t.Error(".topbar flex-wrap nowrap 규칙 없음")
	}
	if !strings.Contains(mediaBlockAgnostic(t, css, ".topbar .chip"), "flex-shrink: 1") {
		t.Error("칩 축소 우선(flex-shrink) 규칙 없음")
	}
	for _, q := range []string{"@media (max-width: 768px)", "@media (max-width: 390px)"} {
		block := allMediaBlocks(t, css, q)
		if !strings.Contains(block, ".topbar") || !strings.Contains(block, "flex-wrap: nowrap") {
			t.Errorf("%s 블록에 탑바 단일 행 유지 규칙 없음", q)
		}
	}
}

func TestBasecoatPixelParity(t *testing.T) {
	css := loadBasecoatCSS(t)
	for _, tok := range []string{
		"--help-bg: #31423A",
	} {
		if !strings.Contains(css, tok) {
			t.Errorf("픽셀 패리티 토큰 %s 없음", tok)
		}
	}
	stat := mediaBlockAgnostic(t, css, ".hero .hero-stat")
	for _, decl := range []string{"var(--surface-raised)", "var(--line-alt)", "border-radius: var(--radius-lg)", "padding: 14px"} {
		if !strings.Contains(stat, decl) {
			t.Errorf("스탯 카드(%s) 없음", decl)
		}
	}
	value := mediaBlockAgnostic(t, css, ".hero .value")
	if !strings.Contains(value, "var(--text-value)") {
		t.Error("값 텍스트 var(--text-value) 없음")
	}
	label := mediaBlockAgnostic(t, css, ".hero .label")
	if !strings.Contains(label, "var(--text-hint)") {
		t.Error("라벨 var(--text-hint) 없음")
	}
	diag := mediaBlockAgnostic(t, css, ".hero .hero-banner.is-alert .hero-diagnosis")
	if !strings.Contains(diag, "var(--alert-muted)") {
		t.Error("경보 설명 텍스트 var(--alert-muted) 없음")
	}
	help := mediaBlockAgnostic(t, css, ".loop-help")
	for _, decl := range []string{"width: 14px", "height: 14px", "var(--help-bg)", "font-size: 9px", "font-weight: 600"} {
		if !strings.Contains(help, decl) {
			t.Errorf("HelpBtn(%s) 없음", decl)
		}
	}
	meta := mediaBlockAgnostic(t, css, ".band .loop-meta")
	for _, decl := range []string{"var(--surface-raised)", "var(--radius-sm)", "font-size: 10px"} {
		if !strings.Contains(meta, decl) {
			t.Errorf("MetaB(%s) 없음", decl)
		}
	}
	inactive := mediaBlockAgnostic(t, css, "section.tabs #flint-tabs > .tab-bar label")
	if !strings.Contains(inactive, "var(--text-secondary)") {
		t.Error("탭 비활성 var(--text-secondary) 없음")
	}
	checkedIdx := strings.Index(css, "input#flint-tab-health:checked")
	if checkedIdx < 0 {
		t.Fatal("탭 checked 선택자 없음")
	}
	checked := ruleBlockAfter(t, css, checkedIdx)
	if !strings.Contains(checked, "background: var(--card)") || !strings.Contains(checked, "var(--text-primary)") {
		t.Error("탭 활성 bg var(--card)·텍스트 var(--text-primary) 없음")
	}
}

func ruleBlockAfter(t *testing.T, css string, idx int) string {
	t.Helper()
	open := strings.Index(css[idx:], "{")
	if open < 0 {
		t.Fatal("선택자 뒤 여는 중괄호 없음")
	}
	depth := 0
	for i := idx + open; i < len(css); i++ {
		switch css[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[idx : i+1]
			}
		}
	}
	t.Fatal("선택자 뒤 닫는 중괄호 없음")
	return ""
}

func mediaBlockAgnostic(t *testing.T, css, selector string) string {
	t.Helper()
	idx := strings.Index(css, selector+" {")
	if idx < 0 {
		idx = strings.Index(css, selector+"{")
	}
	if idx < 0 {
		t.Fatalf("선택자 %q 규칙 없음", selector)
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
				return css[idx : i+1]
			}
		}
	}
	t.Fatalf("선택자 %q 블록 닫는 중괄호 없음", selector)
	return ""
}
