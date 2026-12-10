package settings

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func parseSettingsTmpl(t *testing.T) *template.Template {
	t.Helper()
	tmpl := template.New("serve_page")
	if _, err := tmpl.Parse(serveSettingsTmpl); err != nil {
		t.Fatalf("parse serveSettingsTmpl: %v", err)
	}
	return tmpl
}

func renderSettingsPanel(t *testing.T) string {
	t.Helper()
	var buf bytes.Buffer
	if err := parseSettingsTmpl(t).ExecuteTemplate(&buf, "settings_panel", nil); err != nil {
		t.Fatalf("execute settings_panel: %v", err)
	}
	return buf.String()
}

func TestSettingsDefineExists(t *testing.T) {
	if parseSettingsTmpl(t).Lookup("settings_panel") == nil {
		t.Fatal(`template "settings_panel" not defined after parse`)
	}
}

func TestSettingsPanelRenders(t *testing.T) {
	html := renderSettingsPanel(t)
	for _, want := range []string{
		`id="settings-panel"`,
		`class="settings-panel"`,
		`data-open="false"`,
		`id="settings-backdrop"`,
		`class="settings-backdrop"`,
		`role="dialog"`,
		`id="settings-close"`,
		`data-i18n="settings.title"`,
		`data-setting="lang"`,
		`data-value="ko"`,
		`data-value="en"`,
		`data-setting="theme"`,
		`data-setting="tz"`,
		`data-setting="window"`,
		`data-setting="poll"`,
		`data-value="900s"`,
		`id="settings-copy-url"`,
		`id="settings-reset"`,
		`data-i18n="settings.note"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("settings_panel 렌더 결과에 %q 없음", want)
		}
	}
}

func TestSettingsInlineStylePreserved(t *testing.T) {
	html := renderSettingsPanel(t)
	if !strings.Contains(html, `<style>`) {
		t.Fatal("인라인 <style> 블록이 유지되어야 함")
	}
	for _, want := range []string{
		".settings-panel {",
		".settings-panel[data-open=\"true\"] {",
		".settings-row {",
		".seg-group button.on {",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("인라인 스타일 규칙 누락: %q", want)
		}
	}
}

func TestSettingsScriptPathUnderAssets(t *testing.T) {
	if ScriptPath != "/assets/settings.js" {
		t.Fatalf("ScriptPath = %q, want /assets/settings.js", ScriptPath)
	}
}

func TestSettingsOverridesStub(t *testing.T) {
	tmpl := template.New("serve_page")
	if _, err := tmpl.Parse(`{{define "settings_panel"}}{{end}}`); err != nil {
		t.Fatalf("parse stub: %v", err)
	}
	if _, err := tmpl.Parse(serveSettingsTmpl); err != nil {
		t.Fatalf("parse serveSettingsTmpl: %v", err)
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "settings_panel", nil); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(buf.String(), `id="settings-panel"`) {
		t.Error("등록된 serveSettingsTmpl이 빈 스텁 define을 덮어써야 함")
	}
}
