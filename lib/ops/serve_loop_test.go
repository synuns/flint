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

func loopTransitionByMetric(stages []loopStage, metric string) (loopTransition, bool) {
	for _, s := range stages {
		if s.Out != nil && s.Out.Metric == metric {
			return *s.Out, true
		}
	}
	return loopTransition{}, false
}
