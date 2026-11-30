package ops

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

func newSettingsTemplate(src string) (*template.Template, error) {
	return template.New("serve_page").Parse(src)
}

func renderSettingsPanel(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("serve_settings.tmpl.html")
	if err != nil {
		t.Fatalf("serve_settings.tmpl.html 읽기 실패: %v", err)
	}
	tmpl, err := newSettingsTemplate(string(raw))
	if err != nil {
		t.Fatalf("템플릿 파싱 실패: %v", err)
	}
	var b strings.Builder
	if err := tmpl.ExecuteTemplate(&b, "settings_panel", nil); err != nil {
		t.Fatalf("settings_panel 렌더 실패: %v", err)
	}
	return b.String()
}

func settingsJSSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("web/settings.js")
	if err != nil {
		t.Fatalf("web/settings.js 읽기 실패: %v", err)
	}
	return string(raw)
}

func TestSettingsPanelStructure(t *testing.T) {
	html := renderSettingsPanel(t)
	for _, want := range []string{
		`id="settings-panel"`,
		`data-open="false"`,
		`role="dialog"`,
		`id="settings-close"`,
		`id="settings-copy-url"`,
		`id="settings-reset"`,
		`data-i18n="settings.note"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("패널 구조 요소 부재 %q", want)
		}
	}
	choices := map[string][]string{
		"lang":   {"system", "ko", "en"},
		"theme":  {"system", "dark", "light"},
		"tz":     {"local", "utc"},
		"window": {"7d", "14d"},
		"poll":   {"off", "30s", "60s", "300s", "900s"},
	}
	for setting, values := range choices {
		for _, v := range values {
			marker := `data-setting="` + setting + `" data-value="` + v + `"`
			if !strings.Contains(html, marker) {
				t.Errorf("세그먼트 부재 %s=%s", setting, v)
			}
		}
	}
}

func TestSettingsPanelServerBlind(t *testing.T) {
	html := renderSettingsPanel(t)
	for _, banned := range []string{"<form", "action=", "method=", "fetch("} {
		if strings.Contains(html, banned) {
			t.Errorf("서버 전송 요소 존재 %q — 설정은 브라우저 저장 전용", banned)
		}
	}
}

func TestSettingsPanelI18nKeys(t *testing.T) {
	html := renderSettingsPanel(t)
	for _, key := range []string{
		`data-i18n="settings.title"`,
		`data-i18n="settings.language"`,
		`data-i18n="settings.theme"`,
		`data-i18n="settings.timezone"`,
		`data-i18n="settings.window"`,
		`data-i18n="settings.auto_refresh"`,
		`data-i18n="settings.copy_url"`,
		`data-i18n="settings.reset"`,
	} {
		if !strings.Contains(html, key) {
			t.Errorf("i18n 키 부재 %s", key)
		}
	}
}

func TestSettingsPanelLoadsScript(t *testing.T) {
	html := renderSettingsPanel(t)
	if strings.Contains(html, `src="/assets/settings.js"`) {
		t.Error("settings_panel이 settings.js를 자체 로드 — serve_page의 단일 로드와 이중 로딩(모달 togglePanel 순효과) 유발")
	}
	page := servePageTmpl
	if got := strings.Count(page, `src="/assets/settings.js"`); got != 1 {
		t.Errorf("serve_page settings.js 로드 수 = %d, want 1", got)
	}
}

func TestSettingsJSSettingKeys(t *testing.T) {
	js := settingsJSSource(t)
	re := regexp.MustCompile(`SETTING_KEYS = \[([^\]]+)\]`)
	m := re.FindStringSubmatch(js)
	if m == nil {
		t.Fatal("SETTING_KEYS 정의 부재")
	}
	got := map[string]bool{}
	for _, part := range strings.Split(m[1], ",") {
		got[strings.Trim(strings.TrimSpace(part), "'\"")] = true
	}
	for _, key := range []string{"lang", "theme", "tz", "window", "poll"} {
		if !got[key] {
			t.Errorf("설정 키 부재 %q", key)
		}
	}
	if len(got) != 5 {
		t.Errorf("설정 키 과잉 %v", got)
	}
}

func TestSettingsJSStorageRoundtrip(t *testing.T) {
	js := settingsJSSource(t)
	if !strings.Contains(js, "'flint.settings'") {
		t.Error("localStorage 네임스페이스 flint.settings 부재")
	}
	if !strings.Contains(js, "JSON.stringify(settings)") {
		t.Error("저장 경로 JSON.stringify 부재 — 왕복 쓰기")
	}
	if !strings.Contains(js, "JSON.parse(raw)") {
		t.Error("로드 경로 JSON.parse 부재 — 왕복 읽기")
	}
	if !strings.Contains(js, "normalize(") {
		t.Error("비정상값 폴백 normalize 부재")
	}
	defRe := regexp.MustCompile(`DEFAULTS = \{([^}]+)\}`)
	m := defRe.FindStringSubmatch(js)
	if m == nil {
		t.Fatal("DEFAULTS 정의 부재")
	}
	for _, key := range []string{"lang:", "theme:", "tz:", "window:", "poll:"} {
		if !strings.Contains(m[1], key) {
			t.Errorf("기본값 부재 %s", key)
		}
	}
}

func TestSettingsJSURLSync(t *testing.T) {
	js := settingsJSSource(t)
	re := regexp.MustCompile(`URL_KEYS = \[([^\]]+)\]`)
	m := re.FindStringSubmatch(js)
	if m == nil {
		t.Fatal("URL_KEYS 정의 부재")
	}
	keys := m[1]
	for _, want := range []string{"'theme'", "'window'", "'poll'"} {
		if !strings.Contains(keys, want) {
			t.Errorf("URL 동기화 키 부재 %s", want)
		}
	}
	if !strings.Contains(js, "window: 'days'") {
		t.Error("window→days URL 파라미터 매핑 부재")
	}
	if !strings.Contains(js, "history.replaceState") {
		t.Error("URL 갱신 history.replaceState 부재")
	}
	if !strings.Contains(js, "URLSearchParams(location.search)") {
		t.Error("URL 읽기 URLSearchParams 부재")
	}
	if !strings.Contains(js, "params.get('days')") {
		t.Error("?days= 읽기 부재 — 서버 파싱 지원으로 활성화")
	}
}

func TestSettingsJSWindowReload(t *testing.T) {
	js := settingsJSSource(t)
	if !strings.Contains(js, "flint:window") {
		t.Error("flint:window 이벤트 부재")
	}
	if !strings.Contains(js, "window.flint.refresh") {
		t.Error("창 변경 시 데이터 재조회 window.flint.refresh 부재")
	}
}

func TestSettingsJSThemeSwitch(t *testing.T) {
	js := settingsJSSource(t)
	for _, want := range []string{
		"window.flint.applyTheme",
		"'flint-theme'",
		"flint:theme",
		"document.documentElement.setAttribute('data-theme'",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("테마 전환 요소 부재 %q", want)
		}
	}
}

func TestSettingsJSGearBinding(t *testing.T) {
	js := settingsJSSource(t)
	if !strings.Contains(js, "'#gear-btn'") {
		t.Error("gear-btn 토글 바인딩 부재 — T2 톱니와 id로 연결")
	}
}

func TestSettingsJSNoNetwork(t *testing.T) {
	js := settingsJSSource(t)
	for _, banned := range []string{
		"fetch(", "XMLHttpRequest", "sendBeacon", "WebSocket", "EventSource", "serviceWorker", "navigator.sendBeacon",
	} {
		if strings.Contains(js, banned) {
			t.Errorf("네트워크 API 존재 %q — 설정 변경은 서버 요청을 만들지 않음", banned)
		}
	}
}

var settingsPanelInventedKeys = []string{"settings.copy_url"}

func TestSettingsPanelI18nCatalogCoverage(t *testing.T) {
	html := renderSettingsPanel(t)
	raw, err := os.ReadFile("web/i18n.json")
	if err != nil {
		t.Fatalf("web/i18n.json 읽기 실패: %v", err)
	}
	var catalog map[string]struct {
		Ko string `json:"ko"`
		En string `json:"en"`
	}
	if err := json.Unmarshal(raw, &catalog); err != nil {
		t.Fatalf("i18n.json 파싱 실패: %v", err)
	}
	re := regexp.MustCompile(`data-i18n="([^"]+)"`)
	for _, m := range re.FindAllStringSubmatch(html, -1) {
		key := m[1]
		if _, ok := catalog[key]; ok {
			continue
		}
		if !settingsPanelInventedKeysContains(key) {
			t.Errorf("카탈로그에 없는 키 %q — 발명 키 목록에도 없음", key)
		}
	}
}

func settingsPanelInventedKeysContains(key string) bool {
	for _, k := range settingsPanelInventedKeys {
		if k == key {
			return true
		}
	}
	return false
}

type settingsStubStore struct{ wire.Store }

func (settingsStubStore) Close() {}

func (settingsStubStore) Migrate(context.Context) error { return nil }

func (settingsStubStore) Ping(context.Context) error { return nil }

func (settingsStubStore) Query(context.Context, string, ...any) ([][]any, error) {
	return nil, nil
}

func (settingsStubStore) LogEntries(context.Context, wire.LogQuery) ([]wire.LogEntry, error) {
	return nil, nil
}

func (settingsStubStore) QueryAsOf(context.Context, wire.AsOfQuery) ([][]any, error) {
	return nil, nil
}

func (settingsStubStore) DiffRows(context.Context, string, string) ([]wire.KnowledgeDiffRow, error) {
	return nil, nil
}

func (settingsStubStore) DiffStat(context.Context, []string) ([]wire.TableDiffStat, error) {
	return nil, nil
}

func (settingsStubStore) DiffCommits(context.Context, string, string) ([]wire.DiffCommitSummary, error) {
	return nil, nil
}

func (settingsStubStore) OpenWorkState(context.Context, map[string]any) (int, string, error) {
	return 0, "", nil
}

func (settingsStubStore) LatestProjectForSession(context.Context, string) (int, error) {
	return 0, nil
}

func (settingsStubStore) ResolveWorkState(context.Context, int, int) error { return nil }

func (settingsStubStore) ListOpenWorkState(context.Context, int, int) []map[string]any { return nil }

func (settingsStubStore) StaleOpenWorkStates(context.Context, int) []map[string]any { return nil }

func (settingsStubStore) DailyRecallCounts(context.Context, string, int) ([]wire.DayCount, error) {
	return nil, nil
}

func settingsStoreFactory(context.Context) (wire.Store, error) { return settingsStubStore{}, nil }

func TestServeWindowDays(t *testing.T) {
	cases := []struct {
		raw  string
		base int
		want int
	}{
		{"", 14, 14},
		{"3", 14, 3},
		{"7", 30, 7},
		{"14", 7, 14},
		{"99", 14, 14},
		{"abc", 14, 14},
		{"0", 14, 14},
		{"-2", 14, 14},
		{"", 7, 7},
	}
	for _, c := range cases {
		target := "/"
		if c.raw != "" {
			target = "/?days=" + c.raw
		}
		r := httptest.NewRequest("GET", target, nil)
		if got := serveWindowDays(r, c.base); got != c.want {
			t.Errorf("serveWindowDays(days=%q, base=%d) = %d, want %d", c.raw, c.base, got, c.want)
		}
	}
}

func TestServeDaysQueryWindow(t *testing.T) {
	var gotDays []int
	fake := func(_ context.Context, _ wire.Store, days int) (ReportOutput, error) {
		gotDays = append(gotDays, days)
		return ReportOutput{Days: make([]ReportDay, days)}, nil
	}
	old := serveCollectReportFn
	serveCollectReportFn = fake
	t.Cleanup(func() { serveCollectReportFn = old })
	oldPage := collectReportFn
	collectReportFn = fake
	t.Cleanup(func() { collectReportFn = oldPage })

	s := &ServeServer{newStore: settingsStoreFactory, days: 14}
	oldHandshake := dbHandshakeFn
	dbHandshakeFn = func(context.Context, wire.Store) (db.EngineInfo, error) {
		return db.EngineInfo{Kind: "postgres", Version: "15.0"}, nil
	}
	t.Cleanup(func() { dbHandshakeFn = oldHandshake })
	oldCur, oldFetch, oldValid := CurrentVersionFn, FetchLatestVersionFn, ValidVersionFn
	CurrentVersionFn = func() string { return "0.0.0" }
	FetchLatestVersionFn = func() (string, error) { return "", nil }
	ValidVersionFn = func(string) bool { return false }
	t.Cleanup(func() {
		CurrentVersionFn, FetchLatestVersionFn, ValidVersionFn = oldCur, oldFetch, oldValid
	})
	h := s.Handler()

	decodeDays := func(t *testing.T, target string) int {
		t.Helper()
		gotDays = nil
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s 상태 = %d", target, rec.Code)
		}
		var payload struct {
			Days int `json:"days"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s JSON 디코딩 실패: %v", target, err)
		}
		return payload.Days
	}

	if d := decodeDays(t, "/api/diagnose.json"); d != 14 {
		t.Errorf("미지정 days = %d, want 14(생성자 값)", d)
	}
	if d := decodeDays(t, "/api/diagnose.json?days=3"); d != 3 {
		t.Errorf("days=3 → %d, want 3", d)
	}
	if d := decodeDays(t, "/api/diagnose.json?days=99"); d != 14 {
		t.Errorf("days=99 → %d, want 14(상한)", d)
	}
	if d := decodeDays(t, "/api/diagnose.json?days=abc"); d != 14 {
		t.Errorf("days=abc → %d, want 14(폴백)", d)
	}

	pageDays := func(t *testing.T, target string) int {
		t.Helper()
		gotDays = nil
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s 상태 = %d", target, rec.Code)
		}
		if len(gotDays) != 1 {
			t.Fatalf("%s 수집 호출 수 = %d, want 1", target, len(gotDays))
		}
		return gotDays[0]
	}
	if d := pageDays(t, "/"); d != 14 {
		t.Errorf("페이지 미지정 days = %d, want 14", d)
	}
	if d := pageDays(t, "/?days=3"); d != 3 {
		t.Errorf("페이지 days=3 → %d, want 3", d)
	}
}
