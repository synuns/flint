package ops

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

func fakeServeOutput() ReportOutput {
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

func serveHTMLFixture(t *testing.T) http.Handler {
	t.Helper()
	real := os.Getenv("SUPERLITE_REAL") == "1"
	savedCollect := collectReportFn
	savedHandshake := dbHandshakeFn
	savedCompose := ComposePsFn
	t.Cleanup(func() {
		collectReportFn = savedCollect
		dbHandshakeFn = savedHandshake
		ComposePsFn = savedCompose
	})
	if !real {
		collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
			return fakeServeOutput(), nil
		}
		dbHandshakeFn = func(ctx context.Context, st wire.Store) (db.EngineInfo, error) {
			return db.EngineInfo{Kind: "doltgres", Version: "1.32.0"}, nil
		}
		ComposePsFn = func(ctx context.Context) ([]byte, error) { return nil, errors.New("compose unavailable") }
	}
	return HTMLHandler(func(ctx context.Context) (wire.Store, error) {
		return &fakeStore{}, nil
	}, 30)
}

func serveHTMLGet(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestServePageStructure(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	order := []string{
		`id="topbar"`,
		`data-hero="hero"`,
		`data-slot="loop_band"`,
		`data-slot="heat_band"`,
		`data-area="recall-quality"`,
		`data-area="token-economy"`,
		`data-area="approval"`,
		`data-slot="tabs_area"`,
		`id="page-footer"`,
		`id="db-popover"`,
	}
	last := -1
	for _, attr := range order {
		idx := strings.Index(body, attr)
		if idx < 0 {
			t.Fatalf("missing %s in rendered page", attr)
		}
		if idx <= last {
			t.Fatalf("%s out of order (idx %d after %d)", attr, idx, last)
		}
		last = idx
	}
}

func TestServePageHeroBindings(t *testing.T) {
	if os.Getenv("SUPERLITE_REAL") == "1" {
		t.Skip("synthetic values only")
	}
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	hero := sectionBetween(t, body, `data-hero="hero"`, `data-slot="loop_band"`)
	for _, want := range []string{"40", "61%", "27", "3"} {
		if !strings.Contains(hero, want) {
			t.Fatalf("hero missing stat value %s:\n%s", want, hero)
		}
	}
	wantHeadline := "[flint] active 40 · pending 3 · recent decisions 0 — expand: flint hot --full"
	if !strings.Contains(hero, wantHeadline) {
		t.Fatalf("hero missing verbatim headline %q", wantHeadline)
	}
	if !strings.Contains(hero, "synthetic-signal: demo (basis: demo) → demo") {
		t.Fatal("hero diagnosis banner missing sentence")
	}
}

func TestServePageSlotPlaceholderRender(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 — producers(T3/T4/T7) 미등록 상태에서도 슬롯 플레이스홀더 렌더 필요", rec.Code)
	}
}

func TestServeSlotRegistration(t *testing.T) {
	RegisterServeSlot(`{{define "loop_band"}}<p data-loop-slot="ok">LOOP-OK</p>{{end}}`)
	t.Cleanup(func() { RegisterServeSlot(serveLoopTmpl) })
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "LOOP-OK") {
		t.Fatal("등록된 슬롯 템플릿이 플레이스홀더를 대체하지 못함")
	}
}

func TestServeGraphRouteStub(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/graph")
	if rec.Code != http.StatusOK {
		t.Fatalf("/graph status = %d, want 200 (라우트 선행 등록 — 게이트 정정④)", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("/graph content-type = %q", ct)
	}
}

func TestServePageI18nKeys(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	body := rec.Body.String()
	keyRe := regexp.MustCompile(`data-i18n="([a-z0-9_.]+)"`)
	keys := map[string]bool{}
	for _, m := range keyRe.FindAllStringSubmatch(body, -1) {
		keys[m[1]] = true
	}
	if len(keys) < 10 {
		t.Fatalf("data-i18n 키가 %d개뿐 — 라벨 전부 키화 필요(T9 카탈로그)", len(keys))
	}
	for _, want := range []string{"common.refresh", "nav.settings", "nav.graph", "hero.stat.active", "hero.stat.hit_pct", "hero.stat.dup_prevented", "hero.stat.pending", "hero.headline", "panel.recall_quality", "panel.token_economy", "panel.pending_queue", "common.as_of"} {
		if !keys[want] {
			t.Fatalf("필수 i18n 키 누락: %s", want)
		}
	}
	if regexp.MustCompile(`[가-힣]`).MatchString(string(servePageTmpl)) {
		t.Fatal("템플릿에 하드코딩 한글 라벨 잔재 — 카탈로그 키 사용(T9)")
	}
}

func TestServePageEngineChip(t *testing.T) {
	if os.Getenv("SUPERLITE_REAL") == "1" {
		t.Skip("synthetic engine info only")
	}
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	body := rec.Body.String()
	if !strings.Contains(body, "doltgres") || !strings.Contains(body, "1.32.0") {
		t.Fatal("DB 칩에 엔진 종류·버전 미표기")
	}
}

func TestServePageEngineChipFallback(t *testing.T) {
	savedCollect := collectReportFn
	savedHandshake := dbHandshakeFn
	t.Cleanup(func() {
		collectReportFn = savedCollect
		dbHandshakeFn = savedHandshake
	})
	collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
		return fakeServeOutput(), nil
	}
	dbHandshakeFn = func(ctx context.Context, st wire.Store) (db.EngineInfo, error) {
		return db.EngineInfo{}, errors.New("engine unreachable")
	}
	h := HTMLHandler(func(ctx context.Context) (wire.Store, error) {
		return &fakeStore{}, nil
	}, 30)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d — handshake 실패가 페이지 전체를 죽이면 안 됨", rec.Code)
	}
}

func withServeCollectFake(t *testing.T) {
	t.Helper()
	saved := collectReportFn
	t.Cleanup(func() { collectReportFn = saved })
	collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
		return fakeServeOutput(), nil
	}
}

func TestHTMLEscape(t *testing.T) {
	withServeCollectFake(t)
	h := HTMLHandler(func(ctx context.Context) (wire.Store, error) {
		return &fakeStore{}, nil
	}, 30)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "<script>alert(1)") {
		t.Fatal("raw script payload leaked through template")
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Fatal("payload not escaped as expected")
	}
}

func TestServeHTMLValues(t *testing.T) {
	withServeCollectFake(t)
	h := HTMLHandler(func(ctx context.Context) (wire.Store, error) {
		return &fakeStore{}, nil
	}, 30)
	rec := serveHTMLGet(t, h, "/")
	body := rec.Body.String()
	for _, want := range []string{"142", "9"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing value %s", want)
		}
	}
}

func TestServeHTMLZeroHitUnownedInRecallPanel(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	recall := sectionBetween(t, body, `data-area="recall-quality"`, `data-area="token-economy"`)
	if !strings.Contains(recall, "7.5%") {
		t.Fatalf("회상 품질 패널에 zero-hit unowned 값 7.5%% 누락 (spec M3):\n%s", recall)
	}
}

func sectionBetween(t *testing.T, body, startAttr, endAttr string) string {
	t.Helper()
	i := strings.Index(body, startAttr)
	if i < 0 {
		t.Fatalf("missing %s", startAttr)
	}
	rest := body[i:]
	j := strings.Index(rest, endAttr)
	if j < 0 {
		t.Fatalf("missing %s after %s", endAttr, startAttr)
	}
	return rest[:j]
}

func TestServeHTMLProtocol(t *testing.T) {
	h := serveHTMLFixture(t)
	if rec := serveHTMLGet(t, h, "/nope"); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown path status = %d, want 404", rec.Code)
	}
}

func TestServeHTMLCollectError(t *testing.T) {
	saved := collectReportFn
	t.Cleanup(func() { collectReportFn = saved })
	collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
		return ReportOutput{}, errors.New("engine down")
	}
	h := HTMLHandler(func(ctx context.Context) (wire.Store, error) {
		return &fakeStore{}, nil
	}, 30)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code == http.StatusOK {
		t.Fatal("collect error must not render 200 page")
	}
}

func TestServeHandshakeSingleAttemptOnQueryError(t *testing.T) {
	fs := &fakeStore{queryErr: errors.New("boom")}
	_, err := serveHandshake(context.Background(), fs)
	if err == nil {
		t.Fatal("query error must surface as handshake error")
	}
	attempts := 0
	fs.qmu.Lock()
	for _, q := range fs.queries {
		if strings.Contains(q, "SELECT version()") {
			attempts++
		}
	}
	fs.qmu.Unlock()
	if attempts != 1 {
		t.Fatalf("version() 시도 %d회 — 페이지 렌더 경로에서 재시도 금지(1회)", attempts)
	}
}

func TestServePageTabsBudgetBounded(t *testing.T) {
	savedCollect := collectReportFn
	savedCompose := ComposePsFn
	t.Cleanup(func() {
		collectReportFn = savedCollect
		ComposePsFn = savedCompose
	})
	collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
		return fakeServeOutput(), nil
	}
	ComposePsFn = func(ctx context.Context) ([]byte, error) {
		select {
		case <-time.After(5 * time.Second):
			return nil, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	h := HTMLHandler(func(ctx context.Context) (wire.Store, error) {
		return &fakeStore{}, nil
	}, 30)
	start := time.Now()
	rec := serveHTMLGet(t, h, "/")
	elapsed := time.Since(start)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("페이지 렌더 %v — 탭 조립 예산 초과로 블로킹 (느린 doctor 체크가 '/'를 잡으면 안 됨)", elapsed)
	}
}

func TestServeHTMLRefreshTargetsMainOnly(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "documentElement.innerHTML") {
		t.Fatal("refresh가 문서 전체를 교체 — 첫 갱신 후 리스너 유실")
	}
	if !strings.Contains(body, "querySelector('main')") {
		t.Fatal("refresh는 main 영역만 교체해야 리스너·폴링 간섭 없음")
	}
}

func TestServeSlotRegistryConcurrentSafe(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			RegisterServeSlot(`{{define "heat_band"}}{{end}}`)
		}()
	}
	wg.Wait()
}

type heatCloseSensitiveStore struct {
	*fakeStore
	closed bool
}

func (c *heatCloseSensitiveStore) Close() { c.closed = true }

func (c *heatCloseSensitiveStore) DailyRecallCounts(ctx context.Context, kind string, days int) ([]wire.DayCount, error) {
	if c.closed {
		return nil, errors.New("store closed")
	}
	return []wire.DayCount{{Day: heatTestNow().AddDate(0, 0, -1), Count: 5}}, nil
}

func TestServePageHeatBandQueriedBeforeStoreClose(t *testing.T) {
	savedCollect := collectReportFn
	savedHandshake := dbHandshakeFn
	savedCompose := ComposePsFn
	savedNow := heatBandNowFn
	heatBandNowFn = heatTestNow
	t.Cleanup(func() {
		collectReportFn = savedCollect
		dbHandshakeFn = savedHandshake
		ComposePsFn = savedCompose
		heatBandNowFn = savedNow
	})
	collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
		return fakeServeOutput(), nil
	}
	dbHandshakeFn = func(ctx context.Context, st wire.Store) (db.EngineInfo, error) {
		return db.EngineInfo{Kind: "doltgres", Version: "1.32.0"}, nil
	}
	ComposePsFn = func(ctx context.Context) ([]byte, error) { return nil, errors.New("compose unavailable") }
	st := &heatCloseSensitiveStore{fakeStore: &fakeStore{}}
	h := HTMLHandler(func(ctx context.Context) (wire.Store, error) { return st, nil }, 7)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "data-heat-band") {
		t.Fatal("잔디 밴드 미렌더")
	}
	if !strings.Contains(body, "heat-l1") {
		t.Fatal("잔디 셀 레벨 미렌더 — st.Close() 이후 DailyRecallCounts 조회로 실DB에서 잔디가 항상 빈 그리드로 떨어짐")
	}
}
