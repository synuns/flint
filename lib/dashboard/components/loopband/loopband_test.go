package loopband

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

func renderLoopBandT(t *testing.T, data loopBandData) string {
	t.Helper()
	tmpl := template.Must(template.New("harness").Parse(`{{template "loop_band" .}}`))
	template.Must(tmpl.Parse(loopBandTmpl))
	page := struct{ LoopBand loopBandData }{LoopBand: data}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, page); err != nil {
		t.Fatalf("execute loop_band: %v", err)
	}
	return buf.String()
}

func loopBandFixture() ops.ReportOutput {
	rep := ops.ReportOutput{}
	rep.Effect.ReadEventsN = 217
	rep.Effect.HotReadChainPct = 35
	rep.Effect.PairPct = 22
	rep.Effect.RecallLedPct = 58
	rep.Curation.ApproveDone = 7
	rep.Days = []ops.ReportDay{
		{Date: "2026-11-17", Hot: 20, Write: 11},
		{Date: "2026-11-18", Hot: 20, Write: 10},
	}
	return rep
}

func TestLoopBandDefineRegistered(t *testing.T) {
	for _, src := range ops.RegisteredServeSlots() {
		if strings.Contains(src, `{{define "loop_band"}}`) {
			return
		}
	}
	t.Fatal("loop_band define이 ops serve 슬롯에 자가 등록되지 않음")
}

func TestLoopBandTransitionBinding(t *testing.T) {
	data := newLoopBandData(loopBandFixture(), 14)
	html := renderLoopBandT(t, data)

	for _, tc := range []struct {
		metric string
		want   string
	}{
		{"hot_read_chain_pct", "35%"},
		{"pair_pct", "22%"},
		{"approve_write_pct", "33%"},
		{"recall_led_pct", "58%"},
	} {
		if !strings.Contains(html, `data-metric="`+tc.metric+`"`) {
			t.Errorf("missing transition metric %q in output", tc.metric)
		}
		if !strings.Contains(html, tc.want) {
			t.Errorf("missing rendered value %q for %q", tc.want, tc.metric)
		}
	}
}

func TestLoopBandStageCalls(t *testing.T) {
	data := newLoopBandData(loopBandFixture(), 14)

	got := map[string]int{}
	for _, s := range data.Stages {
		got[s.Metric] = s.Calls
	}
	want := map[string]int{
		"hot_injections": 40,
		"read_events_n":  217,
		"writes_n":       21,
		"approve_done":   7,
		"reinject_est":   23,
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("stage %q calls = %d, want %d", k, got[k], v)
		}
	}
}

func TestLoopBandZeroDenominatorNA(t *testing.T) {
	rep := ops.ReportOutput{}
	rep.Effect.HotReadChainPct = 50
	rep.Days = []ops.ReportDay{{Date: "2026-11-17", Hot: 8}}
	data := newLoopBandData(rep, 14)
	html := renderLoopBandT(t, data)

	if !strings.Contains(html, `data-i18n="loop.na"`) {
		t.Errorf("zero-denominator transitions must render the NA label (해당 없음)")
	}
	if strings.Contains(html, `<span class="num">0%</span>`) {
		t.Errorf("zero denominators must not render a standalone 0%% value")
	}
	for _, m := range []string{"pair_pct", "approve_write_pct", "recall_led_pct"} {
		tr, ok := loopTransitionByMetric(data.Stages, m)
		if !ok || !tr.NA {
			t.Errorf("transition %q with zero denominator must be NA", m)
		}
	}
	if tr, _ := loopTransitionByMetric(data.Stages, "hot_read_chain_pct"); tr.NA {
		t.Errorf("hot_read_chain_pct with hot calls > 0 must not be NA")
	}
}

func TestLoopBandNewStoreBadge(t *testing.T) {
	rep := ops.ReportOutput{}
	data := newLoopBandData(rep, 14)
	if data.HasData {
		t.Errorf("empty store must not report HasData")
	}
	html := renderLoopBandT(t, data)
	if !strings.Contains(html, `data-i18n="loop.fresh_store"`) {
		t.Errorf("empty store must render the new-store badge")
	}
}

func TestLoopBandMeteringSilentWarning(t *testing.T) {
	rep := loopBandFixture()
	rep.Diagnosis = []ops.DiagnosisItem{{Signal: "metering_silent", Value: "no events observed"}}
	html := renderLoopBandT(t, newLoopBandData(rep, 14))
	if !strings.Contains(html, `data-i18n="loop.metering_silent"`) {
		t.Errorf("metering_silent diagnosis must render the warning strip")
	}

	html = renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))
	if strings.Contains(html, `data-i18n="loop.metering_silent"`) {
		t.Errorf("healthy store must not render the warning strip")
	}
}

func TestLoopBandWindowMeta(t *testing.T) {
	data := newLoopBandData(loopBandFixture(), 14)
	if data.Days != 14 {
		t.Errorf("Days = %d, want 14", data.Days)
	}
	if data.SessionsN != 217 {
		t.Errorf("SessionsN = %d, want 217 (read_events_n proxy)", data.SessionsN)
	}
	html := renderLoopBandT(t, data)
	if !strings.Contains(html, `data-i18n="loop.window_days_unit"`) || !strings.Contains(html, `data-i18n="loop.sessions"`) {
		t.Errorf("window meta labels must carry i18n keys")
	}
}

func TestLoopBandMainRowStructure(t *testing.T) {
	html := renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))

	for _, node := range []string{
		`<header class="loop-head">`,
		`<ol class="loop-pipeline">`,
		`<p class="loop-reinject">`,
	} {
		if !strings.Contains(html, node) {
			t.Errorf("MainRow must contain direct child %q", node)
		}
	}
	if n := strings.Count(html, `class="loop-stage-btn"`); n != 5 {
		t.Errorf("pipeline must render 5 stage cards, got %d", n)
	}
	if n := strings.Count(html, `class="loop-trans-btn"`); n != 4 {
		t.Errorf("pipeline must render 4 transitions, got %d", n)
	}
}

func TestLoopBandReturnAccent(t *testing.T) {
	html := renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))

	if !strings.Contains(html, `class="loop-return text-accent"`) {
		t.Errorf("return rate must carry the accent hook (loop-return text-accent)")
	}
	par := html[strings.Index(html, `<p class="loop-reinject">`):]
	iArrow := strings.Index(par, "&#8635;")
	iPct := strings.Index(par, "58%")
	iLabel := strings.Index(par, "재주입 항목")
	iTail := strings.Index(par, "→ 다음 세션 시작 주입으로 이어져 루프 유지")
	if !(iArrow < iPct && iPct < iLabel && iLabel < iTail) {
		t.Errorf("return order must be ↺ → pct → label → tail, got %d %d %d %d", iArrow, iPct, iLabel, iTail)
	}

	rep := ops.ReportOutput{}
	naHTML := renderLoopBandT(t, newLoopBandData(rep, 14))
	if !strings.Contains(naHTML, `class="loop-return text-accent"`) {
		t.Errorf("NA return must keep the accent hook")
	}
}

func TestLoopBandStageHeadGroup(t *testing.T) {
	html := renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))
	if n := strings.Count(html, `class="loop-stage-head"`); n != 5 {
		t.Errorf("each stage card must group name+sub in loop-stage-head, got %d", n)
	}
}

func TestLoopBandConnectorAlternation(t *testing.T) {
	html := renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))

	type mark struct {
		kind string
		idx  int
	}
	var seq []mark
	off := 0
	for {
		iS := strings.Index(html[off:], `<li class="loop-stage">`)
		iTr := strings.Index(html[off:], `<li class="loop-trans"`)
		if iS < 0 && iTr < 0 {
			break
		}
		if iTr < 0 || (iS >= 0 && iS < iTr) {
			seq = append(seq, mark{"stage", off + iS})
			off += iS + len(`<li class="loop-stage">`)
		} else {
			seq = append(seq, mark{"trans", off + iTr})
			off += iTr + len(`<li class="loop-trans"`)
		}
	}
	if len(seq) != 9 {
		t.Fatalf("pipeline must be 9 nodes (5 stages + 4 connectors), got %d", len(seq))
	}
	for i, m := range seq {
		want := "stage"
		if i%2 == 1 {
			want = "trans"
		}
		if m.kind != want {
			t.Errorf("node %d = %s, want %s (stage→trans 교차 배열)", i, m.kind, want)
		}
	}
}

func TestLoopBandStageDots(t *testing.T) {
	html := renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))

	if n := strings.Count(html, `class="loop-dot `); n != 5 {
		t.Errorf("each stage card must carry one color dot, got %d", n)
	}
	prev := -1
	for _, dot := range []string{
		`loop-dot--chart-blue`,
		`loop-dot--chart-green`,
		`loop-dot--chart-amber`,
		`loop-dot--chart-gray`,
		`loop-dot--accent`,
	} {
		i := strings.Index(html, dot)
		if i < 0 {
			t.Errorf("missing stage dot %q", dot)
			return
		}
		if i < prev {
			t.Errorf("dot %q out of pipeline order (idx %d < %d)", dot, i, prev)
		}
		prev = i
	}
}

func TestLoopBandHelpBtnDetail(t *testing.T) {
	html := renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))

	if n := strings.Count(html, `class="help-btn"`); n != 9 {
		t.Errorf("5 stages + 4 transitions must each carry a help-btn, got %d", n)
	}
	if !strings.Contains(html, `data-i18n-title="loop.stage.recall.detail"`) || !strings.Contains(html, `title="저장된 지식을 검색·조회한 read 이벤트 수"`) {
		t.Errorf("stage help-btn must expose the metric detail via title")
	}
	if !strings.Contains(html, `data-i18n-title="loop.trans.recall.detail"`) {
		t.Errorf("transition help-btn must expose the metric detail via title")
	}
	for _, remnant := range []string{"data-loop-toggle", "loop-detail", "loop.detail_hint"} {
		if strings.Contains(html, remnant) {
			t.Errorf("click-toggle remnant %q must not remain in output", remnant)
		}
	}
}

func loadI18nCatalogT(t *testing.T) map[string]map[string]string {
	t.Helper()
	rawBytes, err := os.ReadFile("../../assets/i18n.json")
	if err != nil {
		t.Fatalf("i18n.json 읽기 실패: %v", err)
	}
	var cat map[string]map[string]string
	if err := json.Unmarshal(rawBytes, &cat); err != nil {
		t.Fatalf("i18n.json 파싱 실패: %v", err)
	}
	return cat
}

func TestI18nKnowledgeKeys(t *testing.T) {
	cat := loadI18nCatalogT(t)
	for _, key := range []string{
		"tab.knowledge",
		"tab.knowledge.search_ph",
		"tab.knowledge.empty",
		"tab.knowledge.loading",
		"tab.knowledge.error",
		"tab.knowledge.retry",
		"tab.knowledge.total_fmt",
		"tab.knowledge.claim_all",
		"tab.knowledge.detail_content",
		"tab.knowledge.detail_links",
		"tab.knowledge.detail_origin",
		"tab.knowledge.not_found",
		"tab.knowledge.truncated",
		"tab.knowledge.superseded_fmt",
	} {
		entry, ok := cat[key]
		if !ok {
			t.Errorf("i18n 카탈로그에 %s 키 없음", key)
			continue
		}
		if entry["ko"] == "" || entry["en"] == "" {
			t.Errorf("%s 키 ko/en 쌍 불완전 (ko=%q en=%q)", key, entry["ko"], entry["en"])
		}
	}
}

func TestLoopbandAriaHook(t *testing.T) {
	cat := loadI18nCatalogT(t)
	html := renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))
	nTrans := strings.Count(html, `<li class="loop-trans"`)
	if nTrans == 0 {
		t.Fatal("loop-trans 커넥터가 렌더되지 않음")
	}
	nHook := strings.Count(html, `data-i18n-aria-label="loop.rate.`)
	if nHook != nTrans {
		t.Errorf("data-i18n-aria-label 훅 %d개 — loop-trans %d개 전체에 붙어야 함", nHook, nTrans)
	}
	for _, key := range []string{
		"loop.rate.hot_read_chain_pct",
		"loop.rate.pair_pct",
		"loop.rate.approve",
		"loop.rate.recall_led_pct",
	} {
		if !strings.Contains(html, `data-i18n-aria-label="`+key+`"`) {
			t.Errorf("전이 커넥터 aria 훅에 %s 없음", key)
		}
		if entry, ok := cat[key]; !ok || entry["en"] == "" {
			t.Errorf("aria 훅 키 %s 의 EN 카탈로그 값 없음 — EN 전환 시 잔존", key)
		}
	}
	appSrc, err := os.ReadFile("../../assets/app.js")
	if err != nil {
		t.Fatalf("app.js 읽기 실패: %v", err)
	}
	if !strings.Contains(string(appSrc), "data-i18n-aria-label") {
		t.Error("app.js에 data-i18n-aria-label 치환 로직 없음 (claim_select 선례)")
	}
}

func TestI18nNoOrphanKeys(t *testing.T) {
	cat := loadI18nCatalogT(t)
	re := regexp.MustCompile(`data-i18n(?:-[a-z]+)*="([^"]+)"`)
	raw, err := os.ReadFile("../tabs/serve_tabs.tmpl.html")
	if err != nil {
		t.Fatalf("serve_tabs 템플릿 읽기 실패: %v", err)
	}
	srcs := map[string]string{
		"tabs/serve_tabs.tmpl.html": string(raw),
		"loopband/tmpl.go":          loopBandTmpl,
	}
	checked := 0
	referenced := map[string]bool{}
	for name, src := range srcs {
		for _, m := range re.FindAllStringSubmatch(src, -1) {
			key := m[1]
			if strings.Contains(key, "{{") {
				continue
			}
			checked++
			referenced[key] = true
			entry, ok := cat[key]
			if !ok {
				t.Errorf("%s: i18n 카탈로그에 키 없음: %s", name, key)
				continue
			}
			if entry["ko"] == "" {
				t.Errorf("%s: 키 %s 의 ko 값이 비어 있음", name, key)
			}
		}
	}
	if checked == 0 {
		t.Fatal("추출된 data-i18n 키가 하나도 없음")
	}
	appSrc, err := os.ReadFile("../../assets/app.js")
	if err != nil {
		t.Fatalf("app.js 읽기 실패: %v", err)
	}
	reJS := regexp.MustCompile(`'(tab\.knowledge\.[a-z_]+)'`)
	for _, m := range reJS.FindAllStringSubmatch(string(appSrc), -1) {
		key := m[1]
		checked++
		referenced[key] = true
		entry, ok := cat[key]
		if !ok {
			t.Errorf("app.js: i18n 카탈로그에 키 없음: %s", key)
			continue
		}
		if entry["en"] == "" {
			t.Errorf("app.js: 키 %s 의 en 값이 비어 있음", key)
		}
	}
	for key := range cat {
		if !strings.HasPrefix(key, "tab.knowledge.") || referenced[key] {
			continue
		}
		t.Errorf("카탈로그 키 %s 가 tmpl·app.js 어디에도 참조되지 않음 (고아 키)", key)
	}
}

func loopTransitionByMetric(stages []loopStage, metric string) (loopTransition, bool) {
	for _, s := range stages {
		if s.Out != nil && s.Out.Metric == metric {
			return *s.Out, true
		}
	}
	return loopTransition{}, false
}
