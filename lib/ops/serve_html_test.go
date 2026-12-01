package ops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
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
	savedDBList := serveDBListFn
	t.Cleanup(func() {
		collectReportFn = savedCollect
		dbHandshakeFn = savedHandshake
		ComposePsFn = savedCompose
		serveDBListFn = savedDBList
	})
	if !real {
		collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
			return fakeServeOutput(), nil
		}
		dbHandshakeFn = func(ctx context.Context, st wire.Store) (db.EngineInfo, error) {
			return db.EngineInfo{Kind: "doltgres", Version: "1.32.0"}, nil
		}
		ComposePsFn = func(ctx context.Context) ([]byte, error) { return nil, errors.New("compose unavailable") }
		serveDBListFn = func(ctx context.Context, st wire.Store) []serveDBEntry {
			return []serveDBEntry{{Name: "flint", Current: true}, {Name: "demo_game"}}
		}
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
		`data-i18n="nav.brand_sub"`,
		`id="db-popover"`,
		`data-hero="hero"`,
		`data-slot="loop_band"`,
		`data-slot="heat_band"`,
		`data-slot="panels_row"`,
		`data-panels-row`,
		`data-area="recall-quality"`,
		`data-area="token-economy"`,
		`data-area="approval"`,
		`data-slot="tabs_area"`,
		`id="page-footer"`,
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

func TestServePageTopbarComponent(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	top := sectionBetween(t, body, `id="topbar"`, `</header>`)
	for _, want := range []string{
		`class="brand-mark"`,
		`class="brand-tx"`,
		`class="brand-name">flint<`,
		`data-i18n="nav.brand_sub"`,
		`<span class="spacer"></span>`,
		`id="db-popover"`,
		`id="db-chip"`,
		`class="db-dot"`,
		`class="caret"`,
		`doltgres 1.32.0`,
		`class="db-list"`,
		`class="db-row is-current"><span class="mono db-name">flint</span>`,
		`class="db-row"><span class="mono db-name">demo_game</span>`,
		`data-i18n="common.as_of"`,
		`id="help-toggle" role="switch"`,
		`class="switch-knob"`,
		`data-i18n="nav.show_help"`,
		`id="refresh"`,
		`data-i18n="common.refresh"`,
		`id="gear-btn"`,
		`data-i18n-aria-label="nav.settings"`,
	} {
		if !strings.Contains(top, want) {
			t.Errorf("topbar missing %s:\n%s", want, top)
		}
	}
	if strings.Contains(top, `href="/graph"`) {
		t.Error("topbar에 그래프 링크 잔재 — 설계(v6F5CV Topbar)는 그래프 링크 없음, 풋터 이동")
	}
	if strings.Contains(top, `chip--on`) {
		t.Error("폴링 꺼짐(기본) 상태에서 auto 칩 렌더됨")
	}
}

func TestServePageHelpToggleScript(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	body := rec.Body.String()
	if !strings.Contains(body, `help-off`) || !strings.Contains(body, `help-toggle`) {
		t.Fatal("설명 보기 토글 JS(help-off 클래스 토글) 없음")
	}
	if !strings.Contains(body, `body.help-off .help-btn`) {
		t.Error("help-off 상태에서 HelpBtn 은닉 규칙 없음")
	}
}

func TestServePageTopbarPollChip(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/?poll=30")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	top := sectionBetween(t, rec.Body.String(), `id="topbar"`, `</header>`)
	if !strings.Contains(top, `chip-poll`) || !strings.Contains(top, `data-i18n="nav.auto_refresh_on"`) {
		t.Errorf("폴링 켜짐 상태 poll 칩 미렌더:\n%s", top)
	}
	if !strings.Contains(top, ">30s<") {
		t.Errorf("auto 칩에 폴링 주기(30s) 미표기:\n%s", top)
	}
}

func TestServePageFooterGraphLink(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	body := rec.Body.String()
	footer := sectionBetween(t, body, `id="page-footer"`, `</footer>`)
	if !strings.Contains(footer, `href="/graph"`) || !strings.Contains(footer, `data-i18n="nav.graph"`) {
		t.Errorf("풋터에 그래프 링크 없음(탑바 제거로 유일한 진입로):\n%s", footer)
	}
	if strings.Contains(footer, `id="db-popover"`) {
		t.Error("풋터에 db-popover 잔재 — 탑바 이동")
	}
}

func TestServeDBListQuery(t *testing.T) {
	fs := &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "current_database()") {
			return [][]any{{"flint"}}, nil
		}
		if strings.Contains(sql, "pg_database") {
			return [][]any{{"template0"}, {"demo_game"}, {"flint"}, {"template1"}, {"postgres"}}, nil
		}
		return nil, nil
	}}
	got := serveDBList(context.Background(), fs)
	want := []serveDBEntry{{Name: "demo_game"}, {Name: "flint", Current: true}, {Name: "postgres"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("serveDBList = %+v, want %+v (template* 제외·이름 정렬·현재 DB 표기)", got, want)
	}
}

func TestServeDBListQueryError(t *testing.T) {
	fs := &fakeStore{queryErr: errors.New("boom")}
	if got := serveDBList(context.Background(), fs); got != nil {
		t.Fatalf("쿼리 실패 시 nil 원칙 위반: %+v", got)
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
	lastHero := -1
	for _, marker := range []string{`class="hero-banner`, `class="hero-stats"`, `class="hero-headline"`} {
		idx := strings.Index(hero, marker)
		if idx < 0 {
			t.Fatalf("hero 자식 노드 %s 누락 (Diag Banner→Stat Row→Headline 순서):\n%s", marker, hero)
		}
		if idx <= lastHero {
			t.Fatalf("hero 자식 순서 위반: %s (idx %d after %d)", marker, idx, lastHero)
		}
		lastHero = idx
	}
	for _, want := range []string{"40", "61", "27", "3", "% · 30일"} {
		if !strings.Contains(hero, want) {
			t.Fatalf("hero missing stat value %s:\n%s", want, hero)
		}
	}
	wantHeadline := "[flint] active 40 · pending 3 · recent decisions 0 — expand: flint hot --full"
	if !strings.Contains(hero, wantHeadline) {
		t.Fatalf("hero missing verbatim headline %q", wantHeadline)
	}
	if !strings.Contains(hero, "demo (synthetic-signal)") {
		t.Fatal("hero alert banner missing signal summary (value+key)")
	}
}

func TestServePageHeroStatAlertTone(t *testing.T) {
	savedCollect := collectReportFn
	t.Cleanup(func() { collectReportFn = savedCollect })
	rep := fakeServeOutput()
	rep.Diagnosis = []DiagnosisItem{
		{Signal: "pending_backlog", Value: "demo", Basis: "demo", Action: "demo"},
		{Signal: "dead_knowledge", Value: "demo", Basis: "demo", Action: "demo"},
	}
	collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
		return rep, nil
	}
	h := HTMLHandler(func(ctx context.Context) (wire.Store, error) {
		return &fakeStore{}, nil
	}, 30)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	hero := sectionBetween(t, rec.Body.String(), `data-hero="hero"`, `data-slot="loop_band"`)
	if got := strings.Count(hero, "hero-stat is-alert"); got != 2 {
		t.Fatalf("경보 스탯 카드 수 = %d, want 2(pending_backlog·dead_knowledge만 경보 변주):\n%s", got, hero)
	}
	for _, key := range []string{"hero.stat.pending", "hero.stat.active"} {
		i := strings.Index(hero, `data-i18n="`+key+`"`)
		if i < 0 {
			t.Fatalf("%s 카드 미발견", key)
		}
		if !nearestStatClass(t, hero, i, true) {
			t.Errorf("%s 카드에 is-alert 변주 없음", key)
		}
	}
	for _, key := range []string{"hero.stat.hit_pct", "hero.stat.dup_prevented"} {
		i := strings.Index(hero, `data-i18n="`+key+`"`)
		if i < 0 {
			t.Fatalf("%s 카드 미발견", key)
		}
		if nearestStatClass(t, hero, i, false) {
			t.Errorf("%s 카드가 무매핑 신호인데 경보 변주 출력됨", key)
		}
	}
}

func nearestStatClass(t *testing.T, hero string, labelIdx int, wantAlert bool) bool {
	t.Helper()
	alert := strings.LastIndex(hero[:labelIdx], `class="hero-stat is-alert"`)
	plain := strings.LastIndex(hero[:labelIdx], `class="hero-stat"`)
	if wantAlert {
		return alert >= 0 && (plain < 0 || plain < alert)
	}
	return alert >= 0 && (plain < 0 || plain < alert)
}

func TestServePageHeroBannerHiddenWhenNormal(t *testing.T) {
	h := serveHTMLFixture(t)
	rep := fakeServeOutput()
	rep.Diagnosis = nil
	collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
		return rep, nil
	}
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	hero := sectionBetween(t, rec.Body.String(), `data-hero="hero"`, `data-slot="loop_band"`)
	if strings.Contains(hero, `hero-banner`) {
		t.Errorf("정상 상태에서 hero-banner 렌더됨 — 신호 0건이면 배너 마크업 자체 미생성:\n%s", hero[:min(len(hero), 600)])
	}
	if !strings.Contains(hero, `class="hero-stats"`) {
		t.Error("배너 부재 시 히어로가 Stat Row부터 시작해야 함")
	}
}

func TestServePageHeroBannerAlertStructure(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	hero := sectionBetween(t, rec.Body.String(), `data-hero="hero"`, `data-slot="loop_band"`)
	banner := sectionBetween(t, hero, `class="hero-banner`, `class="hero-stats"`)
	for _, want := range []string{
		`class="hero-banner is-alert" role="status"`,
		`class="banner-dot" aria-hidden="true"`,
		`class="banner-dt"`,
		`class="banner-title"`,
		`>건강 신호 1건 — 확인 필요<`,
		`class="banner-sub"`,
		`demo (synthetic-signal) — 각 신호의 권고 조치는 행 클릭`,
		`class="banner-link" href="#flint-tab-health"`,
		`>1건 처리하기 →<`,
	} {
		if !strings.Contains(banner, want) {
			t.Errorf("경보 배너 구조 미충족(내보내기 Diag Banner): %s 없음:\n%s", want, banner)
		}
	}
	if strings.Contains(banner, `badge`) {
		t.Error("경보 배너에 구형 badge 잔재 — 제목 14/600 단일 구조로 대체됨")
	}
}

func TestServePageHeroStatsFlexRow(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	hero := sectionBetween(t, rec.Body.String(), `data-hero="hero"`, `data-slot="loop_band"`)
	if got := strings.Count(hero, `class="hero-stat"`); got != 4 {
		t.Fatalf("박스 없는 스탯 항목 수 = %d, want 4 — card 클래스 제거·플렉스 행 전환:\n%s", got, hero)
	}
	if strings.Contains(hero, `card hero-stat`) {
		t.Error("스탯에 card 박스 클래스 잔재 — 설계는 카드 배경/보더 없이 히어로 패널 위 직접 배열")
	}
}

func TestServePageHeroStatNoAlertWhenSignalsMappedNone(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	hero := sectionBetween(t, rec.Body.String(), `data-hero="hero"`, `data-slot="loop_band"`)
	if got := strings.Count(hero, "hero-stat is-alert"); got != 0 {
		t.Fatalf("미매핑 신호(synthetic-signal)로 스탯 경보 변주 %d건 발화 — 매핑된 신호만 경보", got)
	}
}

func TestServePageChartStyling(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"function rgba(",
		"fill: true",
		"tension: 0.35",
		"borderRadius: 4",
		"size: 10",
		"grid: { display: false }",
		"cssVar('--grid-line'",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("차트 스타일링 토큰 누락(설계 소프트 톤): %s", want)
		}
	}
	if !strings.Contains(body, "'26'") {
		t.Error("라인 영역 반투명 fill(토큰색 15%≈hex 26) 미적용")
	}
	if strings.Contains(body, "chart-approval") || strings.Contains(body, "doughnut") || strings.Contains(body, `"approve"`) {
		t.Error("승인 도넛 잔재(chart-approval·doughnut·approve 데이터) — 내보내기 원천에 도넛 없음, 폐기 판정 반영")
	}
}

func TestServePageHeroStatRows(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	hero := sectionBetween(t, rec.Body.String(), `data-hero="hero"`, `data-slot="loop_band"`)
	stats := sectionBetween(t, hero, `class="hero-stats"`, `class="hero-headline"`)
	if got := strings.Count(stats, `class="hero-stat"`) + strings.Count(stats, `class="hero-stat is-alert"`); got != 4 {
		t.Fatalf("스탯 카드 %d개, want 4:\n%s", got, stats)
	}
	for _, key := range []string{"hero.stat.active", "hero.stat.hit_pct", "hero.stat.dup_prevented", "hero.stat.pending"} {
		i := strings.Index(stats, `data-i18n="`+key+`"`)
		if i < 0 {
			t.Fatalf("%s 라벨 미발견", key)
		}
		start := i - 200
		if start < 0 {
			start = 0
		}
		card := sectionBetween(t, stats[start:], `class="stat-lr"`, `class="stat-sr"`)
		vr := strings.Index(card, `class="stat-vr"`)
		if vr < 0 {
			t.Errorf("%s 카드에 stat-vr(값 행) 없음", key)
			continue
		}
		if !strings.Contains(card[vr:], `class="stat-value"`) {
			t.Errorf("%s 카드 값(stat-value) 없음", key)
		}
		if !strings.Contains(card[vr:], `class="stat-unit"`) {
			t.Errorf("%s 카드 단위(stat-unit) 없음", key)
		}
		if !strings.Contains(card, `class="help-btn"`) {
			t.Errorf("%s 카드 HelpBtn 없음", key)
		}
	}
}

func TestServePageHeroSpark(t *testing.T) {
	h := serveHTMLFixture(t)
	rec := serveHTMLGet(t, h, "/")
	hero := sectionBetween(t, rec.Body.String(), `data-hero="hero"`, `data-slot="loop_band"`)
	if got := strings.Count(hero, `class="spark"`); got != 1 {
		t.Fatalf("spark svg 수 = %d, want 1(적중률 카드만 — 실측 reads 추이):\n%s", got, hero)
	}
	if !strings.Contains(hero, `class="spark-line"`) || !strings.Contains(hero, `class="spark-fill"`) {
		t.Error("spark svg에 fill·line 패스 없음")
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
	rep := fakeServeOutput()
	rep.Diagnosis = nil
	collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
		return rep, nil
	}
	rec := serveHTMLGet(t, h, "/")
	body := rec.Body.String()
	keyRe := regexp.MustCompile(`data-i18n(?:-[a-z]+)*="([a-z0-9_.]+)"`)
	keys := map[string]bool{}
	for _, m := range keyRe.FindAllStringSubmatch(body, -1) {
		keys[m[1]] = true
	}
	if len(keys) < 10 {
		t.Fatalf("data-i18n 키가 %d개뿐 — 라벨 전부 키화 필요(T9 카탈로그)", len(keys))
	}
	for _, want := range []string{"common.refresh", "nav.settings", "nav.graph", "nav.show_help", "hero.stat.active", "hero.stat.hit_pct", "hero.stat.dup_prevented", "hero.stat.pending", "hero.headline_tag", "panel.recall_quality", "panel.token_economy", "panel.pending_queue", "common.as_of"} {
		if !keys[want] {
			t.Fatalf("필수 i18n 키 누락: %s", want)
		}
	}
	raw, err := os.ReadFile("web/i18n.json")
	if err != nil {
		t.Fatalf("i18n.json 읽기 실패: %v", err)
	}
	var cat map[string]map[string]string
	if err := json.Unmarshal(raw, &cat); err != nil {
		t.Fatalf("i18n.json 파싱 실패: %v", err)
	}
	for key := range keys {
		if _, ok := cat[key]; !ok {
			t.Errorf("data-i18n 키 %q가 카탈로그에 없음(T9)", key)
		}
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
	saved := collectReportFn
	t.Cleanup(func() { collectReportFn = saved })
	rep := fakeServeOutput()
	rep.Diagnosis = []DiagnosisItem{{
		Signal: "<script>alert(1)</script>", Value: "demo", Basis: "demo", Action: "demo",
	}}
	collectReportFn = func(ctx context.Context, st wire.Store, days int) (ReportOutput, error) {
		return rep, nil
	}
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
