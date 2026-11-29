package ops

import (
	"bytes"
	"context"
	"html/template"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
)

type tabsPageStub struct {
	Tabs TabsData
}

func renderTabsArea(t *testing.T, data TabsData) string {
	t.Helper()
	tmpl := template.New("serve_page")
	parsed, err := ParseTabsInto(tmpl)
	if err != nil {
		t.Fatalf("ParseTabsInto: %v", err)
	}
	var buf bytes.Buffer
	if err := parsed.ExecuteTemplate(&buf, "tabs_area", tabsPageStub{Tabs: data}); err != nil {
		t.Fatalf("ExecuteTemplate tabs_area: %v", err)
	}
	return buf.String()
}

type tabsFake struct {
	fakeStore
	dup         []db.DupGroup
	conflict    []db.ConflictGroup
	pendingRows [][]any
	activeRows  [][]any
	staleRows   [][]any
	lineageRows [][]any
	metaRows    [][]any
}

func (f *tabsFake) DupGroups(ctx context.Context, limit int) ([]db.DupGroup, error) {
	return f.dup, nil
}

func (f *tabsFake) ConflictGroups(ctx context.Context, limit int) ([]db.ConflictGroup, error) {
	return f.conflict, nil
}

func newTabsFake() *tabsFake {
	f := &tabsFake{}
	f.queryFn = func(sql string, args []any) ([][]any, error) {
		switch {
		case strings.Contains(sql, "superseded_by IS NOT NULL"):
			return f.lineageRows, nil
		case strings.Contains(sql, "last_read_at"):
			return f.staleRows, nil
		case strings.Contains(sql, "status = 'pending'"):
			return f.pendingRows, nil
		case strings.Contains(sql, "status = 'active'"):
			return f.activeRows, nil
		case strings.Contains(sql, "FROM meta"):
			return f.metaRows, nil
		}
		return nil, nil
	}
	return f
}

func daysAgo(n int) time.Time {
	return time.Now().UTC().AddDate(0, 0, -n)
}

func TestTabsAreaTemplateParses(t *testing.T) {
	tmpl := template.New("serve_page")
	parsed, err := ParseTabsInto(tmpl)
	if err != nil {
		t.Fatalf("ParseTabsInto: %v", err)
	}
	if parsed.Lookup("tabs_area") == nil {
		t.Fatal("tabs_area template not defined")
	}
}

func TestHealthTabNineSignalsAllNormal(t *testing.T) {
	data := BuildTabsData(context.Background(), newTabsFake(), ReportOutput{})
	html := renderTabsArea(t, data)
	for _, key := range diagSignalKeys {
		if !strings.Contains(html, key) {
			t.Errorf("signal %q missing from health tab", key)
		}
	}
	if got := strings.Count(html, "signal-card"); got != len(diagSignalKeys) {
		t.Errorf("signal-card count = %d, want %d", got, len(diagSignalKeys))
	}
	if !strings.Contains(html, `data-i18n="tab.health.all_clear"`) {
		t.Error("all-normal banner missing")
	}
}

func TestHealthTabPresentSignalWarnTone(t *testing.T) {
	rep := ReportOutput{Diagnosis: []DiagnosisItem{{
		Signal: "metering_silent",
		Value:  "3 registry kinds never fired",
		Basis:  "observation-kind registry",
		Action: "check the metering wiring",
	}}}
	data := BuildTabsData(context.Background(), newTabsFake(), rep)
	html := renderTabsArea(t, data)
	if strings.Contains(html, `data-i18n="tab.health.all_clear"`) {
		t.Error("all-normal banner shown despite a present signal")
	}
	if !strings.Contains(html, "check the metering wiring") {
		t.Error("present signal action missing")
	}
	if !strings.Contains(html, "badge--warn") {
		t.Error("present signal lacks warn tone")
	}
}

func pendingFixtureRows() [][]any {
	long := strings.Repeat("요약", 40)
	return [][]any{
		{201, "session[a] 로그 홀더 조건", long, "hook", daysAgo(9)},
		{202, "session[b] 짧은 항목", "짧", "import:demo.jsonl", daysAgo(6)},
		{203, "session[c] 회상 프로맵", long, "hook", daysAgo(1)},
	}
}

func TestPendingTabVerdictsAndAlarmTones(t *testing.T) {
	f := newTabsFake()
	f.pendingRows = pendingFixtureRows()
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if !data.Pending.Available {
		t.Fatalf("pending tab unavailable: %s", data.Pending.Err)
	}
	if len(data.Pending.Items) != 3 {
		t.Fatalf("pending items = %d, want 3", len(data.Pending.Items))
	}
	html := renderTabsArea(t, data)
	if !strings.Contains(html, "#201") {
		t.Error("pending id missing")
	}
	if !strings.Contains(html, "+9d") {
		t.Error("pending age days missing")
	}
	byID := map[int]PendingItemCard{}
	for _, it := range data.Pending.Items {
		byID[it.ID] = it
	}
	if byID[201].Verdict != "expire" {
		t.Errorf("id 201 verdict = %q, want expire", byID[201].Verdict)
	}
	if !byID[202].ExpiringSoon {
		t.Errorf("id 202 ExpiringSoon = false, want true (6d vs 7d threshold)")
	}
	if byID[203].Verdict != "promote" {
		t.Errorf("id 203 verdict = %q, want promote", byID[203].Verdict)
	}
	if !strings.Contains(html, "만료 임박") {
		t.Error("expiring-soon label missing")
	}
	if !strings.Contains(html, "badge--alert") {
		t.Error("expired item lacks alert tone")
	}
	if !strings.Contains(html, "import") {
		t.Error("origin label missing")
	}
}

func TestMaintainTabClassificationAndLineage(t *testing.T) {
	f := newTabsFake()
	f.dup = []db.DupGroup{{Topic: "로그 홀더 조건", IDs: []int{1019, 1043}}}
	f.conflict = []db.ConflictGroup{{
		Topic: "포트 구성", IDs: []int{988, 1043},
		Summaries: []string{"port 5433 binds the engine", "database migration notes"},
	}}
	f.staleRows = [][]any{
		{974, "오래된 노트", daysAgo(120), daysAgo(200), 3},
		{655, "미독 항목", daysAgo(110), daysAgo(150), 0},
	}
	f.lineageRows = [][]any{{10, 20}, {20, 30}}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if len(data.Maintain.Suspects) != 4 {
		t.Fatalf("suspects = %d, want 4 (1 dup + 1 conflict + 2 stale)", len(data.Maintain.Suspects))
	}
	html := renderTabsArea(t, data)
	if !strings.Contains(html, "모순") || !strings.Contains(html, "badge--alert") {
		t.Error("conflict suspect lacks alert tone/label")
	}
	if !strings.Contains(html, "중복") {
		t.Error("dup suspect label missing")
	}
	if !strings.Contains(html, "90일") && !strings.Contains(html, "미접촉") {
		t.Error("stale suspect label missing")
	}
	if !strings.Contains(html, `href="/graph"`) || !strings.Contains(html, "그래프로 보기") {
		t.Error("graph backlink missing")
	}
	var root *LineageNode
	for i := range data.Maintain.Lines {
		if data.Maintain.Lines[i].ID == 30 {
			root = &data.Maintain.Lines[i]
		}
	}
	if root == nil {
		t.Fatalf("lineage root 30 missing: %+v", data.Maintain.Lines)
	}
	if len(root.Children) != 1 || root.Children[0].ID != 20 || len(root.Children[0].Children) != 1 || root.Children[0].Children[0].ID != 10 {
		t.Errorf("lineage chain wrong: %+v", *root)
	}
	if !strings.Contains(html, "lineage-node") {
		t.Error("lineage tree markup missing")
	}
}

func TestOpsTabDoctorChecksDynamic(t *testing.T) {
	f := newTabsFake()
	f.dup = []db.DupGroup{
		{Topic: "a", IDs: []int{1, 2}},
		{Topic: "b", IDs: []int{3, 4}},
	}
	f.conflict = []db.ConflictGroup{{
		Topic: "c", IDs: []int{5, 6},
		Summaries: []string{"alpha beta gamma", "one two three four"},
	}}
	f.staleRows = [][]any{
		{7, "s1", daysAgo(120), daysAgo(200), 2},
		{8, "s2", daysAgo(130), daysAgo(210), 1},
	}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if len(data.Ops.Checks) != len(doctorChecks()) {
		t.Errorf("ops checks = %d, want %d (enumeration-driven)", len(data.Ops.Checks), len(doctorChecks()))
	}
	html := renderTabsArea(t, data)
	for _, spec := range doctorChecks() {
		if !strings.Contains(html, spec.Name) {
			t.Errorf("doctor check %q missing from ops tab", spec.Name)
		}
	}
	sum := data.Ops.CountsOK + data.Ops.CountsWarn + data.Ops.CountsFail + data.Ops.CountsSkip
	if sum != len(doctorChecks()) {
		t.Errorf("status counts sum = %d, want %d", sum, len(doctorChecks()))
	}
	if len(data.Ops.SuspectsPreview) != 3 {
		t.Errorf("suspects preview = %d, want 3", len(data.Ops.SuspectsPreview))
	}
	if data.Ops.HiddenCount != 2 {
		t.Errorf("HiddenCount = %d, want 2 (5 suspects - 3 shown)", data.Ops.HiddenCount)
	}
	if !strings.Contains(html, "2건") || !strings.Contains(html, `data-i18n="tab.ops.hidden"`) {
		t.Error("hidden strip missing")
	}
}

func TestTuningTabRowsCurrentDefaultOverride(t *testing.T) {
	f := newTabsFake()
	f.metaRows = [][]any{{"conf_floor", "0.85"}, {"hot_budget", "2500"}}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if !data.Tuning.Available {
		t.Fatalf("tuning tab unavailable")
	}
	byKey := map[string]TuningRow{}
	for _, r := range data.Tuning.Rows {
		byKey[r.Key] = r
	}
	cf, ok := byKey["conf_floor"]
	if !ok {
		t.Fatal("conf_floor row missing")
	}
	if cf.Value != "0.85" || !cf.Override {
		t.Errorf("conf_floor = %+v, want value 0.85 override", cf)
	}
	if cf.Default == "" {
		t.Error("conf_floor default missing")
	}
	if cf.Consumer == "" {
		t.Error("conf_floor consumer description missing")
	}
	hb, ok := byKey["hot_budget"]
	if !ok || hb.Value != "2500" {
		t.Errorf("hot_budget row = %+v, want value 2500", hb)
	}
	html := renderTabsArea(t, data)
	if !strings.Contains(html, "conf_floor") || !strings.Contains(html, "0.85") {
		t.Error("tuning row markup missing key/value")
	}
	if !strings.Contains(html, "기본값") {
		t.Error("default column header missing")
	}
}

func TestBuildTabsDataToleratesStoreErrors(t *testing.T) {
	f := newTabsFake()
	f.queryErr = errFakeQuery
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if data.Pending.Available {
		t.Error("pending tab should degrade on store error")
	}
	renderTabsArea(t, data)
}

var errFakeQuery = &fakeQueryErr{}

type fakeQueryErr struct{}

func (e *fakeQueryErr) Error() string { return "fake query failure" }

func TestTabsHealthAlertCountSurvivesI18nSubstitution(t *testing.T) {
	data := TabsData{}
	data.Health.AllNormal = false
	data.Health.AlertCount = 2
	data.Health.Signals = []HealthSignalCard{{Key: "metering_silent"}}
	html := renderTabsArea(t, data)
	if !strings.Contains(html, `<span class="num">2</span><span data-i18n="tab.health.alerts">`) {
		t.Fatalf("경보 카운트가 data-i18n 스팬 밖에 없음 — 언어 전환 시 카운트 소실:\n%s", html)
	}
}
