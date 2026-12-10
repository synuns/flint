package hero

import (
	"html/template"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/dashboard"
	"github.com/synuns/flint/lib/ops"
)

func renderHero(t *testing.T, data HeroData) string {
	t.Helper()
	tmpl, err := template.New("root").Parse(heroTmpl)
	if err != nil {
		t.Fatalf("parse heroTmpl: %v", err)
	}
	def := tmpl.Lookup("hero")
	if def == nil {
		t.Fatal("template define \"hero\" not found")
	}
	var b strings.Builder
	if err := def.Execute(&b, data); err != nil {
		t.Fatalf("execute hero: %v", err)
	}
	return b.String()
}

func heroReport() dashboard.ReportOutput {
	rep := dashboard.ReportOutput{}
	rep.Days = []dashboard.ReportDay{
		{Date: "2026-11-29", Read: 3},
		{Date: "2026-11-30", Read: 5},
		{Date: "2026-12-01", Read: 2},
	}
	rep.Counts.Active = 42
	rep.Counts.Pending = 7
	rep.Stale.Days90 = 4
	rep.Stale.NeverRead = 9
	rep.ZeroPct = 12
	rep.Effect.HitPct = 61
	rep.Effect.DupPrevented = 23
	return rep
}

func heroTabs() dashboard.TabsData {
	tabs := dashboard.TabsData{}
	tabs.Pending.Items = []ops.PendingItemCard{
		{ID: 1, AgeDays: 3, ExpiringSoon: true},
		{ID: 2, AgeDays: 1, ExpiringSoon: false},
	}
	return tabs
}

func TestHeroTemplateDefineExists(t *testing.T) {
	tmpl, err := template.New("root").Parse(heroTmpl)
	if err != nil {
		t.Fatalf("parse heroTmpl: %v", err)
	}
	if tmpl.Lookup("hero") == nil {
		t.Fatal("template define \"hero\" not found")
	}
}

func TestHeroNormalStateOmitsBanner(t *testing.T) {
	rep := heroReport()
	data := newHeroData(rep, 7, heroTabs())
	if data.Banner.N != 0 {
		t.Fatalf("normal state banner N = %d, want 0", data.Banner.N)
	}
	html := renderHero(t, data)
	if strings.Contains(html, "hero-banner") {
		t.Fatal("normal state must not render hero-banner")
	}
	if !strings.Contains(html, `data-hero="hero"`) {
		t.Fatal("hero section wrapper missing")
	}
	if !strings.Contains(html, `id="injection-preview"`) {
		t.Fatal("hero headline missing")
	}
}

func TestHeroAlertStateRendersBanner(t *testing.T) {
	rep := heroReport()
	rep.Diagnosis = []dashboard.DiagnosisItem{
		{Signal: "dead_knowledge", Value: "9건"},
		{Signal: "recall_led_below_goal", Value: "31%"},
	}
	data := newHeroData(rep, 7, heroTabs())
	if data.Banner.N != 2 {
		t.Fatalf("banner N = %d, want 2", data.Banner.N)
	}
	if !strings.Contains(data.Banner.SubParts, "9건 (dead_knowledge) · 31% (recall_led_below_goal)") {
		t.Fatalf("banner subParts = %q", data.Banner.SubParts)
	}
	html := renderHero(t, data)
	for _, want := range []string{
		"hero-banner is-alert",
		`data-i18n-fmt="hero.banner.title" data-i18n-args="2"`,
		`>건강 신호 2건 — 확인 필요<`,
		`data-i18n="hero.banner.sub_suffix"`,
		`data-i18n-fmt="hero.banner.link" data-i18n-args="2"`,
		`>2건 처리하기 →<`,
		`href="#flint-tab-health"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("banner html missing %s", want)
		}
	}
}

func TestHeroStatsFields(t *testing.T) {
	rep := heroReport()
	data := newHeroData(rep, 7, heroTabs())
	if len(data.Stats) != 4 {
		t.Fatalf("stats count = %d, want 4", len(data.Stats))
	}
	wantKeys := []string{"hero.stat.active", "hero.stat.hit_pct", "hero.stat.dup_prevented", "hero.stat.pending"}
	for i, k := range wantKeys {
		if data.Stats[i].Key != k {
			t.Fatalf("stats[%d].Key = %q, want %q", i, data.Stats[i].Key, k)
		}
	}
	s := data.Stats
	if s[0].Value != "42" || s[0].Days90 != 4 || s[0].NeverRead != 9 {
		t.Fatalf("active stat = %+v", s[0])
	}
	if s[1].Value != "61" || s[1].Days != 7 || s[1].Spark == "" || s[1].SparkFill == "" || s[1].ZeroPct != 12 {
		t.Fatalf("hit_pct stat = %+v", s[1])
	}
	if s[2].Value != "23" || s[2].Days != 7 || s[2].Savings != "" {
		t.Fatalf("dup_prevented stat = %+v", s[2])
	}
	if s[3].Value != "7" || s[3].DeltaTone != "warn" || s[3].MaxAge != 3 || s[3].ExpiringSoon != 1 {
		t.Fatalf("pending stat = %+v", s[3])
	}
	html := renderHero(t, data)
	for _, want := range []string{
		`data-i18n="hero.unit.count"`,
		`data-i18n-fmt="hero.unit.pct_days" data-i18n-args="7"`,
		`data-i18n-fmt="hero.unit.calls_days" data-i18n-args="7"`,
		`data-i18n-fmt="hero.note.stale" data-i18n-args="4,9"`,
		`>90일 미접근 4건 · 무독 9건<`,
		`data-i18n-fmt="hero.note.zero" data-i18n-args="12"`,
		`data-i18n-fmt="hero.note.expiring" data-i18n-args="1"`,
		`data-i18n-fmt="hero.delta.oldest" data-i18n-args="3"`,
		"delta-chip delta-chip--warn",
		"spark-line",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("stats html missing %s", want)
		}
	}
}

func TestHeroSavingsNoteKey(t *testing.T) {
	rep := heroReport()
	rep.Effect.Cost.SavingsLowerBoundBytes = 40140
	data := newHeroData(rep, 7, heroTabs())
	if data.Stats[2].Savings != "39.2KB" {
		t.Fatalf("savings = %q, want 39.2KB", data.Stats[2].Savings)
	}
	html := renderHero(t, data)
	if !strings.Contains(html, `data-i18n-fmt="hero.note.savings" data-i18n-args="39.2KB"`) {
		t.Fatal("savings note fmt key missing")
	}
	if !strings.Contains(html, ">절약 ≈ 39.2KB<") {
		t.Fatal("savings note korean render missing")
	}
}

func TestHeroHelpBtnMetricDescriptions(t *testing.T) {
	data := newHeroData(heroReport(), 7, heroTabs())
	html := renderHero(t, data)
	for _, want := range []string{
		`data-i18n-title="hero.help.active"`,
		`data-i18n-title="hero.help.hit_pct"`,
		`data-i18n-title="hero.help.dup_prevented"`,
		`data-i18n-title="hero.help.pending"`,
		`title="활성 지식 수 — status가 active인 지식 행, 무효화·pending·만료 제외. 90일 미접근·무독은 보조 지표로 별도 집계"`,
		`title="검색 적중률 = (회상 reads − 빈 검색) ÷ 전체 회상 reads · 리포트 기간 일별 합산 기준"`,
		`title="리포트 기간 동안 content_hash가 기존 지식과 같아 저장을 건너뛴 중복 쓰기 수 — 절약 하한은 차단 건수 × 요약 평균 바이트"`,
		`title="status가 pending인 승인 대기 지식 수 — 승급·병합·만료 판정 대기. 최고령 대기 일수와 만료 임박 건수 표기"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("help html missing %s", want)
		}
	}
	for _, stale := range []string{
		`title="Active knowledge"`,
		`title="Recall hit rate"`,
		`title="Duplicates prevented"`,
		`title="Pending approvals"`,
	} {
		if strings.Contains(html, stale) {
			t.Errorf("help html must not contain english def title %s", stale)
		}
	}
}

func TestHeroHeadlineHelpFixedHint(t *testing.T) {
	data := newHeroData(heroReport(), 7, heroTabs())
	html := renderHero(t, data)
	if !strings.Contains(html, `data-i18n-title="hero.headline_hint"`) {
		t.Fatal("headline help i18n key missing")
	}
	if !strings.Contains(html, `title="세션 시작 시 주입되는 [flint] 헤드라인"`) {
		t.Fatal("headline help fixed hint missing")
	}
	if data.Headline != "" && strings.Contains(html, `title="`+data.Headline+`"`) {
		t.Fatal("headline help must not leak headline data as title")
	}
}

func TestHeroStatAlertMapping(t *testing.T) {
	rep := heroReport()
	rep.Diagnosis = []dashboard.DiagnosisItem{
		{Signal: "dead_knowledge", Value: "9건"},
		{Signal: "recall_led_below_goal", Value: "31%"},
		{Signal: "pending_backlog", Value: "7건"},
	}
	data := newHeroData(rep, 7, heroTabs())
	if !data.Stats[0].Alert || !data.Stats[1].Alert || !data.Stats[3].Alert {
		t.Fatalf("alert mapping = %+v", data.Stats)
	}
	if data.Stats[2].Alert {
		t.Fatal("dup_prevented must not map to alert")
	}
	html := renderHero(t, data)
	if got := strings.Count(html, "is-alert"); got != 4 {
		t.Fatalf("is-alert occurrences = %d, want 4 (banner + 3 stats)", got)
	}
}
