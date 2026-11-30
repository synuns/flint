package ops

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func renderLoopBandT(t *testing.T, data loopBandData) string {
	t.Helper()
	tmpl := template.Must(template.New("harness").Parse(`{{template "loop_band" .}}`))
	template.Must(tmpl.Parse(serveLoopTmpl))
	page := struct{ LoopBand loopBandData }{LoopBand: data}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, page); err != nil {
		t.Fatalf("execute loop_band: %v", err)
	}
	return buf.String()
}

func loopBandFixture() ReportOutput {
	rep := ReportOutput{}
	rep.Effect.ReadEventsN = 217
	rep.Effect.HotReadChainPct = 35
	rep.Effect.PairPct = 22
	rep.Effect.RecallLedPct = 58
	rep.Curation.ApproveDone = 7
	rep.Days = []ReportDay{
		{Date: "2026-11-17", Hot: 20, Write: 11},
		{Date: "2026-11-18", Hot: 20, Write: 10},
	}
	return rep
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
	rep := ReportOutput{}
	rep.Effect.HotReadChainPct = 50
	rep.Days = []ReportDay{{Date: "2026-11-17", Hot: 8}}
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
	rep := ReportOutput{}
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
	rep.Diagnosis = []DiagnosisItem{{Signal: "metering_silent", Value: "no events observed"}}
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

	rep := ReportOutput{}
	naHTML := renderLoopBandT(t, newLoopBandData(rep, 14))
	if !strings.Contains(naHTML, `class="loop-return text-accent"`) {
		t.Errorf("NA return must keep the accent hook")
	}
}

func TestLoopBandTransitionPctClass(t *testing.T) {
	html := renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))
	if n := strings.Count(html, `class="num loop-trans-pct"`); n != 4 {
		t.Errorf("each non-NA transition pct must use num loop-trans-pct, got %d", n)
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

	for _, chunk := range strings.Split(html, `<button type="button" class="loop-stage-btn"`)[1:] {
		btn := chunk[:strings.Index(chunk, `</button>`)]
		if strings.Contains(btn, "loop-trans-pct") || strings.Contains(btn, "%") {
			t.Errorf("stage card must not carry a transition pct; got %q", btn)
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

func TestLoopBandCallsOnSubRow(t *testing.T) {
	html := renderLoopBandT(t, newLoopBandData(loopBandFixture(), 14))

	if n := strings.Count(html, `class="loop-stage-subline"`); n != 5 {
		t.Errorf("each stage card must group sub + calls on the sub row, got %d", n)
	}
	if strings.Contains(html, `loop-calls-label`) {
		t.Errorf("stage card is name/sub only — the standalone calls caption must be gone")
	}
	for _, chunk := range strings.Split(html, `class="loop-stage-subline"`)[1:] {
		if !strings.Contains(chunk, `num loop-stage-calls`) {
			t.Errorf("sub row must carry the mono calls value")
		}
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
