package tabs

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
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

func fullTabsData() Data {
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
		},
		Tuning: ops.TuningTab{
			Available:    true,
			AutoMode:     "shadow",
			LastShadowAt: "12-09 08:15",
			Rows: []ops.TuningRow{
				{Key: "conf_floor", Value: "0.85", Default: "0.75", Consumer: "회상 신뢰도 바닥", Override: true},
				{Key: "stale_days", Value: "90", Default: "90"},
			},
			TierCaps: []ops.TuningTierCap{
				{Channel: "manual", Value: 1, Default: 1, ValueText: "1", WidthPct: 100},
				{Channel: "hook", Value: 0.9, Default: 0.9, ValueText: "0.9", WidthPct: 90},
				{Channel: "import", Value: 0.8, Default: 0.8, ValueText: "0.8", WidthPct: 80},
			},
			Changes: []ops.TuningChange{
				{Key: "conf_floor", OldValue: "0.80", NewValue: "0.85", Origin: "auto", Trigger: "zero_near_high", Rationale: "빈 검색 근접 대응", TS: "11-27 14:02"},
				{Key: "stale_days", OldValue: "90", NewValue: "75", Origin: "manual", Trigger: "", Rationale: "저장 성장에 맞춰 조정", TS: "11-24 09:31"},
			},
			Predictions: []ops.TuningPrediction{
				{Key: "conf_floor", Cur: "0.80", New: "0.85", Trigger: "zero_near_high", Rationale: "빈 검색 근접 31% → 24% 예상"},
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
		},
	}
	data.Report.Curation.ApproveDone = 7
	return data
}

func TestTabsSixRadios(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	if got := strings.Count(html, `type="radio"`); got != 6 {
		t.Errorf("라디오 입력 = %d, want 6", got)
	}
	for _, id := range []string{"flint-tab-health", "flint-tab-pending", "flint-tab-maintain", "flint-tab-tuning", "flint-tab-ops", "flint-tab-knowledge"} {
		if !strings.Contains(html, `id="`+id+`"`) || !strings.Contains(html, `for="`+id+`"`) {
			t.Errorf("탭 %s 입력/라벨 쌍 없음", id)
		}
	}
	if !strings.Contains(html, `#flint-tabs>input:nth-of-type(6):checked~.tab-panel:nth-of-type(6){display:flex}`) {
		t.Error("여섯 번째 패널 활성 display:flex 규칙 없음")
	}
	for _, want := range []string{
		"미터링 침묵",
		"계측 배선 점검",
		"#201", "+9d",
		"포트 구성", "경과", "90",
		"0.80 → 0.85", "11-27 14:02",
		`class="ops-cnt-value num">7<`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("tabs_area 렌더 결과에 %q 없음", want)
		}
	}
}

func TestTabsPencilValues(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	for _, want := range []string{
		"background:var(--fill-muted);border-radius:8px;padding:1px 6px",
		"font-family:var(--font-mono),monospace;font-size:10px;font-weight:600;color:var(--text-secondary)",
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
		"font-size:12px;font-weight:600;color:var(--text-primary)",
		"gap:4px;min-width:0;padding:9px 11px;border-radius:8px",
		"border:1px dashed var(--line)",
		"height:7px;border-radius:4px",
		"padding:0px 4px",
		"width:14px",
		"width:1px;height:22px",
		"gap:1px",
		"gap:6px;padding:10px 12px;border-radius:9px",
		"font-size:16px;font-weight:600",
		"color:var(--accent-bright)",
		"padding:2px 7px;border-radius:5px",
		"padding:2px 8px;border-radius:5px",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("탭 인라인 CSS에 pencil 값 %q 없음", want)
		}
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
	if !strings.Contains(html, "#flint-tabs .signal-grid,#flint-tabs .suspect-grid,#flint-tabs .pending-grid,#flint-tabs .tuning-grid,#flint-tabs .tier-row,#flint-tabs .tl-grid{grid-template-columns:minmax(0,1fr)}") {
		t.Error("390 단일열 축소 규칙 없음")
	}
}

func TestTabsPanelDisplayCascade(t *testing.T) {
	html := renderTabsArea(t, tabsTestData())
	if !strings.Contains(html, "#flint-tabs>.tab-panel{display:none}") {
		t.Error("비활성 패널 display:none 규칙 없음")
	}
	for i := 1; i <= 6; i++ {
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

func TestTabsPendingVerdictBadgesAndActions(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	for _, want := range []string{
		`data-i18n="tab.pending.verdict.expire"`,
		`data-i18n="tab.pending.verdict.promote"`,
		`data-i18n="tab.pending.expiring_soon"`,
		`data-action="approve"`,
		`data-action="hold"`,
		`class="pbtn pbtn--approve"`,
		`class="pbtn pbtn--hold"`,
		`data-id="201"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("승인 카드에 %q 없음", want)
		}
	}
}

func TestTabsMaintainCards(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	for _, want := range []string{
		`suspect-card`,
		`#988 vs #1043`,
		`#1019 · #1043`,
		`data-i18n="tab.maintenance.supersede"`,
		`data-i18n="tab.maintenance.prune"`,
		`data-i18n="tab.maintenance.hint"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("유지보수 카드에 %q 없음", want)
		}
	}
}

func TestTabsTuningTierTimelineShadow(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	for _, want := range []string{
		`data-i18n="tab.tuning.tier_cap"`,
		`data-i18n="tab.tuning.tier.manual"`,
		`data-i18n="tab.tuning.tier.hook"`,
		`data-i18n="tab.tuning.tier.import"`,
		`width:100%`,
		`width:90%`,
		`width:80%`,
		`>1</span>`, `>0.9</span>`, `>0.8</span>`,
		`data-i18n="tab.tuning.changes"`,
		`timeline-rail`,
		`tl-dot--latest`,
		`0.80 → 0.85`,
		`data-i18n="tab.tuning.shadow"`,
		`data-i18n="tab.tuning.shadow.badge"`,
		`pred-cur`, `pred-arrow`, `pred-next`,
		`빈 검색 근접 31% → 24% 예상`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("튜닝 탭에 %q 없음", want)
		}
	}
}

func TestTabsTuningEmptyStates(t *testing.T) {
	data := tabsTestData()
	data.Tabs.Tuning = ops.TuningTab{Available: true, Rows: []ops.TuningRow{{Key: "conf_floor", Value: "0.8", Default: "0.8"}}}
	html := renderTabsArea(t, data)
	if !strings.Contains(html, `data-i18n="tab.tuning.changes.empty"`) {
		t.Error("변경 이력 빈 상태 없음")
	}
	if strings.Contains(html, `class="pred-card"`) {
		t.Error("예측 없을 때 pred 카드 렌더됨")
	}
}

func TestTabsTuningKeyGridAndAutoModeChip(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	for _, want := range []string{
		`data-i18n="tab.tuning.thresholds"`,
		`class="tuning-grid"`,
		`class="tkey-card"`,
		`tkey-key">conf_floor<`,
		`tkey-cur">0.85<`,
		`data-i18n-fmt="tab.tuning.default_fmt"`,
		`data-i18n-args="0.75"`,
		`data-i18n="tab.tuning.override"`,
		`회상 신뢰도 바닥`,
		`data-i18n-fmt="tab.tuning.auto_mode_fmt"`,
		`data-i18n-args="shadow"`,
		`data-i18n-fmt="tab.tuning.auto_last_fmt"`,
		`data-i18n-args="12-09 08:15"`,
		`#flint-tabs .tuning-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("튜닝 키 그리드/모드 칩에 %q 없음", want)
		}
	}
	if strings.Count(html, `class="tkey-card"`) != 4 {
		t.Error("튜닝 키 카드 4장(패널+아코디언) 미렌더")
	}

	empty := tabsTestData()
	empty.Tabs.Tuning = ops.TuningTab{Available: true}
	html = renderTabsArea(t, empty)
	if !strings.Contains(html, `data-i18n="tab.tuning.keys.empty"`) {
		t.Error("키 없음 빈 상태 안내 없음")
	}
	if strings.Contains(html, `class="tkey-card"`) {
		t.Error("키 없을 때 tkey 카드 렌더됨")
	}

	noShadowTS := tabsTestData()
	noShadowTS.Tabs.Tuning = ops.TuningTab{Available: true, AutoMode: "off", Rows: []ops.TuningRow{{Key: "conf_floor", Value: "0.8", Default: "0.8"}}}
	html = renderTabsArea(t, noShadowTS)
	if !strings.Contains(html, `data-i18n-args="off"`) {
		t.Error("auto_mode off 칩 없음")
	}
	if strings.Contains(html, `data-i18n-fmt="tab.tuning.auto_last_fmt"`) {
		t.Error("관측 시각 없을 때 last 칩 렌더됨")
	}
}

func TestTabsOpsHiddenStripLinkSwitchesTab(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	if !strings.Contains(html, `<label for="flint-tab-maintain" class="hidden-link" data-i18n-fmt="tab.ops.hidden_full"`) {
		t.Error(`hidden-strip must be <label for="flint-tab-maintain" class="hidden-link">`)
	}
}

func TestTabsOpsDoctorTiles(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	for _, want := range []string{
		`data-i18n-fmt="tab.ops.head"`,
		`data-i18n-fmt="tab.ops.head_sub"`,
		`ops-tile--warn`, `ops-tile--fail`,
		`ops-dot--ok`, `ops-dot--warn`, `ops-dot--fail`, `ops-dot--skip`,
		`data-i18n-fmt="tab.ops.maintain_compact"`,
		`data-i18n-fmt="tab.ops.hidden_full"`,
		`data-i18n="tab.ops.curation"`,
		`data-i18n="tab.ops.cnt.approve_done"`,
		`data-i18n="tab.ops.cnt.supersede_err"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("운영 탭에 %q 없음", want)
		}
	}
}

func TestTabsOpsDoctorGridCSS(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	for _, want := range []string{
		`#flint-tabs .ops-grid{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:8px}`,
		`#flint-tabs .ops-tile-name{flex:1;min-width:0;font-size:11px;font-weight:600;line-height:1.35;color:var(--text-primary);overflow-wrap:break-word}`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("자가진단 그리드 CSS에 %q 없음", want)
		}
	}
	if strings.Contains(html, `#flint-tabs .ops-tile-name{font-size:11px;font-weight:600;color:var(--text-primary);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}`) {
		t.Error("자가진단 타일 라벨에 ellipsis 잔존")
	}
}

func TestTabsOpsCardsOneLineLayout(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	for _, want := range []string{
		`#flint-tabs .ops-tile{display:flex;align-items:center;gap:4px;min-width:0;padding:9px 11px;`,
		`#flint-tabs .ops-mc-id{font-family:var(--font-mono),monospace;font-size:11px;font-weight:600;color:var(--text-primary);white-space:nowrap;flex:none}`,
		`#flint-tabs .ops-mc-why{flex:1;min-width:0;font-size:10px;color:var(--text-secondary);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}`,
		`#flint-tabs .ops-cnt{display:flex;align-items:baseline;gap:5px;min-width:0;padding:9px 11px;`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("운영 카드 한 줄 배치 CSS에 %q 없음", want)
		}
	}
	if strings.Contains(html, `ops-tile-head`) || strings.Contains(html, `ops-tile-spacer`) {
		t.Error("자가진단 타일에 세로 스택 래퍼 잔존")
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
	if strings.Contains(html, `class="pending-card"`) {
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
	if strings.Contains(html, `class="suspect-card"`) {
		t.Error("빈 유지보수에 용의 카드 렌더됨")
	}
}

func TestTabsTuningUnavailable(t *testing.T) {
	data := tabsTestData()
	data.Tabs.Tuning = ops.TuningTab{}
	html := renderTabsArea(t, data)
	if !strings.Contains(html, `data-i18n="tab.tuning.unavailable"`) {
		t.Error("튜닝 불가 안내 없음")
	}
	if strings.Contains(html, `class="tier-card"`) {
		t.Error("불가 상태에서 tier 카드 렌더됨")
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

func TestTabsKnowledgePanel(t *testing.T) {
	html := renderTabsArea(t, tabsTestData())
	for _, want := range []string{
		`id="flint-tab-knowledge-panel"`,
		`id="knowledge-list"`,
		`id="knowledge-detail"`,
		`id="knowledge-claim-filter"`,
		`id="knowledge-search"`,
		`data-i18n="tab.knowledge"`,
		`data-i18n-placeholder="tab.knowledge.search_ph"`,
		`data-i18n="tab.knowledge.empty"`,
		`data-i18n="tab.knowledge.loading"`,
		`data-i18n-fmt="tab.knowledge.total_fmt"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("지식 패널에 %q 없음", want)
		}
	}
}

func TestTabsKnowledgeAccordion(t *testing.T) {
	html := renderTabsArea(t, fullTabsData())
	if got := strings.Count(html, `class="tabs-accordion-item"`); got != 6 {
		t.Errorf("모바일 아코디언 항목 = %d, want 6", got)
	}
	for _, id := range []string{"flint-accordion-health", "flint-accordion-pending", "flint-accordion-maintain", "flint-accordion-tuning", "flint-accordion-ops", "flint-accordion-knowledge"} {
		if !strings.Contains(html, `id="`+id+`"`) {
			t.Errorf("아코디언 항목 %s 없음", id)
		}
	}
	if !strings.Contains(html, `id="flint-accordion-knowledge"`) {
		t.Error("knowledge 아코디언 항목 없음")
	}
	if got := strings.Count(html, `id="knowledge-list"`); got != 1 {
		t.Errorf("knowledge-list id = %d회, want 패널 1회 — 아코디언 이중 렌더로 id 중복", got)
	}
	if got := strings.Count(html, `id="knowledge-detail"`); got != 1 {
		t.Errorf("knowledge-detail id = %d회, want 패널 1회", got)
	}
}

func TestTabsKnowledgeCSSTokens(t *testing.T) {
	rawBytes, err := os.ReadFile(filepath.Join("..", "..", "assets", "components", "tabs.css"))
	if err != nil {
		t.Fatalf("tabs.css 읽기 실패: %v", err)
	}
	raw := string(rawBytes)
	stripped := regexp.MustCompile(`@media[^{]*\{`).ReplaceAllString(raw, "")
	rules := regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(stripped, -1)
	hexRe := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	colorProps := map[string]bool{
		"color": true, "background": true, "background-color": true,
		"border": true, "border-top": true, "border-bottom": true,
		"border-left": true, "border-right": true,
		"border-color": true, "outline": true, "outline-color": true,
	}
	count := 0
	for _, m := range rules {
		sel, body := m[1], m[2]
		if !strings.Contains(sel, ".knowledge-") {
			continue
		}
		count++
		if hexRe.MatchString(body) {
			t.Errorf("%s: hex 색 리터럴 금지", strings.TrimSpace(sel))
		}
		for _, decl := range strings.Split(body, ";") {
			kv := strings.SplitN(decl, ":", 2)
			if len(kv) != 2 {
				continue
			}
			prop := strings.TrimSpace(kv[0])
			if !colorProps[prop] {
				continue
			}
			if !strings.Contains(kv[1], "var(") {
				t.Errorf("%s: %s 값이 var() 토큰이 아님: %q", strings.TrimSpace(sel), prop, strings.TrimSpace(kv[1]))
			}
		}
	}
	if count == 0 {
		t.Fatal("tabs.css에 .knowledge- 규칙 없음")
	}
	for _, want := range []string{".knowledge-grid", ".knowledge-card", ".knowledge-detail", ".knowledge-search", ".knowledge-claim-select"} {
		if !strings.Contains(raw, want) {
			t.Errorf("tabs.css에 %s 선택자 없음", want)
		}
	}
}

func TestTabsKnowledgeCSSSelectorParity(t *testing.T) {
	rawBytes, err := os.ReadFile(filepath.Join("..", "..", "assets", "components", "tabs.css"))
	if err != nil {
		t.Fatalf("tabs.css 읽기 실패: %v", err)
	}
	raw := string(rawBytes)
	appBytes, err := os.ReadFile(filepath.Join("..", "..", "assets", "app.js"))
	if err != nil {
		t.Fatalf("app.js 읽기 실패: %v", err)
	}
	app := string(appBytes)
	tmplBytes, err := os.ReadFile("serve_tabs.tmpl.html")
	if err != nil {
		t.Fatalf("serve_tabs 템플릿 읽기 실패: %v", err)
	}
	tmpl := string(tmplBytes)
	classRe := regexp.MustCompile(`\.knowledge-([a-z-]+)`)
	seen := map[string]bool{}
	for _, m := range classRe.FindAllStringSubmatch(raw, -1) {
		cls := m[1]
		if seen[cls] {
			continue
		}
		seen[cls] = true
		if !strings.Contains(app, cls) && !strings.Contains(tmpl, "knowledge-"+cls) {
			t.Errorf("tabs.css 선택자 .knowledge-%s 가 tmpl·app.js 어디에도 없음 (죽은 선택자)", cls)
		}
	}
	for _, cls := range []string{"card-topic", "card-meta", "card-stats", "card-tags"} {
		if !strings.Contains(raw, ".knowledge-"+cls) {
			t.Errorf("tabs.css에 .knowledge-%s 규칙 없음 — app.js 카드가 실제 사용", cls)
		}
		if !strings.Contains(app, "knowledge-"+cls) {
			t.Errorf("app.js가 knowledge-%s 클래스를 생성하지 않음", cls)
		}
	}
}

func TestTabsBuilderSeam(t *testing.T) {
	fake := fullTabsData()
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
	if got := strings.Count(html, `type="radio"`); got != 6 {
		t.Errorf("빌더 결과 라디오 = %d, want 6", got)
	}
}
