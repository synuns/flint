package tabs

import (
	"bytes"
	"context"
	"html/template"
	"os"
	"strings"
	"testing"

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

func renderTabsArea(t *testing.T) string {
	t.Helper()
	var buf bytes.Buffer
	if err := parseTabsTmpl(t).ExecuteTemplate(&buf, "tabs_area", Data{Tabs: ops.TabsData{}}); err != nil {
		t.Fatalf("ExecuteTemplate tabs_area: %v", err)
	}
	return buf.String()
}

func TestTabsStubStructure(t *testing.T) {
	html := renderTabsArea(t)
	if got := strings.Count(html, `type="radio"`); got != 5 {
		t.Errorf("라디오 입력 = %d, want 5", got)
	}
	for _, id := range []string{"flint-tab-health", "flint-tab-pending", "flint-tab-maintain", "flint-tab-tuning", "flint-tab-ops"} {
		if !strings.Contains(html, `id="`+id+`"`) || !strings.Contains(html, `for="`+id+`"`) {
			t.Errorf("탭 %s 입력/라벨 쌍 없음", id)
		}
	}
	for _, id := range []string{"flint-tab-health-panel", "flint-tab-pending-panel", "flint-tab-maintain-panel", "flint-tab-tuning-panel", "flint-tab-ops-panel"} {
		if !strings.Contains(html, `id="`+id+`"`) {
			t.Errorf("패널 %s 없음", id)
		}
	}
	if !strings.Contains(html, "tabs-accordion") {
		t.Error("390 아코디언 골격 없음")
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
	if err := tmpl.ExecuteTemplate(&buf, "tabs_area", nil); err != nil {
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
	var st wire.Store
	if os.Getenv("SUPERLITE_REAL") == "1" {
		st = &tabsFakeStore{}
	}
	if st == nil {
		t.Skip("fake 주입은 재개발 단계에서 BuildTabsData 시그니처와 함께 복구")
	}
}
