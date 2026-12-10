package topbar

import (
	"bytes"
	"html/template"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
)

func NewTopbarDataForTest() *TopbarData {
	return newTopbarData(
		db.EngineInfo{Kind: "doltgres", Version: "0.9.4"},
		true,
		[]TopbarDB{{Name: "demo_db", Current: true}},
		7,
		30,
		"Dec 1",
	)
}

func parseTopbarTmpl(t *testing.T) *template.Template {
	t.Helper()
	tmpl := template.New("serve_page")
	if _, err := tmpl.Parse(topbarTmpl); err != nil {
		t.Fatalf("parse topbarTmpl: %v", err)
	}
	return tmpl
}

func TestTopbarDefineExists(t *testing.T) {
	if !strings.Contains(topbarTmpl, `{{define "topbar"}}`) {
		t.Fatal(`topbarTmpl must contain {{define "topbar"}}`)
	}
	tmpl := template.New("serve_page")
	if _, err := tmpl.Parse(topbarTmpl); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if tmpl.Lookup("topbar") == nil {
		t.Fatal(`template "topbar" not defined after parse`)
	}
}

func TestTopbarUsesTopbarScope(t *testing.T) {
	if !strings.Contains(topbarTmpl, `{{with .Topbar}}`) {
		t.Fatal(`topbarTmpl must scope markup under {{with .Topbar}}`)
	}
	for _, forbidden := range []string{".Report.", ".Stats.", ".Banner.", ".Headline", ".Charts", ".LoopBand", ".Tabs", ".Heat"} {
		if strings.Contains(topbarTmpl, forbidden) {
			t.Fatalf("topbarTmpl must not reference page-level field %s", forbidden)
		}
	}
}

func TestTopbarBindsFields(t *testing.T) {
	tmpl := parseTopbarTmpl(t)
	data := struct {
		Topbar *TopbarData
	}{Topbar: NewTopbarDataForTest()}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "topbar", data); err != nil {
		t.Fatalf("execute: %v", err)
	}
	got := buf.String()
	for _, want := range []string{
		`id="topbar"`,
		`<span class="brand-name">flint</span>`,
		"doltgres 0.9.4",
		`<time class="mono">`,
		`<span class="mono poll-secs">30s</span>`,
		`id="refresh"`,
		`id="gear-btn"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("render missing %q", want)
		}
	}
}

func TestTopbarHelpSwitchRemoved(t *testing.T) {
	for _, forbidden := range []string{"help-toggle", "switch-pill", "switch-knob", "switch-label", "role=\"switch\"", "설명 보기"} {
		if strings.Contains(topbarTmpl, forbidden) {
			t.Errorf("topbarTmpl must not contain %q after help switch removal", forbidden)
		}
	}
}

func TestTopbarRefreshIconButton(t *testing.T) {
	tmpl := parseTopbarTmpl(t)
	data := struct {
		Topbar *TopbarData
	}{Topbar: NewTopbarDataForTest()}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "topbar", data); err != nil {
		t.Fatalf("execute: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, `class="btn btn--icon btn-refresh" id="refresh"`) {
		t.Error("refresh button must use btn--icon with id refresh")
	}
	if !strings.Contains(got, `aria-label="새로고침"`) {
		t.Error("refresh icon button must carry aria-label")
	}
	if !strings.Contains(got, "<svg") || !strings.Contains(got, "M21 3v5h-5") {
		t.Error("refresh button must inline the refresh-cw svg")
	}
	if strings.Contains(got, ">새로고침</button>") {
		t.Error("refresh button must not render a text label")
	}
}

func TestTopbarGeneratedAtShortDate(t *testing.T) {
	d := NewTopbarDataForTest()
	if !regexp.MustCompile(`^\d{2}\.\d{2}\.\d{2}$`).MatchString(d.GeneratedAt) {
		t.Errorf("GeneratedAt must be yy.mm.dd, got %q", d.GeneratedAt)
	}
}

func TestTopbarPopoverLinkSwitchesTab(t *testing.T) {
	tmpl := parseTopbarTmpl(t)
	data := struct {
		Topbar *TopbarData
	}{Topbar: NewTopbarDataForTest()}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "topbar", data); err != nil {
		t.Fatalf("execute: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, `<label for="flint-tab-ops" class="pf-link"`) {
		t.Error(`popover link must be <label for="flint-tab-ops" class="pf-link">`)
	}
	css, err := os.ReadFile("../../assets/components/topbar.css")
	if err != nil {
		t.Fatalf("read topbar.css: %v", err)
	}
	if !strings.Contains(string(css), ".pf-link {") || !strings.Contains(string(css), "cursor: pointer") {
		t.Error("topbar.css .pf-link must declare cursor: pointer")
	}
}

func TestTopbarPopoverStructure(t *testing.T) {
	tmpl := parseTopbarTmpl(t)
	data := struct {
		Topbar *TopbarData
	}{Topbar: NewTopbarDataForTest()}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "topbar", data); err != nil {
		t.Fatalf("execute: %v", err)
	}
	got := buf.String()
	for _, want := range []string{
		`class="popover-head"`,
		"flint DB · 정상",
		"v19 · <span data-i18n=\"nav.db.version_note\">기준 정합</span>",
		`class="popover-div"`,
		`class="popover-foot"`,
		"doctor: 정상 — 5체크 통과",
		"테이블 보기 →",
		">47.2MB<",
		">1,204<",
		">17 + <span data-i18n=\"nav.pop.views_unit\">뷰</span> 5<",
		">9<span data-i18n=\"nav.pop.hours_ago\">시간 전</span><",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("popover missing %q", want)
		}
	}
	if n := strings.Count(got, `class="pr-row"`); n != 4 {
		t.Errorf("popover must render 4 stat rows, got %d", n)
	}
}

func TestTopbarCssStickyIconNoSwitch(t *testing.T) {
	b, err := os.ReadFile("../../assets/components/topbar.css")
	if err != nil {
		t.Fatalf("read topbar.css: %v", err)
	}
	css := string(b)
	for _, want := range []string{
		"position: sticky",
		"top: 0",
		"z-index: 100",
		".btn-refresh svg",
		".btn-refresh.spinning svg",
		"@keyframes topbar-rotate",
		"width: 330px",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("topbar.css missing %q", want)
		}
	}
	for _, forbidden := range []string{".switch", "border-radius: 10px"} {
		if strings.Contains(css, forbidden) {
			t.Errorf("topbar.css must not contain %q", forbidden)
		}
	}
}

func TestTopbarPollChipConditional(t *testing.T) {
	tmpl := parseTopbarTmpl(t)
	d := NewTopbarDataForTest()
	d.PollOn = false
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "topbar", struct{ Topbar *TopbarData }{d}); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if strings.Contains(buf.String(), "chip-poll") {
		t.Error("poll chip must not render when PollOn is false")
	}
}

func TestTopbarEngineFallback(t *testing.T) {
	tmpl := parseTopbarTmpl(t)
	d := NewTopbarDataForTest()
	d.EngineOK = false
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "topbar", struct{ Topbar *TopbarData }{d}); err != nil {
		t.Fatalf("execute: %v", err)
	}
	got := buf.String()
	if strings.Contains(got, "doltgres") {
		t.Error("engine label must fall back to db when EngineOK is false")
	}
	if !strings.Contains(got, ">db<") {
		t.Error("engine label must render db fallback")
	}
}

func TestTopbarEmptyWhenNoData(t *testing.T) {
	tmpl := parseTopbarTmpl(t)
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "topbar", struct{ Topbar *TopbarData }{nil}); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if strings.TrimSpace(buf.String()) != "" {
		t.Fatalf("nil Topbar must render empty, got %q", buf.String())
	}
}

func TestTopbarOverridesStub(t *testing.T) {
	tmpl := template.New("serve_page")
	if _, err := tmpl.Parse(`{{define "topbar"}}{{end}}`); err != nil {
		t.Fatalf("parse stub: %v", err)
	}
	if _, err := tmpl.Parse(topbarTmpl); err != nil {
		t.Fatalf("parse topbarTmpl: %v", err)
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "topbar", struct{ Topbar *TopbarData }{NewTopbarDataForTest()}); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(buf.String(), `id="topbar"`) {
		t.Error("registered topbarTmpl must override the empty stub define")
	}
}

func TestNewTopbarData(t *testing.T) {
	dbs := []TopbarDB{{Name: "alpha", Current: true}, {Name: "beta"}}
	d := newTopbarData(db.EngineInfo{Kind: "postgres", Version: "16.2"}, true, dbs, 7, 45, "Dec 1")
	if d.EngineKind != "postgres" || d.EngineVersion != "16.2" || !d.EngineOK {
		t.Errorf("engine fields mismatch: %+v", d)
	}
	if d.Days != 7 || d.Poll != 45 || !d.PollOn {
		t.Errorf("scalar fields mismatch: %+v", d)
	}
	if !regexp.MustCompile(`^\d{2}\.\d{2}\.\d{2}$`).MatchString(d.GeneratedAt) {
		t.Errorf("GeneratedAt must be yy.mm.dd, got %q", d.GeneratedAt)
	}
	if len(d.DBs) != 2 || d.DBs[0] != (TopbarDB{Name: "alpha", Current: true}) {
		t.Errorf("dbs mismatch: %+v", d.DBs)
	}
	off := newTopbarData(db.EngineInfo{}, false, nil, 3, 0, "Dec 1")
	if off.PollOn {
		t.Error("PollOn must be false when poll is 0")
	}
}
