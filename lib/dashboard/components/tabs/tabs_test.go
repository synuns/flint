package tabs

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/wire"
)

func parseTabsTmpl(t *testing.T) *template.Template {
	t.Helper()
	tmpl := template.New("serve_page")
	if _, err := tmpl.Parse(serveTabsTmpl); err != nil {
		t.Fatalf("parse serveTabsTmpl: %v", err)
	}
	return tmpl
}

func renderTabsArea(t *testing.T, data Data) string {
	t.Helper()
	var buf bytes.Buffer
	if err := parseTabsTmpl(t).ExecuteTemplate(&buf, "tabs_area", data); err != nil {
		t.Fatalf("ExecuteTemplate tabs_area: %v", err)
	}
	return buf.String()
}

func tabsTestData() Data {
	return Data{
		Poll:        300,
		PollOn:      true,
		GeneratedAt: "2026-11-30T09:00:00Z",
		Engine:      db.EngineInfo{Kind: "doltgres", Version: "0.9.4"},
	}
}

func healthSignals(n int) []ops.HealthSignalCard {
	keys := []string{
		"hot_budget_saturation", "hot_budget_slack", "hot_bytes_trend",
		"hit_cost_exceeds_savings", "zero_near_high", "dead_knowledge",
		"pending_backlog", "recall_led_below_goal", "metering_silent",
	}
	if n > len(keys) {
		n = len(keys)
	}
	out := make([]ops.HealthSignalCard, 0, n)
	for _, k := range keys[:n] {
		out = append(out, ops.HealthSignalCard{Key: k})
	}
	return out
}

func TestTabsDefinesExist(t *testing.T) {
	tmpl := parseTabsTmpl(t)
	for _, name := range []string{
		"tabs_area", "tabs_health_body", "tabs_pending_body",
		"tabs_maintain_body", "tabs_tuning_body", "tabs_ops_body", "tabs_lineage_node",
	} {
		if tmpl.Lookup(name) == nil {
			t.Fatalf("template %q not defined after parse", name)
		}
	}
}

func TestTabsAreaFiveStatesBinds(t *testing.T) {
	data := tabsTestData()
	data.Tabs = ops.TabsData{
		Health: ops.HealthTab{
			AllNormal:  false,
			AlertCount: 2,
			Signals:    []ops.HealthSignalCard{{Key: "metering_silent", Present: true, Value: "미터링 침묵", Action: "계측 배선 점검"}},
		},
		Pending: ops.PendingTab{
			Available: true,
			Items: []ops.PendingItemCard{
				{ID: 201, Verdict: "expire", AgeDays: 9, Topic: "오래된 항목", Origin: "hook"},
				{ID: 202, Verdict: "promote", AgeDays: 3, Topic: "승급 항목", Origin: "import:demo.jsonl"},
				{ID: 203, Verdict: "hold", AgeDays: 5, Topic: "만료 임박 항목", Origin: "hook", ExpiringSoon: true},
				{ID: 204, Verdict: "hold", AgeDays: 1, Topic: "보류 항목", Origin: "hook"},
			},
		},
		Maintain: ops.MaintainTab{
			Available: true,
			Suspects: []ops.MaintainSuspect{
				{Kind: "conflict", IDs: []int{988, 1043}, Topic: "포트 구성"},
				{Kind: "dup", IDs: []int{1019, 1043}, Topic: "로그 홀더 조건"},
				{Kind: "stale", IDs: []int{974}, Topic: "오래된 노트", Days: 90, NeverRead: true},
			},
			CountConflict: 1, CountDup: 1, CountStale: 1,
			Lines: []ops.LineageNode{{ID: 30, Children: []ops.LineageNode{{ID: 20, Children: []ops.LineageNode{{ID: 10}}}}}},
		},
		Tuning: ops.TuningTab{
			Available: true,
			Rows: []ops.TuningRow{
				{Key: "conf_floor", Value: "0.85", Default: "0.75", Consumer: "회상 신뢰도 바닥", Override: true},
				{Key: "hot_budget", Value: "2000", Default: "2000", Consumer: "시작 요약 예산"},
			},
		},
		Ops: ops.OpsTab{
			Checks: []ops.OpsCheckChip{
				{Name: "engine", Status: "ok", Detail: "native"},
				{Name: "backup-age", Status: "warn", Detail: "last backup 48h"},
				{Name: "db_size", Status: "fail", Detail: "unavailable"},
				{Name: "schema", Status: "skip", Detail: "-"},
			},
			CountsOK: 1, CountsWarn: 1, CountsFail: 1, CountsSkip: 1,
			SuspectsPreview: []ops.MaintainSuspect{{Kind: "dup", IDs: []int{1019}, Topic: "로그 홀더 조건"}},
			HiddenCount:     2,
			EngineStats:     []ops.OpsStat{{Key: "mode", Value: "native"}},
		},
	}
	data.Report.Curation.ApproveDone = 7
	html := renderTabsArea(t, data)

	if got := strings.Count(html, `type="radio"`); got != 5 {
		t.Errorf("라디오 입력 = %d, want 5", got)
	}
	for _, id := range []string{"flint-tab-health", "flint-tab-pending", "flint-tab-maintain", "flint-tab-tuning", "flint-tab-ops"} {
		if !strings.Contains(html, `id="`+id+`"`) || !strings.Contains(html, `for="`+id+`"`) {
			t.Errorf("탭 %s 입력/라벨 쌍 없음", id)
		}
	}
	for _, want := range []string{
		`<span class="num">2</span><span data-i18n="tab.health.alerts">`,
		"미터링 침묵",
		"계측 배선 점검",
		"signal-status--warn",
		"#201", "+9d", "만료", "만료 임박", "승급 후보", "보류",
		"badge--alert", "badge--warn",
		"모순", "중복", "미접촉", ">90<span", "일 미접촉",
		`href="/graph"`,
		"lineage-node", "lineage-children",
		"conf_floor", "0.85", "tuning-card", "tuning-cur", "tuning-def", "오버라이드",
		"ops-dot--ok", "ops-dot--warn", "ops-dot--fail", "ops-dot--skip",
		`>2</span>건`, `data-i18n="tab.ops.hidden"`,
		"native", "mode",
		`class="ops-cnt-value num">7<`,
		`data-i18n="tab.pending.hint"`,
		`class="chip chip--alert"`,
		`class="suspect-grid"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("tabs_area 렌더 결과에 %q 없음", want)
		}
	}
}

func TestTabsHealthAllNormal(t *testing.T) {
	data := tabsTestData()
	data.Tabs.Health = ops.HealthTab{AllNormal: true, Signals: healthSignals(9)}
	html := renderTabsArea(t, data)
	if !strings.Contains(html, `data-i18n="tab.health.all_clear"`) {
		t.Error("전체 정상 배너 없음")
	}
	if got := strings.Count(html, "signal-status signal-status--ok"); got != 9 {
		t.Errorf("signal-status--ok 수 = %d, want 9", got)
	}
	if strings.Contains(html, `class="signal-status signal-status--warn"`) {
		t.Error("정상 상태에서 warn 톤 렌더됨")
	}
}

func TestTabsPencilValues(t *testing.T) {
	data := tabsTestData()
	data.Tabs.Health = ops.HealthTab{AllNormal: true, Signals: healthSignals(9)}
	data.Tabs.Ops = ops.OpsTab{
		Checks:          []ops.OpsCheckChip{{Name: "engine", Status: "ok"}},
		SuspectsPreview: []ops.MaintainSuspect{{Kind: "dup", IDs: []int{1019}, Topic: "로그 홀더 조건"}},
		HiddenCount:     2,
	}
	html := renderTabsArea(t, data)
	for _, want := range []string{
		"모든 신호 문제 없음",
		"min-height:44px;background:var(--surface-sunken)",
		"border-color:transparent;color:var(--text-primary);font-weight:600",
		"#flint-tabs .ops-tile-head .badge{font-size:9px;padding:1px 5px;border-radius:4px}",
		"padding:16px;flex-direction:column;gap:14px",
		"#flint-tabs>#flint-tab-pending-panel,#flint-tabs>#flint-tab-maintain-panel{gap:10px}",
		"background:var(--status-ok-bg);border-radius:10px;padding:14px 16px",
		"width:10px;height:10px;border-radius:5px",
		"repeat(3,minmax(0,1fr));gap:10px",
		"gap:5px;padding:10px 12px;border-radius:9px;background:var(--surface-sunken)",
		"outline:1px solid var(--line);outline-offset:-0.5px",
		"padding:1px 6px;border-radius:4px;font-size:9px",
		"font-size:9px;color:var(--text-muted)",
		"gap:7px;padding:10px 12px;border-radius:9px",
		"repeat(2,minmax(0,1fr));gap:10px",
		"font-size:12px;font-weight:600;color:var(--text-primary);overflow:hidden;text-overflow:ellipsis;white-space:nowrap",
		"gap:4px;flex:1 1 0;min-width:0;padding:9px 11px;border-radius:8px",
		"border:1px dashed var(--line)",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("탭 인라인 CSS에 pencil 값 %q 없음", want)
		}
	}
	if strings.Contains(html, "margin-top:16px") {
		t.Error("탭 바디 margin-top 잔존 — pencil은 padding 16px·gap 14px")
	}
	if strings.Contains(html, "width:162px") || strings.Contains(html, "min-height:55px") {
		t.Error("고정 폭/최소높이 타일 잔존 — pencil은 flex 1 1 0")
	}
}

func TestTabsSigGridAndBodyPaddingRegression(t *testing.T) {
	data := tabsTestData()
	data.Tabs.Health = ops.HealthTab{AllNormal: true, Signals: healthSignals(9)}
	html := renderTabsArea(t, data)
	for _, want := range []string{
		"#flint-tabs>.tab-panel{padding:16px;flex-direction:column;gap:14px}",
		"#flint-tabs .signal-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px}",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("건강 신호 3열/바디 패딩 규칙 없음: %q", want)
		}
	}
	media768 := regexp.MustCompile(`@media \(max-width:768px\)\{[^@]*\}`).FindString(html)
	if media768 == "" {
		t.Fatal("768 반응형 블록 없음")
	}
	for _, want := range []string{
		"#flint-tabs .signal-grid{grid-template-columns:repeat(2,minmax(0,1fr))}",
		"#flint-tabs .suspect-grid{grid-template-columns:repeat(2,minmax(0,1fr))}",
	} {
		if !strings.Contains(media768, want) {
			t.Errorf("768 그리드 축소 규칙 없음: %q", want)
		}
	}
	if !strings.Contains(html, "#flint-tabs .signal-grid,#flint-tabs .suspect-grid,#flint-tabs .pending-grid,#flint-tabs .tuning-grid{grid-template-columns:minmax(0,1fr)}") {
		t.Error("390 단일열 축소 규칙 없음")
	}
}

func TestTabsPanelDisplayCascade(t *testing.T) {
	html := renderTabsArea(t, tabsTestData())
	if !strings.Contains(html, "#flint-tabs>.tab-panel{display:none}") {
		t.Error("비활성 패널 display:none 규칙 없음")
	}
	for i := 1; i <= 5; i++ {
		want := fmt.Sprintf(":checked~.tab-panel:nth-of-type(%d){display:flex}", i)
		if !strings.Contains(html, want) {
			t.Errorf("활성 패널 %d display:flex 규칙 없음", i)
		}
	}
	panelRule := regexp.MustCompile(`#flint-tabs>\.tab-panel\{[^}]*\}`)
	for _, m := range panelRule.FindAllString(html, -1) {
		if m == "#flint-tabs>.tab-panel{display:none}" {
			continue
		}
		if strings.Contains(m, "display:") {
			t.Errorf("레이아웃 규칙이 display를 덮어씀: %s", m)
		}
	}
}

func TestTabsPendingUnavailableAndEmpty(t *testing.T) {
	off := tabsTestData()
	off.Tabs.Pending = ops.PendingTab{Err: "pending unavailable"}
	html := renderTabsArea(t, off)
	if !strings.Contains(html, `data-i18n="tab.pending.unavailable"`) {
		t.Error("pending 불가 안내 없음")
	}
	empty := tabsTestData()
	empty.Tabs.Pending = ops.PendingTab{Available: true}
	html = renderTabsArea(t, empty)
	if !strings.Contains(html, `data-i18n="tab.pending.empty"`) {
		t.Error("pending 없음 안내 없음")
	}
	if strings.Contains(html, `class="pending-grid"`) {
		t.Error("빈 pending에 그리드 렌더됨")
	}
}

func TestTabsMaintainEmpty(t *testing.T) {
	data := tabsTestData()
	data.Tabs.Maintain = ops.MaintainTab{Available: true}
	html := renderTabsArea(t, data)
	if !strings.Contains(html, `data-i18n="tab.maintenance.empty"`) {
		t.Error("유지보수 빈 상태 안내 없음")
	}
	if strings.Contains(html, `class="suspect-card"`) || strings.Contains(html, "lineage-tree") {
		t.Error("빈 유지보수에 용의 카드·계보 렌더됨")
	}
}

func TestTabsTuningUnavailable(t *testing.T) {
	data := tabsTestData()
	data.Tabs.Tuning = ops.TuningTab{}
	html := renderTabsArea(t, data)
	if !strings.Contains(html, `data-i18n="tab.tuning.unavailable"`) {
		t.Error("튜닝 불가 안내 없음")
	}
	if strings.Contains(html, `class="tuning-grid"`) {
		t.Error("불가 상태에서 튜닝 그리드 렌더됨")
	}
}

func TestTabFootRemoved(t *testing.T) {
	data := tabsTestData()
	data.PollOn = false
	html := renderTabsArea(t, data)
	if strings.Contains(html, `tab-foot`) {
		t.Error("tab-foot 마크업/CSS가 렌더됨")
	}
	if strings.Contains(html, `data-i18n="nav.auto_refresh_on"`) {
		t.Error("탭 영역에서 자동 갱신 안내가 렌더됨")
	}
	if strings.Contains(html, `data-i18n="common.as_of"`) {
		t.Error("탭 영역에서 as_of 스탬프가 렌더됨")
	}
}

func TestTabsOverridesStub(t *testing.T) {
	tmpl := template.New("serve_page")
	if _, err := tmpl.Parse(`{{define "tabs_area"}}{{end}}`); err != nil {
		t.Fatalf("parse stub: %v", err)
	}
	if _, err := tmpl.Parse(serveTabsTmpl); err != nil {
		t.Fatalf("parse serveTabsTmpl: %v", err)
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "tabs_area", tabsTestData()); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(buf.String(), `id="flint-tabs"`) {
		t.Error("등록된 serveTabsTmpl이 빈 스텁 define을 덮어써야 함")
	}
}

type tabsFakeStore struct {
	wire.HistoryStubs
}

func (f *tabsFakeStore) Migrate(ctx context.Context) error { return nil }
func (f *tabsFakeStore) InsertBatch(ctx context.Context, r []map[string]any) ([]int, error) {
	return nil, nil
}
func (f *tabsFakeStore) ExistsHash(ctx context.Context, hash string) (bool, error) {
	return false, nil
}
func (f *tabsFakeStore) ExistsProject(ctx context.Context, name string) (bool, error) {
	return false, nil
}
func (f *tabsFakeStore) Commit(ctx context.Context, msg string) (string, error) {
	return "abc123", nil
}
func (f *tabsFakeStore) Ping(ctx context.Context) error { return nil }
func (f *tabsFakeStore) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
	return nil, nil
}
func (f *tabsFakeStore) Close() {}

func TestTabsBuilderSeam(t *testing.T) {
	fake := tabsTestData()
	fake.Tabs.Health = ops.HealthTab{AllNormal: true, Signals: healthSignals(9)}
	saved := BuildTabsData
	t.Cleanup(func() { BuildTabsData = saved })
	if os.Getenv("SUPERLITE_REAL") != "1" {
		BuildTabsData = func(context.Context, wire.Store, ops.ReportOutput) ops.TabsData {
			return fake.Tabs
		}
	}
	var st wire.Store
	if os.Getenv("SUPERLITE_REAL") == "1" {
		st = &tabsFakeStore{}
	}
	data := BuildTabsData(context.Background(), st, ops.ReportOutput{})
	html := renderTabsArea(t, Data{Tabs: data, Poll: 30, PollOn: true, GeneratedAt: time.Now().Format("Jan 2")})
	if got := strings.Count(html, `type="radio"`); got != 5 {
		t.Errorf("빌더 결과 라디오 = %d, want 5", got)
	}
}
