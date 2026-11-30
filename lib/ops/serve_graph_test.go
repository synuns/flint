package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/wire"
)

func graphNodeRow(id int64, topic, domain string, readCount int64, status string, lastRead any, supersededBy any) []any {
	return []any{id, topic, domain, readCount, status, lastRead, supersededBy}
}

func graphLinkRow(from, to int64, relation string) []any {
	return []any{from, to, relation}
}

func graphFixtureStore(nodes, links [][]any) *fakeStore {
	return &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		switch {
		case strings.Contains(sql, "knowledge_links"):
			return links, nil
		case strings.Contains(sql, "FROM knowledge"):
			return nodes, nil
		}
		return nil, fmt.Errorf("graph: unexpected sql: %s", sql)
	}}
}

func graphTestServer(t *testing.T, fs *fakeStore) *ServeServer {
	t.Helper()
	s := NewServeServer(func(context.Context) (wire.Store, error) { return fs, nil }, 7, 0)
	if s.err != nil {
		t.Fatalf("NewServeServer: %v", s.err)
	}
	t.Cleanup(s.Close)
	return s
}

func withGraphNow(t *testing.T, fixed time.Time) {
	t.Helper()
	old := graphNowFn
	graphNowFn = func() time.Time { return fixed }
	t.Cleanup(func() { graphNowFn = old })
}

func getGraphJSON(t *testing.T, s *ServeServer) (map[string]any, *httptest.ResponseRecorder) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/graph.json", nil))
	if rec.Code != 200 {
		t.Fatalf("graph.json status = %d, want 200", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("graph.json body not JSON: %v", err)
	}
	return payload, rec
}

func graphNodesOf(t *testing.T, payload map[string]any) []map[string]any {
	t.Helper()
	raw, ok := payload["nodes"].([]any)
	if !ok {
		t.Fatalf("nodes missing or not array: %v", payload["nodes"])
	}
	out := make([]map[string]any, 0, len(raw))
	for _, r := range raw {
		m, ok := r.(map[string]any)
		if !ok {
			t.Fatalf("node not object: %v", r)
		}
		out = append(out, m)
	}
	return out
}

func graphEdgesOf(t *testing.T, payload map[string]any) []map[string]any {
	t.Helper()
	raw, ok := payload["edges"].([]any)
	if !ok {
		t.Fatalf("edges missing or not array: %v", payload["edges"])
	}
	out := make([]map[string]any, 0, len(raw))
	for _, r := range raw {
		m, ok := r.(map[string]any)
		if !ok {
			t.Fatalf("edge not object: %v", r)
		}
		out = append(out, m)
	}
	return out
}

func graphKinds(edges []map[string]any) map[string]bool {
	kinds := map[string]bool{}
	for _, e := range edges {
		kinds[fmt.Sprint(e["kind"])] = true
	}
	return kinds
}

func TestGraphJSONSchemaAndRelationEncoding(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	withGraphNow(t, now)
	nodes := [][]any{
		graphNodeRow(1, "회상 우선 전략", "main", 12, "active", now.Add(-24*time.Hour), int64(2)),
		graphNodeRow(2, "회상 우선 전략 v2", "main", 8, "active", now.Add(-10*24*time.Hour), nil),
		graphNodeRow(3, "주간 롤업 관례", "ops", 0, "active", nil, nil),
		graphNodeRow(4, "주간 롤업 관례 구판", "ops", 3, "active", now.Add(-100*24*time.Hour), nil),
		graphNodeRow(5, "중복 시드 규칙", "main", 1, "pending", nil, nil),
	}
	links := [][]any{
		graphLinkRow(1, 2, "refines"),
		graphLinkRow(2, 3, "supports"),
		graphLinkRow(3, 4, "contradicts"),
		graphLinkRow(4, 5, "duplicates"),
	}
	s := graphTestServer(t, graphFixtureStore(nodes, links))
	payload, _ := getGraphJSON(t, s)

	got := graphNodesOf(t, payload)
	if len(got) != 5 {
		t.Fatalf("nodes = %d, want 5", len(got))
	}
	byID := map[float64]map[string]any{}
	for _, n := range got {
		byID[n["id"].(float64)] = n
	}
	n1 := byID[1]
	if n1["topic"] != "회상 우선 전략" || n1["domain"] != "main" {
		t.Fatalf("node 1 fields = %v", n1)
	}
	if n1["read_count"] != float64(12) {
		t.Fatalf("node 1 read_count = %v", n1["read_count"])
	}
	if _, ok := n1["x"].(float64); !ok {
		t.Fatalf("node 1 x missing: %v", n1["x"])
	}
	if _, ok := n1["y"].(float64); !ok {
		t.Fatalf("node 1 y missing: %v", n1["y"])
	}
	if n1["temp"] != "hot" {
		t.Fatalf("node 1 temp = %v, want hot", n1["temp"])
	}
	if byID[2]["temp"] != "warm" {
		t.Fatalf("node 2 temp = %v, want warm", byID[2]["temp"])
	}
	if byID[4]["temp"] != "cold" {
		t.Fatalf("node 4 temp = %v, want cold", byID[4]["temp"])
	}
	if byID[3]["temp"] != "never" {
		t.Fatalf("node 3 temp = %v, want never", byID[3]["temp"])
	}
	if byID[5]["pending"] != true {
		t.Fatalf("node 5 pending = %v, want true", byID[5]["pending"])
	}
	if byID[1]["pending"] == true {
		t.Fatal("node 1 pending must be omitted/false")
	}
	if byID[3]["contradicted"] != true || byID[4]["contradicted"] != true {
		t.Fatal("contradicts pair must carry contradicted flag")
	}

	edges := graphEdgesOf(t, payload)
	kinds := graphKinds(edges)
	for _, want := range []string{"refines", "supports", "contradicts", "duplicates", "lineage"} {
		if !kinds[want] {
			t.Fatalf("edge kind %s missing, got %v", want, kinds)
		}
	}

	meta := payload["meta"].(map[string]any)
	if meta["active"] != float64(4) {
		t.Fatalf("meta.active = %v, want 4", meta["active"])
	}
	if meta["pending"] != float64(1) {
		t.Fatalf("meta.pending = %v, want 1", meta["pending"])
	}
	if meta["edges"] != float64(len(edges)) {
		t.Fatalf("meta.edges = %v, want %d", meta["edges"], len(edges))
	}
}

func TestGraphLineageDepthLayering(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	nodes := [][]any{
		graphNodeRow(1, "v1", "main", 0, "active", nil, int64(2)),
		graphNodeRow(2, "v2", "main", 0, "active", nil, int64(3)),
		graphNodeRow(3, "v3", "main", 0, "active", nil, nil),
	}
	s := graphTestServer(t, graphFixtureStore(nodes, nil))
	payload, _ := getGraphJSON(t, s)

	got := graphNodesOf(t, payload)
	byID := map[float64]map[string]any{}
	for _, n := range got {
		byID[n["id"].(float64)] = n
	}
	if byID[1]["depth"] != float64(0) || byID[2]["depth"] != float64(1) || byID[3]["depth"] != float64(2) {
		t.Fatalf("depths = %v %v %v, want 0 1 2", byID[1]["depth"], byID[2]["depth"], byID[3]["depth"])
	}
	if byID[2]["y"].(float64) <= byID[1]["y"].(float64) {
		t.Fatal("lineage successor must sit on a deeper layer (y increases)")
	}
	lineagePairs := map[string]bool{}
	for _, e := range graphEdgesOf(t, payload) {
		if e["kind"] == "lineage" {
			lineagePairs[fmt.Sprint(e["from"], "->", e["to"])] = true
		}
	}
	if !lineagePairs["1->2"] || !lineagePairs["2->3"] {
		t.Fatalf("lineage edges = %v, want 1->2 and 2->3", lineagePairs)
	}
}

func TestGraphLayoutDeterministic(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	nodes := [][]any{
		graphNodeRow(1, "a", "main", 5, "active", nil, int64(2)),
		graphNodeRow(2, "b", "main", 3, "active", nil, nil),
		graphNodeRow(3, "c", "ops", 1, "active", nil, nil),
		graphNodeRow(4, "d", "ops", 0, "active", nil, nil),
	}
	links := [][]any{
		graphLinkRow(1, 2, "refines"),
		graphLinkRow(3, 4, "supports"),
		graphLinkRow(2, 3, "contradicts"),
	}
	fs := graphFixtureStore(nodes, links)

	p1, err := collectGraph(context.Background(), fs, graphNowFn())
	if err != nil {
		t.Fatalf("collectGraph: %v", err)
	}
	p2, err := collectGraph(context.Background(), fs, graphNowFn())
	if err != nil {
		t.Fatalf("collectGraph second: %v", err)
	}
	b1, _ := json.Marshal(p1)
	b2, _ := json.Marshal(p2)
	if string(b1) != string(b2) {
		t.Fatalf("layout not deterministic:\n%s\n%s", b1, b2)
	}

	s := graphTestServer(t, fs)
	rec1 := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec1, httptest.NewRequest("GET", "/api/graph.json", nil))
	rec2 := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec2, httptest.NewRequest("GET", "/api/graph.json", nil))
	if rec1.Body.String() != rec2.Body.String() {
		t.Fatal("same input must yield byte-identical graph.json")
	}
	if rec1.Header().Get("ETag") != rec2.Header().Get("ETag") {
		t.Fatal("ETag must be stable for identical input")
	}
}

func TestGraphEmptyStore(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	s := graphTestServer(t, graphFixtureStore(nil, nil))
	payload, _ := getGraphJSON(t, s)

	if len(payload["nodes"].([]any)) != 0 {
		t.Fatalf("nodes = %v, want empty array", payload["nodes"])
	}
	if len(payload["edges"].([]any)) != 0 {
		t.Fatalf("edges = %v, want empty array", payload["edges"])
	}
	meta := payload["meta"].(map[string]any)
	if meta["active"] != float64(0) {
		t.Fatalf("meta.active = %v, want 0", meta["active"])
	}
	if meta["isolated"] != float64(0) {
		t.Fatalf("meta.isolated = %v, want 0", meta["isolated"])
	}
}

func TestGraphIsolatedOnlySeparateZone(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	nodes := [][]any{
		graphNodeRow(1, "solo-1", "main", 0, "active", nil, nil),
		graphNodeRow(2, "solo-2", "main", 4, "active", nil, nil),
		graphNodeRow(3, "solo-3", "ops", 2, "active", nil, nil),
	}
	s := graphTestServer(t, graphFixtureStore(nodes, nil))
	payload, _ := getGraphJSON(t, s)

	got := graphNodesOf(t, payload)
	for _, n := range got {
		if n["isolated"] != true {
			t.Fatalf("node %v must be isolated", n["id"])
		}
	}
	meta := payload["meta"].(map[string]any)
	if meta["isolated"] != float64(3) {
		t.Fatalf("meta.isolated = %v, want 3", meta["isolated"])
	}
	if meta["active"] != float64(3) {
		t.Fatalf("meta.active = %v, want 3", meta["active"])
	}
}

func TestGraphFoldDomainsOverCap(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	var nodes [][]any
	for i := 0; i < 200; i++ {
		nodes = append(nodes, graphNodeRow(int64(i+1), fmt.Sprintf("main-%d", i+1), "main", 0, "active", nil, nil))
	}
	for i := 0; i < 100; i++ {
		nodes = append(nodes, graphNodeRow(int64(201+i), fmt.Sprintf("ops-%d", i+1), "ops", 0, "active", nil, nil))
	}
	for i := 0; i < 20; i++ {
		nodes = append(nodes, graphNodeRow(int64(301+i), fmt.Sprintf("edge-%d", i+1), "edge", 0, "active", nil, nil))
	}
	links := [][]any{
		graphLinkRow(1, 201, "supports"),
		graphLinkRow(301, 302, "refines"),
	}
	s := graphTestServer(t, graphFixtureStore(nodes, links))
	payload, _ := getGraphJSON(t, s)

	got := graphNodesOf(t, payload)
	if len(got) != 22 {
		t.Fatalf("nodes after fold = %d, want 22 (20 small + 2 meta)", len(got))
	}
	meta := payload["meta"].(map[string]any)
	if meta["folded"] != true {
		t.Fatal("meta.folded must be true over the node cap")
	}
	if meta["folded_count"] != float64(300) {
		t.Fatalf("meta.folded_count = %v, want 300", meta["folded_count"])
	}
	metaNodes := 0
	for _, n := range got {
		if n["folded"] == true {
			metaNodes++
			if n["id"].(float64) >= 0 {
				t.Fatalf("meta node id must be negative: %v", n["id"])
			}
			if n["members"] == nil {
				t.Fatalf("meta node %v must carry members", n["id"])
			}
		}
	}
	if metaNodes != 2 {
		t.Fatalf("meta nodes = %d, want 2", metaNodes)
	}
	if meta["active"] != float64(320) {
		t.Fatalf("meta.active = %v, want 320 (pre-fold count)", meta["active"])
	}
}

func TestGraphNoFoldUnderCap(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	var nodes [][]any
	for i := 0; i < 300; i++ {
		nodes = append(nodes, graphNodeRow(int64(i+1), fmt.Sprintf("main-%d", i+1), "main", 0, "active", nil, nil))
	}
	s := graphTestServer(t, graphFixtureStore(nodes, nil))
	payload, _ := getGraphJSON(t, s)

	meta := payload["meta"].(map[string]any)
	if meta["folded"] == true {
		t.Fatal("fold must not trigger at exactly the cap")
	}
	if len(payload["nodes"].([]any)) != 300 {
		t.Fatalf("nodes = %d, want 300", len(payload["nodes"].([]any)))
	}
}

func TestGraphContradictionPairHighlightData(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	nodes := [][]any{
		graphNodeRow(1, "a", "main", 1, "active", nil, nil),
		graphNodeRow(2, "b", "main", 1, "active", nil, nil),
		graphNodeRow(3, "c", "main", 1, "active", nil, nil),
	}
	links := [][]any{
		graphLinkRow(1, 2, "contradicts"),
		graphLinkRow(2, 3, "supports"),
	}
	s := graphTestServer(t, graphFixtureStore(nodes, links))
	payload, _ := getGraphJSON(t, s)

	for _, n := range graphNodesOf(t, payload) {
		id := n["id"].(float64)
		want := id == 1 || id == 2
		if (n["contradicted"] == true) != want {
			t.Fatalf("node %v contradicted = %v, want %v", id, n["contradicted"], want)
		}
	}
	meta := payload["meta"].(map[string]any)
	if meta["contradicted"] != float64(2) {
		t.Fatalf("meta.contradicted = %v, want 2", meta["contradicted"])
	}
}

func TestGraphETag304(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	nodes := [][]any{
		graphNodeRow(1, "a", "main", 1, "active", nil, nil),
		graphNodeRow(2, "b", "main", 1, "active", nil, nil),
	}
	links := [][]any{graphLinkRow(1, 2, "refines")}
	s := graphTestServer(t, graphFixtureStore(nodes, links))

	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/graph.json", nil))
	if rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag")
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("Cache-Control = %q", cc)
	}

	rec2 := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/graph.json", nil)
	req.Header.Set("If-None-Match", etag)
	s.Handler().ServeHTTP(rec2, req)
	if rec2.Code != 304 {
		t.Fatalf("If-None-Match status = %d, want 304", rec2.Code)
	}
}

func TestGraphStoreErrorIs503WithoutDetail(t *testing.T) {
	fs := &fakeStore{queryErr: fmt.Errorf("engine down")}
	s := graphTestServer(t, fs)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/graph.json", nil))
	if rec.Code != 503 {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "engine down") {
		t.Fatal("error detail leaked")
	}
}

func TestGraphPageHTMLShell(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	s := graphTestServer(t, graphFixtureStore(nil, nil))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/graph", nil))
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("Content-Type = %q", rec.Header().Get("Content-Type"))
	}
	for _, want := range []string{
		`data-i18n="graph.title"`,
		`data-i18n="graph.filter.relations"`,
		`data-i18n="graph.relation.refines"`,
		`data-i18n="graph.relation.supports"`,
		`data-i18n="graph.relation.contradicts"`,
		`data-i18n="graph.relation.duplicates"`,
		`data-i18n="graph.lineage"`,
		`data-i18n="graph.isolated"`,
		`data-i18n="graph.zoom_in"`,
		`data-i18n="graph.zoom_out"`,
		`data-i18n="graph.node_detail"`,
		`/assets/graph.svg.js`,
		`<main`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/graph missing %q", want)
		}
	}
}

func TestGraphPageHeadBandFidelity(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	s := graphTestServer(t, graphFixtureStore(nil, nil))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/graph", nil))
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`id="graph-help"`,
		`data-rel="refines"`,
		`data-rel="supports"`,
		`data-rel="contradicts"`,
		`data-rel="duplicates"`,
		`graph-axis-chip`,
		`id="graph-view-toggle"`,
		`id="graph-zoom-level"`,
		`<section class="graph-head">`,
		`data-i18n="graph.footer"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/graph head band missing %q", want)
		}
	}
	if strings.Contains(body, `data-rel="lineage"`) {
		t.Fatal("lineage must not be a head-band relation toggle (4 relation toggles only)")
	}
	if strings.Contains(body, `id="graph-zoom-in-2"`) {
		t.Fatal("zoom must live in a single canvas pill, not duplicated in the filter row")
	}
}

func TestGraphPageLegendBox(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	s := graphTestServer(t, graphFixtureStore(nil, nil))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/graph", nil))
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`id="graph-legend"`,
		`legend-kind`,
		`legend-sample--refines`,
		`legend-sample--supports`,
		`legend-sample--contradicts`,
		`legend-sample--duplicates`,
		`legend-sample--lineage`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/graph legend missing %q", want)
		}
	}
	legendIdx := strings.Index(body, `id="graph-legend"`)
	canvasIdx := strings.Index(body, `id="graph-canvas"`)
	if legendIdx < 0 || canvasIdx < 0 || legendIdx < canvasIdx {
		t.Fatal("legend must be inside the canvas card")
	}
}

func TestGraphPageRailInsideCanvasCard(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	s := graphTestServer(t, graphFixtureStore(nil, nil))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/graph", nil))
	if rec.Code != 200 {
		t.Fatalf("/graph status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	canvasCardIdx := strings.Index(body, `graph-canvas-card`)
	railIdx := strings.Index(body, `class="graph-rail"`)
	if canvasCardIdx < 0 || railIdx < 0 {
		t.Fatal("canvas card and detail rail must both exist")
	}
	if railIdx < canvasCardIdx {
		t.Fatal("detail rail must sit inside the full-width canvas card, not as a separate sibling card")
	}
}

func TestGraphSVGScriptFidelityMarkers(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	s := graphTestServer(t, graphFixtureStore(nil, nil))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/assets/graph.svg.js", nil))
	if rec.Code != 200 {
		t.Fatalf("/assets/graph.svg.js status = %d, want 200", rec.Code)
	}
	js := rec.Body.String()
	for _, want := range []string{
		"renderIsolatedZone",
		"lineageChain",
		"graph-cta",
		"graph-view-toggle",
		"renderNodeDetail",
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("graph.svg.js missing %q", want)
		}
	}
}

func TestGraphPagePollBinding(t *testing.T) {
	withGraphNow(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	s := graphTestServer(t, graphFixtureStore(nil, nil))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/graph?poll=30", nil))
	if rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `data-poll="30"`) {
		t.Fatal("?poll must bind to body data-poll for the shared shell")
	}
}
