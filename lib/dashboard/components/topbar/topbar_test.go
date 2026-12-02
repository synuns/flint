package topbar

import (
	"bytes"
	"html/template"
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
		"demo_db",
		"is-current",
		`<time class="mono">Dec 1</time>`,
		`<span class="mono poll-secs">30s</span>`,
		`id="refresh"`,
		`id="gear-btn"`,
		`id="help-toggle"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("render missing %q", want)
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
	if d.Days != 7 || d.Poll != 45 || !d.PollOn || d.GeneratedAt != "Dec 1" {
		t.Errorf("scalar fields mismatch: %+v", d)
	}
	if len(d.DBs) != 2 || d.DBs[0] != (TopbarDB{Name: "alpha", Current: true}) {
		t.Errorf("dbs mismatch: %+v", d.DBs)
	}
	off := newTopbarData(db.EngineInfo{}, false, nil, 3, 0, "Dec 1")
	if off.PollOn {
		t.Error("PollOn must be false when poll is 0")
	}
}
