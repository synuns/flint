package ops

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/wire"
)

//go:embed serve_page.tmpl.html
var servePageTmpl string

//go:embed serve_settings.tmpl.html
var serveSettingsTmpl string

var collectReportFn = CollectReport

var dbHandshakeFn = serveHandshake

type serveDBEntry struct {
	Name    string
	Current bool
}

var serveDBListFn = serveDBList

func serveDBList(ctx context.Context, st wire.Store) []serveDBEntry {
	current := ""
	if rows, err := st.Query(ctx, `SELECT current_database()`); err == nil &&
		len(rows) > 0 && len(rows[0]) > 0 && rows[0][0] != nil {
		current = strings.TrimSpace(fmt.Sprint(rows[0][0]))
	}
	rows, err := st.Query(ctx, `SELECT datname FROM pg_database`)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(rows))
	for _, r := range rows {
		if len(r) == 0 || r[0] == nil {
			continue
		}
		name := strings.TrimSpace(fmt.Sprint(r[0]))
		if name == "" || name == "template0" || name == "template1" {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	list := make([]serveDBEntry, 0, len(names))
	for _, name := range names {
		list = append(list, serveDBEntry{Name: name, Current: name == current})
	}
	return list
}

const serveTabsBudget = 800 * time.Millisecond

var serveVersionRe = regexp.MustCompile(`(\d+\.\d+(?:\.\d+)?)`)

func serveHandshake(ctx context.Context, st wire.Store) (db.EngineInfo, error) {
	rows, err := st.Query(ctx, `SELECT version()`)
	if err != nil {
		return db.EngineInfo{}, err
	}
	if len(rows) == 0 || len(rows[0]) == 0 || rows[0][0] == nil {
		return db.EngineInfo{}, errors.New("handshake: empty version() result")
	}
	raw := strings.TrimSpace(fmt.Sprint(rows[0][0]))
	info := db.EngineInfo{Version: raw}
	if m := serveVersionRe.FindStringSubmatch(raw); m != nil {
		info.Version = m[1]
	}
	if _, derr := st.Query(ctx, `SELECT 1 FROM `+db.DoltLogTable+` LIMIT 1`); derr == nil {
		info.Kind = "doltgres"
	} else if strings.Contains(strings.ToLower(raw), "postgresql") {
		info.Kind = "postgres"
	}
	return info, nil
}

var (
	serveTmplMu   sync.Mutex
	serveTmpl     *template.Template
	serveTmplErr  error
	serveSlotSrcs []string
)

func RegisterServeSlot(src string) {
	serveTmplMu.Lock()
	defer serveTmplMu.Unlock()
	serveSlotSrcs = append(serveSlotSrcs, src)
	serveTmpl, serveTmplErr = buildServeTemplate()
}

func servePageTemplate() (*template.Template, error) {
	serveTmplMu.Lock()
	defer serveTmplMu.Unlock()
	if serveTmpl == nil {
		serveTmpl, serveTmplErr = buildServeTemplate()
	}
	return serveTmpl, serveTmplErr
}

func buildServeTemplate() (*template.Template, error) {
	t := template.New("serve_page")
	srcs := append([]string{servePageTmpl, serveLoopTmpl, serveTabsTmpl, serveSettingsTmpl}, serveSlotSrcs...)
	for _, src := range srcs {
		if _, err := t.Parse(src); err != nil {
			return nil, err
		}
	}
	return t, nil
}

type serveRow struct {
	Label string
	Value string
}

type serveArea struct {
	ID    string
	Title string
	Rows  []serveRow
}

type serveStatCard struct {
	Key       string
	Value     string
	Unit      string
	Def       string
	Spark     string
	SparkFill string
	Delta     string
	DeltaTone string
	Note      string
	Alert     bool
}

type serveBanner struct {
	Title string
	Sub   string
	Link  string
}

func serveBannerData(rep ReportOutput) serveBanner {
	if len(rep.Diagnosis) == 0 {
		return serveBanner{}
	}
	parts := make([]string, 0, len(rep.Diagnosis))
	for _, d := range rep.Diagnosis {
		parts = append(parts, fmt.Sprintf("%s (%s)", d.Value, d.Signal))
	}
	return serveBanner{
		Title: fmt.Sprintf("건강 신호 %d건 — 확인 필요", len(rep.Diagnosis)),
		Sub:   strings.Join(parts, " · ") + " — 각 신호의 권고 조치는 행 클릭",
		Link:  fmt.Sprintf("%d건 처리하기 →", len(rep.Diagnosis)),
	}
}

type serveCharts struct {
	Dates      []string `json:"dates"`
	Reads      []int    `json:"reads"`
	Zeros      []int    `json:"zeros"`
	ReadBytes  []int    `json:"read_bytes"`
	HotBytes   []int    `json:"hot_bytes"`
	BriefBytes []int    `json:"brief_bytes"`
}

type servePageData struct {
	GeneratedAt string
	Days        int
	Poll        int
	PollOn      bool
	Engine      db.EngineInfo
	EngineOK    bool
	DBs         []serveDBEntry
	Headline    string
	Banner      serveBanner
	Stats       []serveStatCard
	Charts      template.JS
	Report      ReportOutput
	LoopBand    loopBandData
	Tabs        TabsData
	Heat        *HeatBandData
}

func serveAreas(rep ReportOutput) []serveArea {
	return []serveArea{
		{ID: "knowledge-hygiene", Title: "Knowledge hygiene", Rows: []serveRow{
			{"pending", strconv.Itoa(rep.Counts.Pending)},
			{"active", strconv.Itoa(rep.Counts.Active)},
			{"invalidated", strconv.Itoa(rep.Counts.Invalidated)},
			{"stale 90d", strconv.Itoa(rep.Stale.Days90)},
			{"never read", strconv.Itoa(rep.Stale.NeverRead)},
			{"dup pct", strconv.Itoa(rep.DupPct) + "%"},
			{"zero-hit unowned pct", strconv.FormatFloat(rep.Effect.ZeroHitUnownedPct, 'f', 1, 64) + "%"},
		}},
		{ID: "recall-quality", Title: "Recall quality", Rows: []serveRow{
			{"zero-hit pct", strconv.Itoa(rep.ZeroPct) + "%"},
			{"zero-near pct", strconv.Itoa(rep.ZeroNearPct) + "%"},
			{"hit pct", strconv.Itoa(rep.Effect.HitPct) + "%"},
			{"read events", strconv.Itoa(rep.Effect.ReadEventsN)},
			{"profile hint", rep.Effect.ProfileHint},
		}},
		{ID: "token-economy", Title: "Token economy", Rows: []serveRow{
			{"reuse pct", strconv.Itoa(rep.Effect.ReusePct) + "%"},
			{"read-write pair pct", strconv.Itoa(rep.Effect.PairPct) + "%"},
			{"dup prevented", strconv.Itoa(rep.Effect.DupPrevented)},
		}},
		{ID: "auto-tuning", Title: "Auto-tuning", Rows: []serveRow{
			{"approve done", strconv.Itoa(rep.Curation.ApproveDone)},
			{"maintain supersede", strconv.Itoa(rep.Curation.MaintainSupersede)},
			{"import added", strconv.Itoa(rep.Curation.ImportAdded)},
			{"import skipped", strconv.Itoa(rep.Curation.ImportSkipped)},
		}},
		{ID: "engine-ops", Title: "Engine ops", Rows: []serveRow{
			{"fallback pct", strconv.Itoa(rep.FallbackPct) + "%"},
			{"diagnoses", strconv.Itoa(len(rep.Diagnosis))},
		}},
	}
}

func serveStats(rep ReportOutput, days int, tabs TabsData) []serveStatCard {
	sig := make(map[string]bool, len(rep.Diagnosis))
	for _, d := range rep.Diagnosis {
		sig[d.Signal] = true
	}
	maxAge, expiringSoon := 0, 0
	for _, it := range tabs.Pending.Items {
		if it.AgeDays > maxAge {
			maxAge = it.AgeDays
		}
		if it.ExpiringSoon {
			expiringSoon++
		}
	}
	sparkVals := make([]int, 0, len(rep.Days))
	for _, d := range rep.Days {
		sparkVals = append(sparkVals, d.Read)
	}
	spark, sparkFill := sparkPaths(sparkVals)
	savings := "—"
	if rep.Effect.Cost.SavingsLowerBoundBytes > 0 {
		savings = fmt.Sprintf("절약 ≈ %.1fKB", float64(rep.Effect.Cost.SavingsLowerBoundBytes)/1024)
	}
	return []serveStatCard{
		{Key: "hero.stat.active", Value: strconv.Itoa(rep.Counts.Active), Unit: "건", Def: "Active knowledge",
			Note: fmt.Sprintf("90일 미접근 %d건 · 무독 %d건", rep.Stale.Days90, rep.Stale.NeverRead), Alert: sig["dead_knowledge"]},
		{Key: "hero.stat.hit_pct", Value: strconv.Itoa(rep.Effect.HitPct), Unit: fmt.Sprintf("%% · %d일", days), Def: "Recall hit rate",
			Spark: spark, SparkFill: sparkFill, Note: fmt.Sprintf("빈 검색 %d%%", rep.ZeroPct), Alert: sig["recall_led_below_goal"]},
		{Key: "hero.stat.dup_prevented", Value: strconv.Itoa(rep.Effect.DupPrevented), Unit: fmt.Sprintf("회 · %d일", days), Def: "Duplicates prevented",
			Note: savings},
		{Key: "hero.stat.pending", Value: strconv.Itoa(rep.Counts.Pending), Unit: "건", Def: "Pending approvals",
			Delta: fmt.Sprintf("최고령 +%dd", maxAge), DeltaTone: "warn", Note: fmt.Sprintf("만료 임박 %d건", expiringSoon), Alert: sig["pending_backlog"]},
	}
}

func serveChartsData(rep ReportOutput) serveCharts {
	c := serveCharts{
		Dates:      make([]string, 0, len(rep.Days)),
		Reads:      make([]int, 0, len(rep.Days)),
		Zeros:      make([]int, 0, len(rep.Days)),
		ReadBytes:  make([]int, 0, len(rep.Days)),
		HotBytes:   make([]int, 0, len(rep.Days)),
		BriefBytes: make([]int, 0, len(rep.Days)),
	}
	for _, d := range rep.Days {
		c.Dates = append(c.Dates, d.Date)
		c.Reads = append(c.Reads, d.Read)
		c.Zeros = append(c.Zeros, d.ReadZero)
		c.ReadBytes = append(c.ReadBytes, d.ReadBytes)
		c.HotBytes = append(c.HotBytes, d.HotBytes)
		c.BriefBytes = append(c.BriefBytes, d.BriefBytes)
	}
	return c
}

func servePollSeconds(r *http.Request) int {
	raw := r.URL.Query().Get("poll")
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0
	}
	if n > 3600 {
		return 3600
	}
	return n
}

func HTMLHandler(newStore func(context.Context) (wire.Store, error), days int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/graph":
			serveGraphHandler(w, r)
			return
		case "/":
		default:
			http.NotFound(w, r)
			return
		}
		st, err := newStore(r.Context())
		if err != nil {
			http.Error(w, wire.ErrLine(err), http.StatusBadGateway)
			return
		}
		storeClosed := false
		closeStore := func() {
			if !storeClosed {
				storeClosed = true
				st.Close()
			}
		}
		defer closeStore()
		rep, err := collectReportFn(r.Context(), st, days)
		if err != nil {
			http.Error(w, wire.ErrLine(err), http.StatusInternalServerError)
			return
		}
		tmpl, terr := servePageTemplate()
		if terr != nil {
			http.Error(w, wire.ErrLine(terr), http.StatusInternalServerError)
			return
		}
		engine, herr := dbHandshakeFn(r.Context(), st)
		dbs := serveDBListFn(r.Context(), st)
		charts, _ := json.Marshal(serveChartsData(rep))
		poll := servePollSeconds(r)
		tabsCtx, cancelTabs := context.WithTimeout(r.Context(), serveTabsBudget)
		tabs := BuildTabsData(tabsCtx, st, rep)
		cancelTabs()
		heat := buildHeatBand(r.Context(), st)
		closeStore()
		data := servePageData{
			GeneratedAt: timeNowUTC(),
			Days:        days,
			Poll:        poll,
			PollOn:      poll > 0,
			Engine:      engine,
			EngineOK:    herr == nil,
			DBs:         dbs,
			Headline:    knowledge.HotHeadline("", rep.Counts.Active, rep.Counts.Pending, 0, nil),
			Banner:      serveBannerData(rep),
			Stats:       serveStats(rep, days, tabs),
			Charts:      template.JS(charts),
			Report:      rep,
			LoopBand:    newLoopBandData(rep, days),
			Tabs:        tabs,
			Heat:        heat,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			return
		}
	})
}
