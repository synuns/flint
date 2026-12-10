package graph

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/wire"
)

type fakeGraphStore struct {
	wire.HistoryStubs

	queryFn func(sql string, args []any) ([][]any, error)
}

func (f *fakeGraphStore) Migrate(ctx context.Context) error { return nil }
func (f *fakeGraphStore) InsertBatch(ctx context.Context, recs []map[string]any) ([]int, error) {
	return nil, nil
}
func (f *fakeGraphStore) ExistsHash(ctx context.Context, hash string) (bool, error) {
	return false, nil
}
func (f *fakeGraphStore) ExistsProject(ctx context.Context, name string) (bool, error) {
	return false, nil
}
func (f *fakeGraphStore) Commit(ctx context.Context, msg string) (string, error) {
	return "", nil
}
func (f *fakeGraphStore) Ping(ctx context.Context) error { return nil }
func (f *fakeGraphStore) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
	if f.queryFn == nil {
		return nil, nil
	}
	return f.queryFn(sql, args)
}
func (f *fakeGraphStore) Close() {}

func graphNodeRow(id int64, topic, domain string, readCount int64, status string, lastRead any, supersededBy any) []any {
	return []any{id, topic, domain, readCount, status, lastRead, supersededBy}
}

func graphLinkRow(from, to int64, relation string) []any {
	return []any{from, to, relation}
}

func graphFixtureStore(nodes, links [][]any) *fakeGraphStore {
	return &fakeGraphStore{queryFn: func(sql string, args []any) ([][]any, error) {
		switch {
		case strings.Contains(sql, "knowledge_links"):
			return links, nil
		case strings.Contains(sql, "FROM knowledge"):
			return nodes, nil
		}
		return nil, fmt.Errorf("graph: unexpected sql: %s", sql)
	}}
}

func withGraphNow(t *testing.T, fixed time.Time) {
	t.Helper()
	old := graphNowFn
	graphNowFn = func() time.Time { return fixed }
	t.Cleanup(func() { graphNowFn = old })
}

func graphJSONRequest(t *testing.T, fs *fakeGraphStore, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/graph.json", nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	ServeJSON(func(context.Context) (wire.Store, error) { return fs, nil }, rec, req)
	return rec
}

func graphPageRequest(t *testing.T, url string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	ServePage(rec, httptest.NewRequest("GET", url, nil))
	return rec
}

var graphDeterministicFixture = func() ([][]any, [][]any) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	nodes := [][]any{
		graphNodeRow(1, "a", "main", 5, "active", now.Add(-24*time.Hour), int64(2)),
		graphNodeRow(2, "b", "main", 3, "active", now.Add(-10*24*time.Hour), nil),
		graphNodeRow(3, "c", "ops", 1, "active", nil, nil),
		graphNodeRow(4, "d", "ops", 0, "active", nil, nil),
	}
	links := [][]any{
		graphLinkRow(1, 2, "refines"),
		graphLinkRow(3, 4, "supports"),
		graphLinkRow(2, 3, "contradicts"),
	}
	return nodes, links
}

func TestGraphCoordinateDeterminism(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	nodes, links := graphDeterministicFixture()
	fs := graphFixtureStore(nodes, links)

	p1, err := collectGraph(context.Background(), fs, graphNowFn())
	if err != nil {
		t.Fatalf("collectGraph: %v", err)
	}
	p2, err := collectGraph(context.Background(), fs, graphNowFn())
	if err != nil {
		t.Fatalf("collectGraph second: %v", err)
	}
	coords := func(p graphPayload) map[int][2]float64 {
		out := make(map[int][2]float64, len(p.Nodes))
		for _, n := range p.Nodes {
			out[n.ID] = [2]float64{n.X, n.Y}
		}
		return out
	}
	c1, c2 := coords(p1), coords(p2)
	if len(c1) == 0 {
		t.Fatal("fixture must produce nodes")
	}
	for id, xy := range c1 {
		if c2[id] != xy {
			t.Fatalf("node %d coordinates differ across runs: %v vs %v", id, c2[id], xy)
		}
	}
	if c1[1][0] == c1[2][0] && c1[1][1] == c1[2][1] {
		t.Fatal("distinct nodes must not collapse to the same coordinate")
	}
}

func TestGraphJSONByteIdenticalAcrossRuns(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	nodes, links := graphDeterministicFixture()
	fs := graphFixtureStore(nodes, links)

	rec1 := graphJSONRequest(t, fs, nil)
	rec2 := graphJSONRequest(t, fs, nil)
	if rec1.Code != 200 || rec2.Code != 200 {
		t.Fatalf("graph.json status = %d/%d, want 200", rec1.Code, rec2.Code)
	}
	if rec1.Body.String() != rec2.Body.String() {
		t.Fatal("same input must yield byte-identical graph.json")
	}
	var payload map[string]any
	if err := json.Unmarshal(rec1.Body.Bytes(), &payload); err != nil {
		t.Fatalf("graph.json body not JSON: %v", err)
	}
	if payload["nodes"] == nil || payload["edges"] == nil || payload["meta"] == nil {
		t.Fatalf("graph.json schema incomplete: %v", payload)
	}
}

func TestGraphETagStableAnd304(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	nodes, links := graphDeterministicFixture()
	fs := graphFixtureStore(nodes, links)

	rec1 := graphJSONRequest(t, fs, nil)
	rec2 := graphJSONRequest(t, fs, nil)
	etag := rec1.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag")
	}
	if rec1.Header().Get("ETag") != rec2.Header().Get("ETag") {
		t.Fatal("ETag must be stable for identical input")
	}
	if cc := rec1.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("Cache-Control = %q, want no-cache", cc)
	}
	rec304 := graphJSONRequest(t, fs, map[string]string{"If-None-Match": etag})
	if rec304.Code != http.StatusNotModified {
		t.Fatalf("If-None-Match status = %d, want 304", rec304.Code)
	}
}

func TestGraphPageShell(t *testing.T) {
	rec := graphPageRequest(t, "/graph")
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("Content-Type = %q", rec.Header().Get("Content-Type"))
	}
	body := rec.Body.String()
	for _, want := range []string{
		"<title>flint</title>",
		`id="graph-svg"`,
		`src="/assets/app.js"`,
		`src="/assets/graph.svg.js"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/graph missing %q", want)
		}
	}
	want := []string{
		`/assets/tokens.css`,
		`/assets/base.css`,
		`/assets/components/graph.css`,
	}
	last := -1
	for _, href := range want {
		idx := strings.Index(body, fmt.Sprintf(`href="%s"`, href))
		if idx < 0 {
			t.Fatalf("/graph head missing stylesheet %q", href)
		}
		if idx < last {
			t.Fatalf("stylesheet %q out of chain order (tokens→base→components)", href)
		}
		last = idx
	}
}

func TestGraphPageTopbarExportShell(t *testing.T) {
	rec := graphPageRequest(t, "/graph")
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`class="graph-topbar"`,
		`id="graph-db-chip"`,
		`data-i18n="nav.db.ok"`,
		`data-i18n="nav.graph"`,
		`id="graph-asof"`,
		`id="graph-refresh"`,
		`data-i18n="nav.brand_sub"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/graph topbar missing %q", want)
		}
	}
	if !strings.Contains(rec.Body.String(), `data-i18n="nav.graph"`) {
		t.Fatal("graph chip must be labeled with nav.graph")
	}
}

func TestGraphPageHeadFiltersExportOrder(t *testing.T) {
	rec := graphPageRequest(t, "/graph")
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`data-i18n="graph.title"`,
		`data-i18n-title="graph.help"`,
		`id="graph-n-active"`,
		`id="graph-n-edges"`,
		`id="graph-n-lineage"`,
		`id="graph-n-isolated"`,
		`id="graph-axis"`,
		`data-i18n-title="graph.axis.lineage"`,
		`id="graph-view-toggle"`,
		`id="graph-view-mode"`,
		`data-i18n="graph.view"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/graph head missing %q", want)
		}
	}
	last := -1
	for _, rel := range []string{"refines", "supports", "contradicts", "duplicates"} {
		idx := strings.Index(body, `data-rel="`+rel+`"`)
		if idx < 0 {
			t.Fatalf("/graph filter chip %q missing", rel)
		}
		if idx < last {
			t.Fatalf("filter chip %q out of export order (refines→supports→contradicts→duplicates)", rel)
		}
		last = idx
	}
}

func TestGraphPageCanvasOverlays(t *testing.T) {
	rec := graphPageRequest(t, "/graph")
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`id="graph-canvas"`,
		`id="graph-legend"`,
		`graph-line--refines`,
		`graph-line--supports`,
		`graph-line--contradicts`,
		`graph-line--duplicates`,
		`graph-line--lineage`,
		`id="graph-isolated"`,
		`id="graph-zoom"`,
		`id="graph-zoom-level"`,
		`id="graph-empty"`,
		`id="graph-list"`,
		`id="graph-fold"`,
		`data-i18n="graph.fold_notice"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/graph canvas missing %q", want)
		}
	}
	if strings.Contains(body, "graph-tip") {
		t.Fatal("/graph canvas must not export graph-tip — 커스텀 툴팁 제거(F38)")
	}
	if !strings.Contains(body, `>100%</span>`) {
		t.Fatal("zoom level must default to 100%")
	}
}

func TestGraphPageRailAndFooter(t *testing.T) {
	rec := graphPageRequest(t, "/graph")
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`id="graph-rail"`,
		`data-i18n="graph.node_detail"`,
		`id="graph-rail-close"`,
		`id="graph-detail"`,
		`data-i18n="graph.footer"`,
		`flint report --serve · localhost 전용 · 예시 수치는 전부 합성`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/graph rail/footer missing %q", want)
		}
	}
}

func TestGraphHelpDescriptionFidelity(t *testing.T) {
	rec := graphPageRequest(t, "/graph")
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `data-i18n-title="graph.help"`) {
		t.Fatal("graph help i18n key missing")
	}
	for _, want := range []string{
		"노드는 active·pending 지식",
		"7일 내 hot, 30일 내 warm",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("graph help description missing %q", want)
		}
	}
}

func TestGraphPagePollBinding(t *testing.T) {
	rec := graphPageRequest(t, "/graph?poll=30")
	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `data-poll="30"`) {
		t.Fatal("?poll must bind to body data-poll")
	}
}

func cssBlock(t *testing.T, css, selector string) string {
	t.Helper()
	i := strings.Index(css, selector+" {")
	if i < 0 {
		t.Fatalf("graph.css missing rule %s", selector)
	}
	j := strings.Index(css[i:], "}")
	if j < 0 {
		t.Fatalf("graph.css rule %s unterminated", selector)
	}
	return css[i : i+j]
}

func TestGraphCardOverlayLayout(t *testing.T) {
	css, err := os.ReadFile("../../assets/components/graph.css")
	if err != nil {
		t.Fatalf("read graph.css: %v", err)
	}
	s := string(css)
	card := cssBlock(t, s, ".graph-card")
	if strings.Contains(card, "grid-template-columns") {
		t.Fatal("graph-card must not split into columns; rail is an in-card overlay")
	}
	if !strings.Contains(card, "position: relative") {
		t.Fatal("graph-card must anchor absolute overlays")
	}
	rail := cssBlock(t, s, ".graph-rail")
	for _, want := range []string{"position: absolute", "width: 358px", "overflow: auto"} {
		if !strings.Contains(rail, want) {
			t.Fatalf("graph-rail overlay missing %q", want)
		}
	}
	zoom := cssBlock(t, s, ".graph-zoom")
	if !strings.Contains(zoom, "bottom: 40px") || strings.Contains(zoom, "right: 12px") {
		t.Fatal("zoom control must sit clear of the rail at the card bottom")
	}
	iso := cssBlock(t, s, ".graph-isolated")
	if !strings.Contains(iso, "left: 20px") || !strings.Contains(iso, "top: 540px") {
		t.Fatal("isolated zone must sit at the card bottom-left")
	}
}
