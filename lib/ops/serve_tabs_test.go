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
	Tabs        TabsData
	Report      ReportOutput
	Poll        int
	PollOn      bool
	GeneratedAt string
	Engine      db.EngineInfo
}

func renderTabsAreaPage(t *testing.T, stub tabsPageStub) string {
	t.Helper()
	tmpl := template.New("serve_page")
	parsed, err := ParseTabsInto(tmpl)
	if err != nil {
		t.Fatalf("ParseTabsInto: %v", err)
	}
	var buf bytes.Buffer
	if err := parsed.ExecuteTemplate(&buf, "tabs_area", stub); err != nil {
		t.Fatalf("ExecuteTemplate tabs_area: %v", err)
	}
	return buf.String()
}

func renderTabsArea(t *testing.T, data TabsData) string {
	t.Helper()
	return renderTabsAreaPage(t, tabsPageStub{
		Tabs: data, Poll: 300, PollOn: true, GeneratedAt: "2026-11-30T09:00:00Z",
	})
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
	if got := strings.Count(html, `class="signal-card"`); got != len(diagSignalKeys) {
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
	if !strings.Contains(html, "signal-status--warn") {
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
	if !strings.Contains(html, `>2</span>건`) || !strings.Contains(html, `data-i18n="tab.ops.hidden"`) {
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

func TestTabsDesktopRadioNoRegression(t *testing.T) {
	data := BuildTabsData(context.Background(), newTabsFake(), ReportOutput{})
	html := renderTabsArea(t, data)
	if got := strings.Count(html, `type="radio"`); got != 5 {
		t.Errorf("radio inputs = %d, want 5", got)
	}
	for _, id := range []string{"flint-tab-health", "flint-tab-pending", "flint-tab-maintain", "flint-tab-tuning", "flint-tab-ops"} {
		if !strings.Contains(html, `id="`+id+`"`) || !strings.Contains(html, `for="`+id+`"`) {
			t.Errorf("desktop tab %s input/label pair missing", id)
		}
	}
	if !strings.Contains(html, `class="tab-bar"`) {
		t.Error("desktop tab bar missing")
	}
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

func TestTabsBarChipStyleFromExport(t *testing.T) {
	for _, want := range []string{
		"section.tabs #flint-tabs > .tab-bar{display:flex;background:var(--hero-bg);border-bottom:1px solid var(--line);padding:6px 8px;gap:2px}",
		"section.tabs #flint-tabs > .tab-bar label{cursor:pointer;padding:7px 14px;border-radius:7px;font-size:12px;font-weight:500;color:var(--ink-2);background:transparent;border:1px solid transparent;margin-bottom:0}",
		"section.tabs #flint-tabs > input#flint-tab-health:checked ~ .tab-bar label[for=flint-tab-health]",
		"background:var(--card);border-color:var(--line);color:var(--ink);font-weight:600",
		"section.tabs #flint-tabs > .tab-bar .badge{background:var(--fill-muted);border-radius:8px;padding:1px 6px;font-size:10px;font-weight:600;color:var(--ink-2)}",
		"nth-of-type(1):checked",
		"nth-of-type(5):checked",
		"opacity:0",
	} {
		if !strings.Contains(serveTabsTmpl, want) {
			t.Errorf("내보내기 칩 배경 탭 바 규칙 누락: %q", want)
		}
	}
}

func TestTabFootShowsPollingAndAsOf(t *testing.T) {
	html := renderTabsArea(t, TabsData{})
	for _, want := range []string{
		`class="tab-foot"`,
		`data-i18n="nav.auto_refresh_on"`,
		`data-i18n="common.as_of"`,
		">300s<",
		"2026-11-30T09:00:00Z",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("tab foot missing %q", want)
		}
	}
	static := renderTabsAreaPage(t, tabsPageStub{Tabs: TabsData{}, GeneratedAt: "2026-11-30T09:00:00Z"})
	if strings.Contains(static, `data-i18n="nav.auto_refresh_on"`) {
		t.Error("폴링 꺼짐 상태에서 자동 갱신 안내가 렌더됨")
	}
	if !strings.Contains(static, `data-i18n="common.as_of"`) {
		t.Error("폴링 꺼짐 상태에서도 as_of 스탬프가 있어야 함")
	}
}

func TestHealthSignalStatusPlainTones(t *testing.T) {
	data := BuildTabsData(context.Background(), newTabsFake(), ReportOutput{})
	html := renderTabsArea(t, data)
	if got := strings.Count(html, "signal-status signal-status--ok"); got != len(diagSignalKeys) {
		t.Errorf("signal-status--ok count = %d, want %d", got, len(diagSignalKeys))
	}
	rep := ReportOutput{Diagnosis: []DiagnosisItem{{
		Signal: "metering_silent", Value: "3 registry kinds never fired",
		Action: "check the metering wiring",
	}}}
	warn := renderTabsArea(t, BuildTabsData(context.Background(), newTabsFake(), rep))
	if !strings.Contains(warn, "signal-status--warn") {
		t.Error("present signal lacks warn status tone")
	}
}

func TestLineageIndentUsesNestedChildren(t *testing.T) {
	f := newTabsFake()
	f.lineageRows = [][]any{{10, 20}, {20, 30}}
	html := renderTabsArea(t, BuildTabsData(context.Background(), f, ReportOutput{}))
	if !strings.Contains(html, "lineage-children") {
		t.Error("lineage nesting container missing")
	}
	if strings.Contains(html, `style="margin-left`) {
		t.Error("lineage indent still uses inline margin-left")
	}
}

func TestMaintainViewLinkIsTextLink(t *testing.T) {
	f := newTabsFake()
	f.dup = []db.DupGroup{{Topic: "로그 홀더 조건", IDs: []int{1019, 1043}}}
	html := renderTabsArea(t, BuildTabsData(context.Background(), f, ReportOutput{}))
	if !strings.Contains(html, `class="maintain-view"`) || !strings.Contains(html, `href="/graph"`) {
		t.Error("graph view link missing maintain-view text-link class")
	}
	if strings.Contains(html, `class="btn"`) {
		t.Error("graph view link renders as boxed button — gallery shows accent text link")
	}
}

func TestTabsScopedBodyStylesPresent(t *testing.T) {
	for _, want := range []string{
		"#flint-tabs .signal-grid",
		"#flint-tabs .signal-card",
		"#flint-tabs .pending-grid",
		"#flint-tabs .lineage-children",
		"#flint-tabs .tuning-table",
		"#flint-tabs .ops-tile",
		"#flint-tabs .ops-cnt",
		"#flint-tabs .tab-foot",
	} {
		if !strings.Contains(serveTabsTmpl, want) {
			t.Errorf("scoped body style missing: %q", want)
		}
	}
}

func TestTabsMobileAccordionMarkup(t *testing.T) {
	f := newTabsFake()
	f.dup = []db.DupGroup{
		{Topic: "로그 홀더 조건", IDs: []int{1019, 1043}},
		{Topic: "포트 구성", IDs: []int{988, 1043}},
		{Topic: "세션 라벨", IDs: []int{7, 8}},
		{Topic: "백업 보존", IDs: []int{55, 56}},
	}
	html := renderTabsArea(t, BuildTabsData(context.Background(), f, ReportOutput{}))
	for _, want := range []string{
		`class="tabs-accordion"`,
		`<details class="tabs-accordion-item" id="flint-accordion-ops" open>`,
		`<details class="tabs-accordion-item" id="flint-accordion-maintain">`,
		`class="tabs-accordion-summary"`,
		`data-i18n="tab.ops"`,
		`data-i18n="tab.maintenance"`,
		`aria-hidden="true"`,
		`href="#flint-accordion-maintain"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("mobile accordion markup missing %q", want)
		}
	}
	opsOpen := strings.Index(html, `id="flint-accordion-ops" open`)
	maintain := strings.Index(html, `id="flint-accordion-maintain">`)
	if opsOpen < 0 || maintain < 0 || opsOpen > maintain {
		t.Errorf("ops 아코디언만 기본 펼침이어야 함 (ops open=%d, maintain=%d)", opsOpen, maintain)
	}
	accordionStart := strings.Index(html, `class="tabs-accordion"`)
	accordionEnd := strings.Index(html, `class="tab-foot"`)
	if accordionStart < 0 || accordionEnd < 0 || accordionStart > accordionEnd {
		t.Fatalf("아코디언/풋 영역 위치 비정상: start=%d end=%d", accordionStart, accordionEnd)
	}
	body := html[accordionStart:accordionEnd]
	if got := strings.Count(body, "ops-tile"); got == 0 {
		t.Error("ops 아코디언 바디에 doctor 타일 없음")
	}
	if !strings.Contains(body, "suspect-card") {
		t.Error("maintain 아코디언 바디에 용의 리스트 없음")
	}
}

func TestTabsMobileAccordionCSSGating(t *testing.T) {
	if !strings.Contains(serveTabsTmpl, "#flint-tabs .tabs-accordion{display:none}") {
		t.Error("아코디언 기본 display:none 규칙 누락 — 데스크톱·태블릿 무회귀 위반")
	}
	mobile := serveTabsTmpl[strings.Index(serveTabsTmpl, "@media (max-width: 390px)"):]
	if mobile == "" {
		t.Fatal("390px 미디어 블록 없음")
	}
	end := strings.Index(mobile, "</style>")
	if end >= 0 {
		mobile = mobile[:end]
	}
	for _, want := range []string{
		"#flint-tabs .tabs-accordion{display:flex",
		".tab-panel{display:none !important}",
		"section.tabs #flint-tabs > .tab-bar{display:none}",
		"#flint-tabs .tabs-accordion-summary",
		"#flint-tabs .tabs-accordion-item[open]",
	} {
		if !strings.Contains(mobile, want) {
			t.Errorf("390px 블록 내 규칙 누락: %q", want)
		}
	}
}

func TestHiddenLinkDualVariantDesktopRadioMobileAnchor(t *testing.T) {
	f := newTabsFake()
	f.dup = []db.DupGroup{
		{Topic: "로그 홀더 조건", IDs: []int{1019, 1043}},
		{Topic: "포트 구성", IDs: []int{988, 1043}},
		{Topic: "세션 라벨", IDs: []int{7, 8}},
		{Topic: "백업 보존", IDs: []int{55, 56}},
	}
	html := renderTabsArea(t, BuildTabsData(context.Background(), f, ReportOutput{}))
	if !strings.Contains(html, `for="flint-tab-maintain" class="hidden-link hidden-link--desktop"`) {
		t.Error("데스크톱 라디오 전환 label 변형 누락")
	}
	if !strings.Contains(html, `href="#flint-accordion-maintain" class="hidden-link hidden-link--mobile"`) {
		t.Error("모바일 아코디언 앵커 변형 누락")
	}
	if !strings.Contains(serveTabsTmpl, "#flint-tabs .hidden-link--mobile{display:none}") {
		t.Error("앵커 변형 기본 숨김 규칙 누락 — 데스크톱에서 앵커가 노출되면 무응답 링크")
	}
	mobile := serveTabsTmpl[strings.Index(serveTabsTmpl, "@media (max-width: 390px)"):]
	if end := strings.Index(mobile, "</style>"); end >= 0 {
		mobile = mobile[:end]
	}
	for _, want := range []string{
		"#flint-tabs .hidden-link--desktop{display:none}",
		"#flint-tabs .hidden-link--mobile{display:inline",
	} {
		if !strings.Contains(mobile, want) {
			t.Errorf("390px 블록 내 hidden-link 변형 전환 규칙 누락: %q", want)
		}
	}
}

func TestTabsOpsBodyExportStructure(t *testing.T) {
	f := newTabsFake()
	f.dup = []db.DupGroup{
		{Topic: "로그 홀더 조건", IDs: []int{1019, 1043}},
		{Topic: "포트 구성", IDs: []int{988, 1043}},
		{Topic: "세션 라벨", IDs: []int{7, 8}},
		{Topic: "백업 보존", IDs: []int{55, 56}},
	}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	html := renderTabsArea(t, data)
	for _, want := range []string{
		`class="ops-doctor-head"`,
		`class="ops-grid"`,
		`class="ops-tile"`,
		`class="ops-dot ops-dot--ok"`,
		`class="ops-div"`,
		`class="ops-engine"`,
		`class="ops-engine-stats"`,
		`class="ops-mc-row"`,
		`class="ops-mc"`,
		`class="ops-cnt-row"`,
		`class="ops-cnt"`,
		`data-i18n="tab.ops.doctor"`,
		`data-i18n="tab.maintenance.suspects"`,
		`href="/graph"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("운영 바디 내보내기 구조 누락: %q", want)
		}
	}
	for _, spec := range doctorChecks() {
		if !strings.Contains(html, spec.Name) {
			t.Errorf("doctor 체크 %q 타일 누락 — doctor 동적 유지 필요", spec.Name)
		}
	}
}

func TestTabsCurationCountersRendered(t *testing.T) {
	data := TabsData{}
	data.Ops.Checks = []OpsCheckChip{{Name: "x", Status: "ok"}}
	rep := ReportOutput{Curation: CurationCounters{
		ApproveDone: 7, MaintainSupersede: 3, MaintainExpire: 2, MaintainPruneRows: 11,
		ImportAdded: 40, ImportSkipped: 5, ApproveNotFound: 1, ApproveSupersedeErr: 0,
	}}
	html := renderTabsAreaPage(t, tabsPageStub{Tabs: data, Poll: 300, PollOn: true, GeneratedAt: "2026-11-30T09:00:00Z", Report: rep})
	for _, want := range []string{
		`class="ops-cnt-row"`,
		"approve_done", "maintain_supersede", "maintain_expire", "maintain_prune_rows",
		"import_added", "import_skipped", "approve_not_found", "approve_supersede_err",
		">7<", ">3<", ">2<", ">11<", ">40<", ">5<", ">1<", ">0<",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("큐레이션 카운터 렌더 누락: %q", want)
		}
	}
}

func TestOpsEngineStatsExtractedFromChecks(t *testing.T) {
	checks := []OpsCheckChip{
		{Name: "engine", Status: "ok", Detail: "native engine mode — container port check not applicable"},
		{Name: "db_size", Status: "ok", Detail: "database size 472MB"},
		{Name: "backup-age", Status: "ok", Detail: "last backup 9h ago — check the flint done hook or run backup manually"},
		{Name: doltLogDepthName, Status: "ok", Detail: db.DoltLogTable + " depth 142"},
		{Name: "schema", Status: "ok", Detail: "schema_version=v19"},
	}
	stats := opsEngineStats(checks)
	byKey := map[string]string{}
	for _, s := range stats {
		byKey[s.Key] = s.Value
	}
	if byKey["mode"] != "native" {
		t.Errorf("mode stat = %q, want native", byKey["mode"])
	}
	if byKey["db_size"] != "472MB" {
		t.Errorf("db_size stat = %q, want 472MB", byKey["db_size"])
	}
	if byKey["backup_age"] != "9h" {
		t.Errorf("backup_age stat = %q, want 9h", byKey["backup_age"])
	}
	if byKey["depth"] != "142" {
		t.Errorf("depth stat = %q, want 142", byKey["depth"])
	}
	if byKey["schema"] != "v19" {
		t.Errorf("schema stat = %q, want v19", byKey["schema"])
	}
	if len(stats) != 5 {
		t.Errorf("stats = %d, want 5", len(stats))
	}
	empty := opsEngineStats([]OpsCheckChip{{Name: "x", Status: "ok", Detail: "nothing matches"}})
	if len(empty) != 0 {
		t.Errorf("비정합 디테일에서 스탯 %d개 생성 — 추출 실패 시 생략 필요", len(empty))
	}
}

func TestTabsBodyDetailRound3(t *testing.T) {
	for _, want := range []string{
		"#flint-tabs .signal-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}",
		"#flint-tabs .signal-head{display:flex;align-items:center;justify-content:space-between;gap:8px}",
		"#flint-tabs .signal-key{font-size:13px;font-weight:600",
		"#flint-tabs .signal-detail{font-size:11px;color:var(--ink-3)",
		"#flint-tabs>.tab-panel{padding:24px",
		"margin-top:16px",
		"#flint-tabs .suspect-list{display:flex;flex-direction:column;gap:8px}",
		"#flint-tabs .lineage-node{padding:4px 0}",
		"#flint-tabs .ops-chips{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}",
		"#flint-tabs .ops-chip{display:flex;justify-content:space-between",
	} {
		if !strings.Contains(serveTabsTmpl, want) {
			t.Errorf("라운드3 바디 디테일 규칙 누락: %q", want)
		}
	}
}
