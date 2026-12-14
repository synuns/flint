package panels

import (
	"bytes"
	"encoding/json"
	"html/template"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/ops"
)

func panelsTestData(items []ops.PendingItemCard) Data {
	rep := ops.ReportOutput{}
	rep.Days = []ops.ReportDay{
		{Date: "2026-11-28", Read: 40, ReadZero: 9, ReadBytes: 2000, HotBytes: 900, BriefBytes: 300, Hot: 1350, Brief: 1220},
		{Date: "2026-11-29", Read: 30, ReadZero: 4, ReadBytes: 1600, HotBytes: 700, BriefBytes: 200, Hot: 900, Brief: 800},
	}
	rep.Counts.Pending = 1047
	rep.Effect.ZeroHitUnownedPct = 1.9
	rep.Effect.ExactPct = 44
	rep.Effect.Top1Pct = 71
	rep.Effect.MRR = 0.812
	rep.Effect.NearPct = 12
	rep.Effect.FallbackPct = 8
	rep.Effect.ChainPct = 21
	rep.Effect.HotReadChainPct = 64
	rep.Effect.ReadEventsN = 57
	rep.Effect.Cost.Read.P95Bytes = 2150
	rep.Effect.Cost.SavingsLowerBoundBytes = 49459
	rep.Effect.Cost.HitInjectionCostBytes = 155648
	rep.Curation.ApproveDone = 7
	rep.Curation.MaintainExpire = 2
	return Data{
		Days:   14,
		Report: rep,
		Tabs:   ops.TabsData{Pending: ops.PendingTab{Available: true, Items: items}},
	}
}

func panelsTestItems(n int) []ops.PendingItemCard {
	items := make([]ops.PendingItemCard, 0, n)
	verdicts := []string{"promote", "merge", "expire", "hold", "promote"}
	for i := 0; i < n; i++ {
		items = append(items, ops.PendingItemCard{
			ID: 1047 + i, Verdict: verdicts[i%len(verdicts)],
			AgeDays: 3 + i, Topic: "대기 항목 주제", Origin: "demo",
		})
	}
	return items
}

func parsePanelsTmpl(t *testing.T) *template.Template {
	t.Helper()
	tmpl := template.New("serve_page")
	if _, err := tmpl.Parse(panelsTmpl); err != nil {
		t.Fatalf("parse panelsTmpl: %v", err)
	}
	return tmpl
}

func renderPanelsRow(t *testing.T, page Data) string {
	t.Helper()
	var b bytes.Buffer
	err := parsePanelsTmpl(t).ExecuteTemplate(&b, "panels_row", page)
	if err != nil {
		t.Fatalf("panels_row 렌더: %v", err)
	}
	return b.String()
}

func TestPanelsHelpDescriptions(t *testing.T) {
	out := renderPanelsRow(t, panelsTestData(panelsTestItems(2)))
	for _, want := range []string{
		`data-i18n-title="panel.help.recall_quality"`,
		`data-i18n-title="panel.help.token_economy"`,
		`data-i18n-title="panel.help.pending_queue"`,
		`title="일별 검색 적중률 = (회상 reads − 빈 검색) ÷ 전체 reads. 빈 검색은 모르는 주제·못 찾음으로 분해. 완전 일치 = 회상 중 저장 지식 반환 비율, 1위 적중 = 적중 중 첫 순위 비율, MRR = 적중 순위 역수(1/순위)의 평균, 근접률 = 근접 히트의 reads 비율, 폴백률 = 폴백 검색 비율, 24시간 재사용 = 회상 지식의 24시간 내 재사용 비율, 주입→회상 연쇄 = 핫 주입이 회상으로 이어진 비율"`,
		`title="표면별 일일 주입 바이트 — 조회 주입(호출 시)·시작 요약(상시)·프로젝트 요약. 절약 하한 = 중복 차단 수 × 요약 평균 바이트, p95 = 최근 주입 크기의 상위 5%(표본 5건 미만이면 미표시)"`,
		`title="pending 큐 선두 6건 — 각 항목은 승급·병합·만료 판정 대기 중이며 만료 임박 항목은 경고 표시"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("panels help html missing %s", want)
		}
	}
	if n := strings.Count(out, `<span class="panel-help"`); n != 3 {
		t.Fatalf("panel-help count = %d, want 3", n)
	}
}

func TestPanelsDefinesExist(t *testing.T) {
	tmpl := parsePanelsTmpl(t)
	for _, name := range []string{"panels_row", "pending_row_item"} {
		if tmpl.Lookup(name) == nil {
			t.Fatalf("template %q not defined after parse", name)
		}
	}
}

func TestPanelsRowTemplateRender(t *testing.T) {
	out := renderPanelsRow(t, panelsTestData(panelsTestItems(2)))
	for _, want := range []string{
		`<div class="panel-grid" data-panels-row>`,
		`data-area="recall-quality"`,
		`data-area="token-economy"`,
		`data-area="approval"`,
		`data-i18n="panel.recall_quality"`,
		`data-i18n="panel.token_economy"`,
		`data-i18n="panel.pending_queue"`,
		`class="panel-help"`,
		`class="panel-metab mono">14<span data-i18n="panel.days_unit">일</span><`,
		`class="panel-metab mono">14<span data-i18n="panel.days_unit">일</span> · <span data-i18n="panel.tok_note">런→토큰 ±30%</span><`,
		`class="panel-metab mono">1047<span data-i18n="panel.count_unit">건</span><`,
		`class="line-grid"`,
		`class="line-zero"`,
		`class="line-hit"`,
		`viewBox="0 0 420 110"`,
		`stroke="var(--chart-red)"`,
		`stroke="var(--chart-green)"`,
		`class="xaxis"`,
		`>11-28<`,
		`data-tone="hit"`,
		`data-tone="zero"`,
		`빈 검색 원인 분해</span> · 13<span data-i18n="panel.count_unit">건</span>`,
		`class="cause-seg cause-seg--owned" style="width:98.1%"`,
		`class="cause-seg cause-seg--unowned" style="width:1.9%"`,
		`· 1.9%<`,
		`class="mini-stats"`,
		`>44%<`,
		`>71%<`,
		`>0.812<`,
		`class="bar-chart"`,
		`seg--read`,
		`seg--hot`,
		`seg--brief`,
		`style="height:`,
		`2250 / 2000 <span data-i18n="panel.run_unit">런</span> · 100%`,
		`2000 <span data-i18n="panel.run_unit">런</span>`,
		`3000 <span data-i18n="panel.run_unit">런</span>`,
		`시작 요약 예산`,
		`프로젝트 요약 예산`,
		`>48.3KB<`,
		`>152KB<`,
		`표면별 최대 주입 (p95)`,
		`>2.1KB<`,
		`표본 충분`,
		`프로젝트 요약 —`,
		`data-i18n="panel.p95.brief_empty"`,
		`표본 부족`,
		`class="pending-card"`,
		`#1047`,
		`badge--process`,
		`<span data-i18n="panel.pending.age_prefix">대기</span> +3d · demo`,
		`pbtn--approve`,
		`pbtn--hold`,
		`<span data-i18n="panel.pending.view_all">전체</span> 1047<span data-i18n="panel.count_unit">건</span> <span data-i18n="panel.pending.view_link">보기 →</span>`,
		`<span data-i18n="panel.pending.today_approved">오늘 승인</span> 7 · <span data-i18n="panel.pending.expired">만료</span> 2`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("panels_row 렌더 결과에 %s 없음", want)
		}
	}
	ti := strings.Index(out, `pending-row-topic`)
	mi := strings.Index(out, `pending-row-meta`)
	if !(ti >= 0 && mi > ti) {
		t.Errorf("행 카드 R1(ID·topic·판정)→R2(메타·버튼) 순서 위반: topic=%d meta=%d", ti, mi)
	}
}

func TestPanelsPendingFooterLinkSwitchesTab(t *testing.T) {
	out := renderPanelsRow(t, panelsTestData(panelsTestItems(2)))
	if !strings.Contains(out, `<label for="flint-tab-pending" class="pfoot-more"`) {
		t.Error(`pfoot-more must be <label for="flint-tab-pending">`)
	}
	css, err := os.ReadFile("../../assets/components/panels.css")
	if err != nil {
		t.Fatalf("read panels.css: %v", err)
	}
	if !strings.Contains(string(css), ".pfoot-more {") || !strings.Contains(string(css), "cursor: pointer") {
		t.Error("panels.css .pfoot-more must declare cursor: pointer")
	}
}

func TestPanelsPendingListLayout(t *testing.T) {
	out := renderPanelsRow(t, panelsTestData(panelsTestItems(2)))
	if !strings.Contains(out, `<ul class="pending-list">`) {
		t.Error(`승인 카드 리스트가 <ul class="pending-list">로 랩되지 않음`)
	}
	if strings.Contains(out, `<div class="pending-list">`) {
		t.Error(`pending-list가 div로 렌더됨 — ul이어야 함`)
	}
	if !strings.Contains(out, `<li class="pending-card" data-id=`) {
		t.Error(`pending 카드가 <li class="pending-card">로 렌더되지 않음`)
	}
	if strings.Contains(out, `<div class="pending-card"`) {
		t.Error(`pending 카드가 div로 렌더됨 — li이어야 함`)
	}
	if got := strings.Count(out, `<li class="pending-card"`); got != 4 {
		t.Errorf("li 카드 수 = %d, want 4(카드 2 + wide 2)", got)
	}
	if got := strings.Count(out, `</ul>`); got != 2 {
		t.Errorf("ul 닫힘 수 = %d, want 2(카드 + wide)", got)
	}
	ulOpen := strings.Index(out, `<ul class="pending-list">`)
	ulClose := strings.Index(out, `</ul>`)
	pfoot := strings.Index(out, `class="pfoot"`)
	if !(ulOpen >= 0 && ulClose > ulOpen && pfoot > ulClose) {
		t.Errorf("pfoot가 리스트 밖이어야 함: ul=%d close=%d pfoot=%d", ulOpen, ulClose, pfoot)
	}
	css, err := os.ReadFile("../../assets/components/panels.css")
	if err != nil {
		t.Fatalf("read panels.css: %v", err)
	}
	cssText := string(css)
	for _, want := range []string{
		`.panel-grid > .card[data-area="approval"] {`,
		`justify-content: flex-start;`,
		`.pending-list {`,
		`flex: 1 1 auto;`,
		`.pending-list > .pending-card {`,
		`flex: 1 1 0;`,
		`min-height: 0;`,
	} {
		if !strings.Contains(cssText, want) {
			t.Errorf("panels.css에 %s 없음", want)
		}
	}
}

func TestPanelsRecallMetricsNoTooltips(t *testing.T) {
	out := renderPanelsRow(t, panelsTestData(panelsTestItems(2)))
	for _, want := range []string{
		`data-i18n="panel.metric.near_pct">근접률<`,
		`data-i18n="panel.metric.fallback_pct">폴백률<`,
		`data-i18n="panel.metric.chain_pct">24시간 재사용<`,
		`>12%<`,
		`>8%<`,
		`>21%<`,
		`class="panel-foot"`,
		`data-i18n="panel.metric.hot_read_chain_pct">주입→회상 연쇄</span> 64%`,
		`data-i18n="panel.metric.read_events_n">검색 수</span> 57`,
		`class="line-hover"`,
		`<rect x="0.0" y="0" width="210.0" height="110"/>`,
		`class="cause-seg cause-seg--owned" style="width:98.1%"`,
		`class="bar"`,
		`class="budget-track"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("F31 지표 렌더 결과에 %s 없음", want)
		}
	}
	got := strings.Count(out, `data-tip-title=`) + strings.Count(out, `data-tip-meta=`)
	if got != 0 {
		t.Errorf("data-tip-* 속성 수 = %d, want 0 — F38 커스텀 툴팁 제거 위반", got)
	}
	end := strings.Index(out, `data-area="approval"`)
	if end < 0 {
		t.Fatal("승인 카드 영역 없음")
	}
	top := out[:end]
	if got := strings.Count(top, `class="mini-stats"`); got != 2 {
		t.Errorf("회상 품질 mini-stats 행 수 = %d, want 2", got)
	}
}

func TestPanelsRowPendingPreviewCap(t *testing.T) {
	out := renderPanelsRow(t, panelsTestData(panelsTestItems(8)))
	card := out
	i := strings.Index(out, `data-area="approval-wide"`)
	if i >= 0 {
		card = out[:i]
	}
	got := strings.Count(card, `class="pending-card"`)
	if got != 6 {
		t.Errorf("행 카드 수 = %d, want 6(미리보기 상한)", got)
	}
	if !strings.Contains(out, `>+2<`) {
		t.Errorf("wide 상한 초과 표시(+2) 없음")
	}
	for _, id := range []string{"#1047", "#1048", "#1049", "#1050", "#1051", "#1052"} {
		if !strings.Contains(card, id) {
			t.Errorf("미리보기 카드 %s 없음", id)
		}
	}
	if strings.Contains(out, "#1053") || strings.Contains(out, "#1054") {
		t.Errorf("상한 초과 항목이 렌더됨")
	}
}

func TestPanelsRowWideTabletList(t *testing.T) {
	out := renderPanelsRow(t, panelsTestData(panelsTestItems(8)))
	i := strings.Index(out, `<section class="pending-wide"`)
	if i < 0 {
		t.Fatal("태블릿 전체 폭 승인 리스트(approval-wide) 없음")
	}
	wide := out[i:]
	for _, want := range []string{
		` hidden`,
		`data-i18n="panel.pending_queue"`,
		`1047<span data-i18n="panel.count_unit">건</span>`,
		`>+2<`,
		`class="pending-card"`,
	} {
		if !strings.Contains(wide, want) {
			t.Errorf("wide 리스트에 %s 없음", want)
		}
	}
	got := strings.Count(wide, `class="pending-card"`)
	if got != 6 {
		t.Errorf("wide 행 수 = %d, want 6", got)
	}
	if strings.Contains(out[:i], "pending-wide") {
		t.Errorf("데스크톱 카드 영역에 wide 클래스 침투")
	}
}

func TestPanelsRowPendingEmpty(t *testing.T) {
	out := renderPanelsRow(t, panelsTestData(nil))
	if strings.Contains(out, `class="pending-card"`) {
		t.Errorf("대기 항목 없을 때 행 카드가 렌더됨")
	}
	if !strings.Contains(out, `<span data-i18n="panel.pending.view_all">전체</span> 1047<span data-i18n="panel.count_unit">건</span>`) || !strings.Contains(out, `class="panel-metab mono">1047<span data-i18n="panel.count_unit">건</span><`) {
		t.Errorf("빈 상태에서도 카운트 메타·푸트는 유지되어야 함")
	}
	if strings.Contains(out, `data-area="approval-wide"`) {
		t.Errorf("대기 항목 없을 때 wide 리스트가 렌더됨")
	}
}

func TestPanelsOverridesStub(t *testing.T) {
	tmpl := template.New("serve_page")
	if _, err := tmpl.Parse(`{{define "panels_row"}}{{end}}`); err != nil {
		t.Fatalf("parse stub: %v", err)
	}
	if _, err := tmpl.Parse(panelsTmpl); err != nil {
		t.Fatalf("parse panelsTmpl: %v", err)
	}
	var buf bytes.Buffer
	err := tmpl.ExecuteTemplate(&buf, "panels_row", panelsTestData(panelsTestItems(1)))
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(buf.String(), `data-panels-row`) {
		t.Error("등록된 panelsTmpl이 빈 스텁 define을 덮어써야 함")
	}
}

func TestBuildChartsData(t *testing.T) {
	rep := ops.ReportOutput{}
	rep.Days = []ops.ReportDay{
		{Date: "2026-11-28", Read: 12, ReadZero: 3, ReadBytes: 100, HotBytes: 50, BriefBytes: 10},
		{Date: "2026-11-29", Read: 8, ReadZero: 1, ReadBytes: 80, HotBytes: 40, BriefBytes: 5},
	}
	raw, err := json.Marshal(BuildChartsData(rep))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got map[string]any
	err = json.Unmarshal(raw, &got)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, key := range []string{"dates", "reads", "zeros", "read_bytes", "hot_bytes", "brief_bytes"} {
		_, ok := got[key]
		if !ok {
			t.Errorf("charts JSON에 키 없음: %s", key)
		}
	}
	if len(got["dates"].([]any)) != 2 || len(got["reads"].([]any)) != 2 {
		t.Errorf("charts 시리즈 길이 = dates %d / reads %d, want 2/2", len(got["dates"].([]any)), len(got["reads"].([]any)))
	}
}

func TestPanelsI18nKeysCataloged(t *testing.T) {
	out := renderPanelsRow(t, panelsTestData(panelsTestItems(5)))
	re := regexp.MustCompile(`data-i18n="([^"]+)"`)
	rawBytes, err := os.ReadFile("../../assets/i18n.json")
	if err != nil {
		t.Fatalf("i18n.json 읽기 실패: %v", err)
	}
	var cat map[string]map[string]string
	err = json.Unmarshal(rawBytes, &cat)
	if err != nil {
		t.Fatalf("i18n.json 파싱 실패: %v", err)
	}
	matches := re.FindAllStringSubmatch(out, -1)
	if len(matches) == 0 {
		t.Fatal("data-i18n 키가 하나도 추출되지 않음")
	}
	seen := map[string]bool{}
	for _, m := range matches {
		key := m[1]
		if seen[key] {
			continue
		}
		seen[key] = true
		_, ok := cat[key]
		if !ok {
			t.Errorf("i18n 카탈로그에 키 없음: %s", key)
		}
	}
}
