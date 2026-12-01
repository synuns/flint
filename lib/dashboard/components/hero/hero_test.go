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
	if data.Banner.Title != "" {
		t.Fatalf("normal state banner title = %q, want empty", data.Banner.Title)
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
	if data.Banner.Title != "건강 신호 2건 — 확인 필요" {
		t.Fatalf("banner title = %q", data.Banner.Title)
	}
	if !strings.Contains(data.Banner.Sub, "9건 (dead_knowledge) · 31% (recall_led_below_goal)") {
		t.Fatalf("banner sub = %q", data.Banner.Sub)
	}
	if data.Banner.Link != "2건 처리하기 →" {
		t.Fatalf("banner link = %q", data.Banner.Link)
	}
	html := renderHero(t, data)
	if !strings.Contains(html, "hero-banner is-alert") {
		t.Fatal("alert state must render hero-banner")
	}
	if !strings.Contains(html, "건강 신호 2건 — 확인 필요") {
		t.Fatal("banner title not rendered")
	}
	if !strings.Contains(html, `href="#flint-tab-health"`) {
		t.Fatal("banner link anchor missing")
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
	if s[0].Value != "42" || s[0].Unit != "건" || s[0].Note != "90일 미접근 4건 · 무독 9건" {
		t.Fatalf("active stat = %+v", s[0])
	}
	if s[1].Value != "61" || s[1].Unit != "% · 7일" || s[1].Spark == "" || s[1].SparkFill == "" {
		t.Fatalf("hit_pct stat = %+v", s[1])
	}
	if s[1].Note != "빈 검색 12%" {
		t.Fatalf("hit_pct note = %q", s[1].Note)
	}
	if s[2].Value != "23" || s[2].Unit != "회 · 7일" || s[2].Note != "—" {
		t.Fatalf("dup_prevented stat = %+v", s[2])
	}
	if s[3].Value != "7" || s[3].Delta != "최고령 +3d" || s[3].DeltaTone != "warn" || s[3].Note != "만료 임박 1건" {
		t.Fatalf("pending stat = %+v", s[3])
	}
	html := renderHero(t, data)
	if !strings.Contains(html, "delta-chip delta-chip--warn") {
		t.Fatal("warn delta chip not rendered")
	}
	if !strings.Contains(html, "spark-line") {
		t.Fatal("spark svg not rendered")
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
