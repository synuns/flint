package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

func init() {
	ops.CurrentVersionFn = func() string { return "" }
	ops.ValidVersionFn = func(string) bool { return false }
	ops.FetchLatestVersionFn = func() (string, error) { return "", errors.New("offline") }
	ops.CompareVersionsFn = func(a, b string) int { return strings.Compare(a, b) }
	ops.KnownMetaKeyFn = func(string) bool { return false }
	ops.AnyToTimeFn = func(v any) (time.Time, bool) {
		t, ok := v.(time.Time)
		return t, ok
	}
	ops.IsConflictGroupFn = func(db.ConflictGroup, float64) bool { return false }
	ops.ConflictDupThresholdFn = func() float64 { return store.DefaultThresholds().ConflictDupThreshold }
	ops.BackupEncryptOnFn = func(string) bool { return false }
	ops.BackupKeyPathFn = func() string { return "" }
	ops.SkillSrcDirFn = func(string) string { return "" }
	ops.CheckSkillFileFn = func(string, string) (ops.DoctorCheck, bool) { return ops.DoctorCheck{}, false }
}

type fakeStore struct {
	wire.HistoryStubs
	approveErr     error
	approvedIDs    []int
	approvedClaims []string
	holdErr        error
	heldIDs        []int
	superseded     [][2]int
	invalidated    [][]int
	queryFn        func(sql string, args ...any) ([][]any, error)
}

func (f *fakeStore) Approve(ctx context.Context, id int, claim string) error {
	f.approvedIDs = append(f.approvedIDs, id)
	f.approvedClaims = append(f.approvedClaims, claim)
	return f.approveErr
}

func (f *fakeStore) HoldPending(ctx context.Context, id int) error {
	f.heldIDs = append(f.heldIDs, id)
	return f.holdErr
}

func (f *fakeStore) Migrate(ctx context.Context) error { return nil }
func (f *fakeStore) InsertBatch(ctx context.Context, recs []map[string]any) ([]int, error) {
	return nil, nil
}
func (f *fakeStore) ExistsHash(ctx context.Context, hash string) (bool, error) {
	return false, nil
}
func (f *fakeStore) ExistsProject(ctx context.Context, name string) (bool, error) {
	return false, nil
}
func (f *fakeStore) Commit(ctx context.Context, msg string) (string, error) {
	return "abc123", nil
}
func (f *fakeStore) Ping(ctx context.Context) error { return nil }
func (f *fakeStore) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
	if f.queryFn != nil {
		return f.queryFn(sql, args...)
	}
	return nil, nil
}
func (f *fakeStore) Close() {}

func fakeReportOutput() ReportOutput {
	var out ReportOutput
	out.Days = make([]ReportDay, 7)
	for i := range out.Days {
		out.Days[i].Date = fmt.Sprintf("2026-11-%02d", 18+i)
		out.Days[i].Read = i + 1
		out.Days[i].ReadBytes = 1000 * (i + 1)
		out.Days[i].HotBytes = 500 * (i + 1)
		out.Days[i].BriefBytes = 100 * (i + 1)
	}
	out.DupPct = 9
	out.ZeroPct = 12
	out.Counts.Pending = 3
	out.Counts.Active = 40
	out.Counts.Invalidated = 5
	out.Stale.Days90 = 7
	out.Stale.NeverRead = 11
	out.Effect.ReadEventsN = 142
	out.Effect.HitPct = 61
	out.Effect.ZeroHitUnownedPct = 7.5
	out.Effect.ReusePct = 33
	out.Effect.PairPct = 44
	out.Effect.ProfileHint = "<script>alert(1)</script>"
	out.Effect.DupPrevented = 27
	out.Curation.ApproveDone = 4
	out.Curation.MaintainSupersede = 2
	out.Curation.ImportAdded = 6
	out.Curation.ImportSkipped = 1
	out.Diagnosis = []DiagnosisItem{{Signal: "synthetic-signal", Value: "demo", Basis: "demo", Action: "demo"}}
	return out
}

func dashboardFixture(t *testing.T) http.Handler {
	t.Helper()
	real := os.Getenv("SUPERLITE_REAL") == "1"
	savedCollect := collectReport
	savedHandshake := dbHandshakeFn
	savedDBList := serveDBListFn
	savedCompose := ops.ComposePsFn
	t.Cleanup(func() {
		collectReport = savedCollect
		dbHandshakeFn = savedHandshake
		serveDBListFn = savedDBList
		ops.ComposePsFn = savedCompose
	})
	if !real {
		collectReport = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
			return fakeReportOutput(), nil
		}
		dbHandshakeFn = func(ctx context.Context, st wire.Store) (db.EngineInfo, error) {
			return db.EngineInfo{Kind: "doltgres", Version: "1.32.0"}, nil
		}
		ops.ComposePsFn = func(ctx context.Context) ([]byte, error) { return nil, errors.New("compose unavailable") }
		serveDBListFn = func(ctx context.Context, st wire.Store) []serveDBEntry {
			return []serveDBEntry{{Name: "flint", Current: true}, {Name: "demo_game"}}
		}
	}
	return HTMLHandler(func(ctx context.Context) (wire.Store, error) {
		return &fakeStore{}, nil
	}, 30)
}

func dashboardGet(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func newDashboardTestServer(t *testing.T, days, port int) *ServeServer {
	t.Helper()
	s := NewServeServer(func(ctx context.Context) (wire.Store, error) { return &fakeStore{}, nil }, days, port)
	if s.err != nil {
		t.Fatalf("NewServeServer: %v", s.err)
	}
	if s.ln == nil {
		t.Fatal("no listener")
	}
	t.Cleanup(s.Close)
	return s
}

func withCollectFake(t *testing.T, out ReportOutput, err error) {
	t.Helper()
	if os.Getenv("SUPERLITE_REAL") == "1" {
		return
	}
	old := collectReport
	collectReport = func(context.Context, wire.Store, int) (ReportOutput, error) { return out, err }
	t.Cleanup(func() { collectReport = old })
}

func TestServePageRendersStructure(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, marker := range []string{
		`id="topbar"`,
		`data-hero="hero"`,
		`data-loop-band`,
		`data-heat-band`,
		`data-panels-row`,
		`id="flint-tabs"`,
		`id="settings-panel"`,
	} {
		if !strings.Contains(body, marker) {
			t.Fatalf("page body missing marker %q — template assembly broken", marker)
		}
	}
	if strings.Contains(body, `<script>alert(1)</script>`) {
		t.Fatal("ProfileHint leaked unescaped — html/template escaping broken")
	}
}

func TestServePageFooterRemoved(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "page-footer") {
		t.Fatal("페이지 푸터가 여전히 렌더됨 — 제거 완료 여부 회귀")
	}
	if !strings.Contains(body, `id="settings-panel"`) {
		t.Fatal("푸터 제거 후 settings_panel 누락 — main 뒤 조립 깨짐")
	}
}

func TestServePageCSSChain(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	chain := []string{
		`<link rel="stylesheet" href="/assets/tokens.css">`,
		`<link rel="stylesheet" href="/assets/base.css">`,
		`<link rel="stylesheet" href="/assets/components/topbar.css">`,
		`<link rel="stylesheet" href="/assets/components/hero.css">`,
		`<link rel="stylesheet" href="/assets/components/loop-band.css">`,
		`<link rel="stylesheet" href="/assets/components/grass.css">`,
		`<link rel="stylesheet" href="/assets/components/panels.css">`,
		`<link rel="stylesheet" href="/assets/components/tabs.css">`,
		`<link rel="stylesheet" href="/assets/components/settings.css">`,
	}
	last := strings.Index(body, `</head>`)
	for i, link := range chain {
		if !strings.Contains(body[:last], link) {
			t.Fatalf("head missing CSS chain link %d/%d: %s", i+1, len(chain), link)
		}
	}
	if strings.Contains(body, `href="/assets/basecoat.css"`) {
		t.Fatal("page still links removed basecoat.css")
	}
}

func TestServePageFaviconAndBrandMark(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	head := body[:strings.Index(body, `</head>`)]
	for _, link := range []string{
		`<link rel="icon" type="image/png" sizes="32x32" href="/assets/favicon.png">`,
		`<link rel="apple-touch-icon" sizes="180x180" href="/assets/apple-touch-icon.png">`,
	} {
		if !strings.Contains(head, link) {
			t.Fatalf("head missing favicon link: %s", link)
		}
	}
	mark := `<span class="brand-mark" aria-hidden="true"><img src="/assets/mark.svg" alt="" width="16" height="16"></span>`
	if !strings.Contains(body, mark) {
		t.Fatal("topbar brand mark missing SVG img — fell back to text")
	}

	s := newDashboardTestServer(t, 7, 17602)
	sh := s.Handler()
	rec = dashboardGet(t, sh, "/assets/favicon.png")
	if rec.Code != http.StatusOK {
		t.Fatalf("favicon.png status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("favicon.png Content-Type = %q", ct)
	}
	rec = dashboardGet(t, sh, "/assets/mark.svg")
	if rec.Code != http.StatusOK {
		t.Fatalf("mark.svg status = %d, want 200", rec.Code)
	}
}

func TestServeGrassCSSPencilValues(t *testing.T) {
	s := newDashboardTestServer(t, 7, 17601)
	h := s.Handler()
	rec := dashboardGet(t, h, "/assets/components/grass.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("grass.css status = %d, want 200", rec.Code)
	}
	css := rec.Body.String()
	for _, want := range []string{
		"flex-direction: row",
		"gap: 8px",
		"width: 100%",
		"font-weight: 600",
		"box-shadow: inset 0 0 0 1px var(--line)",
		"color: var(--text-primary)",
		"font-size: 11px",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("grass.css missing pencil value %q", want)
		}
	}
}

func TestServeResponsiveCSSPencilValues(t *testing.T) {
	s := newDashboardTestServer(t, 7, 17609)
	h := s.Handler()
	cases := []struct {
		path  string
		wants []string
	}{
		{"/assets/base.css", []string{
			"@media (max-width: 768px)",
			"padding: 20px",
			"gap: 14px",
			"@media (max-width: 390px)",
			"padding: 14px",
			"gap: 12px",
		}},
		{"/assets/components/topbar.css", []string{
			"margin: 0 20px",
			"padding: 10px 14px",
			"gap: 12px",
			"border-radius: var(--radius-lg)",
			"padding: 10px 12px",
			"gap: 10px",
		}},
		{"/assets/components/hero.css", []string{
			"grid-template-columns: repeat(2, 1fr)",
			"gap: 10px",
			"padding: 18px",
			"font-size: 24px",
			"gap: 8px",
			"padding: 14px",
			"font-size: 20px",
		}},
		{"/assets/components/panels.css", []string{
			`"recall token"`,
			`"approval approval"`,
			"gap: 14px",
			"max-width: 322px",
			`"recall"`,
			"max-width: 314px",
			"height: 92px",
			"padding: 12px",
			"gap: 9px",
		}},
		{"/assets/components/loop-band.css", []string{
			"padding: 14px",
			"gap: 10px",
			"flex-direction: column",
			"padding: 12px",
			"gap: 9px",
		}},
		{"/assets/components/tabs.css", []string{
			"padding: 8px 12px",
			"gap: 6px",
			"padding: 5px 10px",
			"font-size: 11px",
		}},
	}
	for _, tc := range cases {
		rec := dashboardGet(t, h, tc.path)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", tc.path, rec.Code)
		}
		css := rec.Body.String()
		for _, want := range tc.wants {
			if !strings.Contains(css, want) {
				t.Errorf("%s missing responsive pencil value %q", tc.path, want)
			}
		}
	}
}

func TestServeTabsAccordionMobileStructure(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`class="tabs-accordion-body"`,
		`#flint-tabs .tabs-accordion-item{background:var(--card);outline:1px solid var(--line);outline-offset:-0.5px;border-radius:10px;overflow:hidden}`,
		`#flint-tabs .tabs-accordion-summary{display:flex;align-items:center;gap:8px;cursor:pointer;padding:11px 12px;font-weight:600;color:var(--text-primary)}`,
		`#flint-tabs .tabs-accordion-body{display:flex;flex-direction:column;gap:6px;padding:0 12px 12px}`,
		`padding: 12px 16px`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("mobile accordion/modal markup missing %q", want)
		}
	}
}

func TestServeGrassHeatScaleTokens(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"var(--grass-l0)",
		"var(--grass-l4)",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("page missing grass scale token reference %q", want)
		}
	}
}

func TestGraphPagesRemoved(t *testing.T) {
	s := newDashboardTestServer(t, 7, 17606)
	h := s.Handler()
	for _, path := range []string{"/graph", "/api/graph.json", "/assets/graph.svg.js", "/assets/components/graph.css"} {
		rec := dashboardGet(t, h, path)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", path, rec.Code)
		}
	}
}

func TestServeAssetEmbedded(t *testing.T) {
	s := newDashboardTestServer(t, 7, 17601)
	h := s.Handler()

	rec := dashboardGet(t, h, "/assets/app.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("app.js status = %d, want 200 — embed path broken", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/javascript; charset=utf-8" {
		t.Fatalf("app.js Content-Type = %q", ct)
	}

	rec = dashboardGet(t, h, "/assets/tokens.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("tokens.css status = %d, want 200 — embed path broken", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/css; charset=utf-8" {
		t.Fatalf("tokens.css Content-Type = %q", ct)
	}

	rec = dashboardGet(t, h, "/assets/base.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("base.css status = %d, want 200 — embed path broken", rec.Code)
	}
	if b := rec.Body.String(); !strings.Contains(b, "scrollbar-gutter: stable") {
		t.Fatalf("base.css missing html scrollbar-gutter: stable — modal-open overflow shift regression")
	}

	rec = dashboardGet(t, h, "/assets/components/loop-band.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("components/loop-band.css status = %d, want 200 — embed path broken", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/css; charset=utf-8" {
		t.Fatalf("loop-band.css Content-Type = %q", ct)
	}

	rec = dashboardGet(t, h, "/assets/missing.js")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing asset status = %d, want 404", rec.Code)
	}
}

func TestServeAppJsTabScrollTracking(t *testing.T) {
	s := newDashboardTestServer(t, 7, 17605)
	h := s.Handler()

	rec := dashboardGet(t, h, "/assets/app.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("app.js status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"flint-tabs",
		"doc.scrollHeight - doc.clientHeight - window.scrollY <= 8",
		"requestAnimationFrame",
		"behavior: 'smooth'",
		"var wasAtEnd = atDocEnd()",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("app.js에 탭 전환 스크롤 추적 코드 %q 없음", want)
		}
	}
}

func TestServeAppJsNoPanelTip(t *testing.T) {
	s := newDashboardTestServer(t, 7, 17635)
	h := s.Handler()

	rec := dashboardGet(t, h, "/assets/app.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("app.js status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, ban := range []string{"panel-tip", "hoverTipEl", "placePanelTip", "data-tip-title"} {
		if strings.Contains(body, ban) {
			t.Errorf("app.js에 패널 툴팁 잔재 %q 존재 — F38 제거 위반", ban)
		}
	}
}

func TestServeChartTooltipDisabled(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"mode: 'nearest'",
		"intersect: false",
		"tooltip: { enabled: false }",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("인라인 차트 baseOpts에 툴팁 비활성 %q 없음", want)
		}
	}
	if strings.Contains(body, "backgroundColor: cssVar('--tooltip-bg'") {
		t.Error("인라인 차트에 툴팁 테마 잔재 — F38 제거 위반")
	}
}

func TestServeDiagnoseJSON(t *testing.T) {
	withCollectFake(t, fakeReportOutput(), nil)
	s := newDashboardTestServer(t, 7, 17602)
	h := s.Handler()

	rec := dashboardGet(t, h, "/api/diagnose.json")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if payload["days"] != float64(7) {
		t.Fatalf("days = %v, want 7", payload["days"])
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag header")
	}

	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest("GET", "/api/diagnose.json", nil)
	req2.Header.Set("If-None-Match", etag)
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusNotModified {
		t.Fatalf("If-None-Match status = %d, want 304", rec2.Code)
	}
}

func TestServeSectionsAllFive(t *testing.T) {
	withCollectFake(t, fakeReportOutput(), nil)
	s := newDashboardTestServer(t, 7, 17603)
	h := s.Handler()
	for _, area := range []string{
		"knowledge-hygiene", "recall-quality", "token-economy", "auto-tuning", "engine-ops",
	} {
		rec := dashboardGet(t, h, "/api/sections/"+area+".json")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", area, rec.Code)
		}
		var payload map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s body not JSON: %v", area, err)
		}
		if payload["area"] != area {
			t.Fatalf("%s area = %v", area, payload["area"])
		}
	}

	rec := dashboardGet(t, h, "/api/sections/unknown.json")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown section status = %d, want 404", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "<") {
		t.Fatalf("404 body must not carry markup: %q", rec.Body.String())
	}
}

func TestServeLocalOnly(t *testing.T) {
	s := newDashboardTestServer(t, 7, 17604)
	host, _, err := net.SplitHostPort(s.ln.Addr().String())
	if err != nil {
		t.Fatalf("listener addr %q: %v", s.ln.Addr().String(), err)
	}
	if host != "127.0.0.1" {
		t.Fatalf("listener host = %q, want 127.0.0.1", host)
	}
}

func TestServePendingApproveHandler(t *testing.T) {
	fs := &fakeStore{}
	s := NewServeServer(func(ctx context.Context) (wire.Store, error) { return fs, nil }, 7, 17607)
	if s.err != nil {
		t.Fatalf("NewServeServer: %v", s.err)
	}
	t.Cleanup(s.Close)
	h := s.Handler()

	post := func(path, body string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		var rd *strings.Reader
		if body != "" {
			rd = strings.NewReader(body)
		}
		var req *http.Request
		if rd != nil {
			req = httptest.NewRequest(http.MethodPost, path, rd)
		} else {
			req = httptest.NewRequest(http.MethodPost, path, nil)
		}
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := post("/api/pending/42/approve", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("approve status = %d, want 200 — body %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("approve body not JSON: %v", err)
	}
	if payload["ok"] != true || payload["id"] != float64(42) {
		t.Fatalf("approve payload = %v, want ok:true id:42", payload)
	}
	if len(fs.approvedIDs) != 1 || fs.approvedIDs[0] != 42 {
		t.Fatalf("approvedIDs = %v, want [42] — store Approve not called", fs.approvedIDs)
	}

	if rec := post("/api/pending/abc/approve", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want 400", rec.Code)
	}
	if rec := post("/api/pending/0/approve", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("zero id status = %d, want 400", rec.Code)
	}
	if rec := post("/api/pending/7/approve", `{"claim":"bogus"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid claim status = %d, want 400", rec.Code)
	}

	fs.approveErr = errors.New("boom")
	if rec := post("/api/pending/9/approve", ""); rec.Code != http.StatusInternalServerError {
		t.Fatalf("store error status = %d, want 500", rec.Code)
	}

	fs.approveErr = db.ErrNotFound
	if rec := post("/api/pending/11/approve", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("not found status = %d, want 404", rec.Code)
	}

	fs.approveErr = nil
	if rec := post("/api/pending/13/approve", `{"claim":"lesson"}`); rec.Code != http.StatusOK {
		t.Fatalf("valid claim status = %d, want 200 — body %s", rec.Code, rec.Body.String())
	}
	if n := len(fs.approvedClaims); n < 1 || fs.approvedClaims[n-1] != "lesson" {
		t.Fatalf("approvedClaims[-1] = %v, want lesson — claim body not forwarded", fs.approvedClaims)
	}
}

func TestServePendingApproveAllHandler(t *testing.T) {
	claims := map[int]string{51: "decision", 52: "", 53: "event", 54: "lesson"}
	fs := &fakeStore{queryFn: func(sql string, args ...any) ([][]any, error) {
		if strings.Contains(sql, "status = 'pending'") {
			return [][]any{
				{int32(51), "decision"}, {int32(52), ""},
				{int32(53), "event"}, {int32(54), "lesson"},
			}, nil
		}
		if strings.Contains(sql, "SELECT claim FROM knowledge") {
			if len(args) > 0 {
				if id, ok := args[0].(int); ok {
					return [][]any{{claims[id]}}, nil
				}
			}
			return nil, nil
		}
		return nil, nil
	}}
	s := NewServeServer(func(ctx context.Context) (wire.Store, error) { return fs, nil }, 7, 17611)
	if s.err != nil {
		t.Fatalf("NewServeServer: %v", s.err)
	}
	t.Cleanup(s.Close)
	h := s.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/pending/approve-all", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("approve-all status = %d, want 200 — body %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		OK       bool  `json:"ok"`
		Approved []int `json:"approved"`
		Skipped  []int `json:"skipped"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("approve-all body not JSON: %v", err)
	}
	if !payload.OK || !reflect.DeepEqual(payload.Approved, []int{51, 54}) || !reflect.DeepEqual(payload.Skipped, []int{52, 53}) {
		t.Fatalf("approve-all payload = %+v — want approved [51 54] skipped [52 53]", payload)
	}
	if !reflect.DeepEqual(fs.approvedIDs, []int{51, 54}) {
		t.Fatalf("approvedIDs = %v — claim 미설정 행이 승인됨", fs.approvedIDs)
	}
}

func TestServePendingHoldHandler(t *testing.T) {
	fs := &fakeStore{}
	s := NewServeServer(func(ctx context.Context) (wire.Store, error) { return fs, nil }, 7, 17609)
	if s.err != nil {
		t.Fatalf("NewServeServer: %v", s.err)
	}
	t.Cleanup(s.Close)
	h := s.Handler()

	post := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		return rec
	}

	rec := post("/api/pending/42/hold")
	if rec.Code != http.StatusOK {
		t.Fatalf("hold status = %d, want 200 — body %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("hold body not JSON: %v", err)
	}
	if payload["ok"] != true || payload["id"] != float64(42) {
		t.Fatalf("hold payload = %v, want ok:true id:42", payload)
	}
	if len(fs.heldIDs) != 1 || fs.heldIDs[0] != 42 {
		t.Fatalf("heldIDs = %v, want [42] — store HoldPending not called", fs.heldIDs)
	}

	if rec := post("/api/pending/abc/hold"); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want 400", rec.Code)
	}
	if rec := post("/api/pending/0/hold"); rec.Code != http.StatusBadRequest {
		t.Fatalf("zero id status = %d, want 400", rec.Code)
	}

	fs.holdErr = errors.New("boom")
	if rec := post("/api/pending/9/hold"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("store error status = %d, want 500", rec.Code)
	}

	fs.holdErr = db.ErrNotFound
	if rec := post("/api/pending/11/hold"); rec.Code != http.StatusNotFound {
		t.Fatalf("not found status = %d, want 404", rec.Code)
	}
}

func TestServePendingCardActionMarkup(t *testing.T) {
	savedTabs := buildTabsData
	t.Cleanup(func() { buildTabsData = savedTabs })
	buildTabsData = func(ctx context.Context, st wire.Store, rep ReportOutput) TabsData {
		var td TabsData
		td.Pending.Available = true
		td.Pending.Items = []ops.PendingItemCard{
			{ID: 31, Topic: "demo-topic", Verdict: "promote", AgeDays: 2, Origin: "observe"},
			{ID: 32, Topic: "demo-claimed", Verdict: "promote", AgeDays: 1, Origin: "observe", Claim: "lesson", ClaimSet: true},
		}
		return td
	}
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("page status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`data-id="31"`,
		`data-action="approve"`,
		`data-action="hold"`,
		`data-action="approve-all"`,
		`data-claim-select`,
		`claim-chip`,
		`<option value="decision">decision</option>`,
		`<option value="event">event</option>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("pending 카드 마크업에 %q 없음 — 액션 위임 앵커 누락", want)
		}
	}

	s := newDashboardTestServer(t, 7, 17608)
	sh := s.Handler()
	rec = dashboardGet(t, sh, "/assets/app.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("app.js status = %d, want 200", rec.Code)
	}
	js := rec.Body.String()
	for _, want := range []string{
		"/api/pending/",
		"/hold'",
		"data-action",
		"flint hold failed",
		"pbtn--error",
		"btn.disabled = true",
		"showToast",
		"/api/pending/approve-all",
		"toast-action",
		"onAction",
		"APPROVE_UNDO_MS",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("app.js에 pending 액션 코드 %q 없음", want)
		}
	}

	rec = dashboardGet(t, sh, "/assets/components/toast.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("toast.css status = %d, want 200", rec.Code)
	}
	css := rec.Body.String()
	for _, want := range []string{
		".toast-stack",
		".toast--error",
		".toast-action",
		".toast-close",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("toast.css에 %q 없음", want)
		}
	}
}

func TestServeGrassHeatGridOffsetZero(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `viewBox="0 0 739 125"`) {
		t.Fatal("heat-grid viewBox mismatch")
	}
	if !strings.Contains(body, `x="0" y="24"`) {
		t.Fatal("heat-grid first cell must start at x=0")
	}
	if !strings.Contains(body, `x="728" y="24"`) {
		t.Fatal("heat-grid last column must be at x=728")
	}
	if strings.Contains(body, `x="758"`) || strings.Contains(body, `x="30" y="24"`) {
		t.Fatal("heat-grid cells contain stale +30 offset")
	}
}

func TestServeCustomTooltipsRemoved(t *testing.T) {
	s := newDashboardTestServer(t, 7, 17636)
	h := s.Handler()

	rec := dashboardGet(t, h, "/assets/app.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("app.js status = %d, want 200", rec.Code)
	}
	appjs := rec.Body.String()
	for _, ban := range []string{"tipRafId", "positionPanelTip", "hidePanelTip"} {
		if strings.Contains(appjs, ban) {
			t.Errorf("app.js에 패널 툴팁 rAF 잔재 %q 존재 — F38 제거 위반", ban)
		}
	}
}

func knowledgeFakeList(t *testing.T, out ops.KnowledgeListData, listErr error, captured *int) {
	t.Helper()
	old := buildKnowledgeListFn
	buildKnowledgeListFn = func(ctx context.Context, st wire.Store, limit int) (ops.KnowledgeListData, error) {
		if captured != nil {
			*captured = limit
		}
		return out, listErr
	}
	t.Cleanup(func() { buildKnowledgeListFn = old })
}

func knowledgeFakeDetail(t *testing.T, out ops.KnowledgeDetailData, found bool) {
	t.Helper()
	old := buildKnowledgeDetailFn
	buildKnowledgeDetailFn = func(ctx context.Context, st wire.Store, id int) (ops.KnowledgeDetailData, bool) {
		return out, found
	}
	t.Cleanup(func() { buildKnowledgeDetailFn = old })
}

func TestHandleKnowledgeList(t *testing.T) {
	var captured int
	knowledgeFakeList(t, ops.KnowledgeListData{
		Items: []ops.KnowledgeCard{{
			ID: 3, Topic: "api gateway", Claim: "decision", Origin: "hook",
			Confidence: 0.8, Tags: "adr", RecallScore: 1.2, ReadCount: 5, LastRecalledAt: "12-15",
		}},
		Total:     1,
		Truncated: false,
	}, nil, &captured)
	s := newDashboardTestServer(t, 7, 17640)
	h := s.Handler()

	rec := dashboardGet(t, h, "/api/knowledge.json")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	items, ok := payload["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items = %v, want 1 card", payload["items"])
	}
	card, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("items[0] not object: %v", items[0])
	}
	if card["id"] != float64(3) || card["topic"] != "api gateway" {
		t.Fatalf("card = %v", card)
	}
	if payload["total"] != float64(1) {
		t.Fatalf("total = %v, want 1", payload["total"])
	}
	truncated, ok := payload["truncated"].(bool)
	if !ok || truncated {
		t.Fatalf("truncated = %v, want false", payload["truncated"])
	}
	if payload["limit"] != float64(50) {
		t.Fatalf("limit = %v, want 50", payload["limit"])
	}
	if captured != 50 {
		t.Fatalf("builder limit = %d, want 50", captured)
	}
}

func TestHandleKnowledgeLimitClamp(t *testing.T) {
	var captured int
	knowledgeFakeList(t, ops.KnowledgeListData{}, nil, &captured)
	s := newDashboardTestServer(t, 7, 17641)
	h := s.Handler()

	rec := dashboardGet(t, h, "/api/knowledge.json?limit=9999")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if payload["limit"] != float64(200) {
		t.Fatalf("limit = %v, want 200", payload["limit"])
	}
	if captured != 200 {
		t.Fatalf("builder limit = %d, want 200", captured)
	}
}

func TestHandleKnowledgeDetail(t *testing.T) {
	knowledgeFakeDetail(t, ops.KnowledgeDetailData{
		Card: ops.KnowledgeCard{
			ID: 3, Topic: "api gateway", Claim: "decision", Origin: "hook",
			Confidence: 0.8, Tags: "adr", RecallScore: 1.2, ReadCount: 5, LastRecalledAt: "12-15",
		},
		Content:      "The gateway retries idempotent POSTs twice.",
		Links:        []ops.KnowledgeLink{{Rel: "related", ID: 7, Topic: "gateway"}},
		SupersededBy: 0,
	}, true)
	s := newDashboardTestServer(t, 7, 17642)
	h := s.Handler()

	rec := dashboardGet(t, h, "/api/knowledge.json?id=3")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if payload["id"] != float64(3) || payload["topic"] != "api gateway" {
		t.Fatalf("payload id/topic = %v/%v", payload["id"], payload["topic"])
	}
	if payload["content"] != "The gateway retries idempotent POSTs twice." {
		t.Fatalf("content = %v", payload["content"])
	}
	links, ok := payload["links"].([]any)
	if !ok || len(links) != 1 {
		t.Fatalf("links = %v, want 1", payload["links"])
	}
	link, ok := links[0].(map[string]any)
	if !ok {
		t.Fatalf("links[0] not object: %v", links[0])
	}
	if link["rel"] != "related" || link["id"] != float64(7) || link["topic"] != "gateway" {
		t.Fatalf("link = %v", link)
	}
	if payload["superseded_by"] != float64(0) {
		t.Fatalf("superseded_by = %v, want 0", payload["superseded_by"])
	}
}

func TestHandleKnowledgeNotFound(t *testing.T) {
	knowledgeFakeDetail(t, ops.KnowledgeDetailData{}, false)
	s := newDashboardTestServer(t, 7, 17643)
	h := s.Handler()

	rec := dashboardGet(t, h, "/api/knowledge.json?id=999")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if payload["error"] != "not_found" {
		t.Fatalf("error = %v, want not_found", payload["error"])
	}
	if payload["id"] != float64(999) {
		t.Fatalf("id = %v, want 999", payload["id"])
	}
}

func TestHandleKnowledgeInvalidID(t *testing.T) {
	s := newDashboardTestServer(t, 7, 17644)
	h := s.Handler()

	for _, path := range []string{
		"/api/knowledge.json?id=abc",
		"/api/knowledge.json?limit=abc",
		"/api/knowledge.json?id=0",
	} {
		rec := dashboardGet(t, h, path)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s status = %d, want 400", path, rec.Code)
		}
		var payload map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s body not JSON: %v", path, err)
		}
		if payload["error"] != "invalid id" {
			t.Fatalf("%s error = %v, want invalid id", path, payload["error"])
		}
	}
}

func TestHandleKnowledgeStoreDown(t *testing.T) {
	s := NewServeServer(func(ctx context.Context) (wire.Store, error) {
		return nil, errors.New("store down")
	}, 7, 17645)
	if s.err != nil {
		t.Fatalf("NewServeServer: %v", s.err)
	}
	h := s.Handler()

	for _, path := range []string{
		"/api/knowledge.json",
		"/api/knowledge.json?id=3",
		"/api/knowledge.json?limit=abc",
	} {
		rec := dashboardGet(t, h, path)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s status = %d, want 503", path, rec.Code)
		}
		var payload map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s body not JSON: %v", path, err)
		}
		if payload["error"] != "knowledge unavailable" {
			t.Fatalf("%s error = %v, want knowledge unavailable", path, payload["error"])
		}
	}
}
