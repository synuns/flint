package dashboard

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/wire"
)

//go:embed serve_page.tmpl.html
var servePageTmpl string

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
	srcs := append([]string{servePageTmpl}, opsServeSlots()...)
	srcs = append(srcs, serveSlotSrcs...)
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

type serveTopbarData struct {
	EngineOK      bool
	EngineKind    string
	EngineVersion string
	Days          int
	Poll          int
	PollOn        bool
	DBs           []serveDBEntry
	GeneratedAt   string
}

func newTopbarData(engine db.EngineInfo, engineOK bool, dbs []serveDBEntry, days, poll int, generatedAt string) *serveTopbarData {
	return &serveTopbarData{
		EngineOK:      engineOK,
		EngineKind:    engine.Kind,
		EngineVersion: engine.Version,
		Days:          days,
		Poll:          poll,
		PollOn:        poll > 0,
		DBs:           dbs,
		GeneratedAt:   generatedAt,
	}
}

type servePageData struct {
	GeneratedAt string
	Days        int
	Poll        int
	PollOn      bool
	Engine      db.EngineInfo
	EngineOK    bool
	DBs         []serveDBEntry
	Topbar      *serveTopbarData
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
			serveGraphPage(w, r)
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
		rep, err := collectReport(r.Context(), st, days)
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
		tabs := buildTabsData(tabsCtx, st, rep)
		cancelTabs()
		heat := buildHeatBand(r.Context(), st)
		closeStore()
		generatedAt := timeNowUTC()
		data := servePageData{
			GeneratedAt: generatedAt,
			Days:        days,
			Poll:        poll,
			PollOn:      poll > 0,
			Engine:      engine,
			EngineOK:    herr == nil,
			DBs:         dbs,
			Topbar:      newTopbarData(engine, herr == nil, dbs, days, poll, generatedAt),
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

type loopStage struct {
	Metric    string
	Dot       string
	Name      string
	NameKey   string
	Sub       string
	SubKey    string
	Calls     int
	Detail    string
	DetailKey string
	Out       *loopTransition
}

type loopTransition struct {
	Metric    string
	Label     string
	RateKey   string
	Pct       int
	NA        bool
	Detail    string
	DetailKey string
}

type loopBandData struct {
	Days         int
	SessionsN    int
	HasData      bool
	MeteringWarn bool
	Stages       []loopStage
	ReinjectPct  int
	ReinjectNA   bool
}

func newLoopBandData(rep ReportOutput, days int) loopBandData {
	sumHot := 0
	sumWrite := 0
	for _, d := range rep.Days {
		sumHot += d.Hot
		sumWrite += d.Write
	}
	reads := rep.Effect.ReadEventsN
	approve := rep.Curation.ApproveDone
	reinjectN := sumHot * rep.Effect.RecallLedPct / 100

	stages := []loopStage{
		{Metric: "hot_injections", Dot: "chart-blue", Name: "주입", NameKey: "loop.stage.inject", Sub: "핫 헤드라인", SubKey: "loop.stage.inject.sub", Calls: sumHot, Detail: "세션 시작 시 주입된 핫 헤드라인 수(리포트 창 hot 합계)", DetailKey: "loop.stage.inject.detail"},
		{Metric: "read_events_n", Dot: "chart-green", Name: "회상", NameKey: "loop.stage.recall", Sub: "검색·조회", SubKey: "loop.stage.recall.sub", Calls: reads, Detail: "저장된 지식을 검색·조회한 read 이벤트 수", DetailKey: "loop.stage.recall.detail"},
		{Metric: "writes_n", Dot: "chart-amber", Name: "확장", NameKey: "loop.stage.expand", Sub: "새 지식 저장", SubKey: "loop.stage.expand.sub", Calls: sumWrite, Detail: "창 내 새로 저장한 쓰기 수(리포트 창 write 합계)", DetailKey: "loop.stage.expand.detail"},
		{Metric: "approve_done", Dot: "chart-gray", Name: "증류·승인", NameKey: "loop.stage.distill", Sub: "큐레이션 확정", SubKey: "loop.stage.distill.sub", Calls: approve, Detail: "pending 승인 완료 수(approve_done)", DetailKey: "loop.stage.distill.detail"},
		{Metric: "reinject_est", Dot: "accent", Name: "재주입", NameKey: "loop.stage.reinject", Sub: "다음 세션 시작 주입", SubKey: "loop.stage.reinject.sub", Calls: reinjectN, Detail: "주입 수에 회상 선행 비율(recall_led_pct)을 적용한 추정치", DetailKey: "loop.stage.reinject.detail"},
	}

	transitions := []loopTransition{
		{Metric: "hot_read_chain_pct", Label: "주입→회상", RateKey: "loop.rate.hot_read_chain_pct", Pct: rep.Effect.HotReadChainPct, NA: sumHot == 0, Detail: "주입된 핫 헤드라인이 회상으로 이어진 비율(hot_read_chain_pct)", DetailKey: "loop.trans.hotread.detail"},
		{Metric: "pair_pct", Label: "회상→쓰기", RateKey: "loop.rate.pair_pct", Pct: rep.Effect.PairPct, NA: reads == 0, Detail: "회상 후 30분 내 쓰기로 이어진 비율(pair_pct)", DetailKey: "loop.trans.pair.detail"},
		{Metric: "approve_write_pct", Label: "승인", RateKey: "loop.rate.approve", Pct: ops.PctOf(approve, sumWrite), NA: sumWrite == 0, Detail: "쓰기 대비 승인 완료 비율(approve_done / write 합성)", DetailKey: "loop.trans.approve.detail"},
		{Metric: "recall_led_pct", Label: "회상 선행", RateKey: "loop.rate.recall_led_pct", Pct: rep.Effect.RecallLedPct, NA: reads == 0, Detail: "회상이 쓰기에 앞선 세션 비율(recall_led_pct)", DetailKey: "loop.trans.recall.detail"},
	}
	for i := range stages {
		if i < len(transitions) {
			stages[i].Out = &transitions[i]
		}
	}

	meteringWarn := false
	for _, d := range rep.Diagnosis {
		if d.Signal == "metering_silent" {
			meteringWarn = true
			break
		}
	}

	return loopBandData{
		Days:         days,
		SessionsN:    reads,
		HasData:      sumHot > 0 || reads > 0 || sumWrite > 0,
		MeteringWarn: meteringWarn,
		Stages:       stages,
		ReinjectPct:  rep.Effect.RecallLedPct,
		ReinjectNA:   reads == 0,
	}
}

func sparkPaths(vals []int) (line, area string) {
	if len(vals) < 2 {
		return "", ""
	}
	const w, h = 20.0, 36.0
	min, max := vals[0], vals[0]
	for _, v := range vals {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	if max == min {
		max++
	}
	var b strings.Builder
	for i, v := range vals {
		x := w * float64(i) / float64(len(vals)-1)
		y := h - 2 - float64(v-min)/float64(max-min)*(h-4)
		if i == 0 {
			fmt.Fprintf(&b, "M%.1f %.1f", x, y)
		} else {
			fmt.Fprintf(&b, " L%.1f %.1f", x, y)
		}
	}
	line = b.String()
	area = line + fmt.Sprintf(" L%.1f %.1f L0 %.1f Z", w, h, h)
	return line, area
}

var timeNowUTC = func() string { return time.Now().Format("Jan 2") }

const (
	panelsPendingPreviewLimit = 3
	panelsChartHeight         = 75
)

type panelSpecs struct {
	ExactPct      string
	Top1Pct       string
	MRR           string
	Savings       string
	InjectionCost string
}

type panelBar struct{ Read, Hot, Brief int }

type panelLines struct{ Hit, Zero string }

type panelCause struct {
	Total      int
	OwnedPct   string
	UnownedPct string
	OwnedN     int
	UnownedN   int
}

type panelBudget struct{ Cur, Max, Pct int }

type panelBudgets struct{ Hot, Brief panelBudget }

type panelP95 struct {
	Read    string
	Brief   string
	ReadOK  bool
	BriefOK bool
}

func panelsHumanBytes(n int) string {
	switch {
	case n < 1024:
		return strconv.Itoa(n) + "B"
	case n < 1024*1024:
		kb := float64(n) / 1024
		if kb == math.Trunc(kb) {
			return strconv.Itoa(int(kb)) + "KB"
		}
		return strconv.FormatFloat(kb, 'f', 1, 64) + "KB"
	default:
		mb := float64(n) / 1024 / 1024
		if mb == math.Trunc(mb) {
			return strconv.Itoa(int(mb)) + "MB"
		}
		return strconv.FormatFloat(mb, 'f', 1, 64) + "MB"
	}
}

func panelsPctStr(f float64) string {
	return strconv.FormatFloat(f, 'f', 1, 64) + "%"
}

func panelsShortDate(s string) string {
	if len(s) >= 6 {
		return s[5:]
	}
	return s
}

var errPanelsBudget = errors.New("panels: budget override needs page-build store access")

func panelsBudgetKV(string, string) (string, error) { return "", errPanelsBudget }

func (d servePageData) PanelSpecs() panelSpecs {
	e := d.Report.Effect
	return panelSpecs{
		ExactPct:      strconv.Itoa(e.ExactPct) + "%",
		Top1Pct:       strconv.Itoa(e.Top1Pct) + "%",
		MRR:           strconv.FormatFloat(e.MRR, 'f', 3, 64),
		Savings:       panelsHumanBytes(e.Cost.SavingsLowerBoundBytes),
		InjectionCost: panelsHumanBytes(e.Cost.HitInjectionCostBytes),
	}
}

func (d servePageData) PanelAxis() []string {
	days := d.Report.Days
	if len(days) == 0 {
		return nil
	}
	mid := days[len(days)/2]
	return []string{
		panelsShortDate(days[0].Date),
		panelsShortDate(mid.Date),
		panelsShortDate(days[len(days)-1].Date),
	}
}

func panelsLinePath(vals []int) string {
	if len(vals) < 2 {
		return ""
	}
	maxV := 1
	for _, v := range vals {
		if v > maxV {
			maxV = v
		}
	}
	path := ""
	step := 400.0 / float64(len(vals)-1)
	for i, v := range vals {
		x := 10.0 + float64(i)*step
		y := 100.0 - float64(v)/float64(maxV)*85.0
		if i == 0 {
			path = "M" + strconv.FormatFloat(x, 'f', 1, 64) + " " + strconv.FormatFloat(y, 'f', 1, 64)
		} else {
			path += " L" + strconv.FormatFloat(x, 'f', 1, 64) + " " + strconv.FormatFloat(y, 'f', 1, 64)
		}
	}
	return path
}

func (d servePageData) PanelLines() panelLines {
	var hit, zero []int
	for _, day := range d.Report.Days {
		hit = append(hit, day.Read-day.ReadZero)
		zero = append(zero, day.ReadZero)
	}
	return panelLines{Hit: panelsLinePath(hit), Zero: panelsLinePath(zero)}
}

func (d servePageData) PanelBars() []panelBar {
	if len(d.Report.Days) == 0 {
		return nil
	}
	maxTotal := 0
	for _, day := range d.Report.Days {
		total := day.ReadBytes + day.HotBytes + day.BriefBytes
		if total > maxTotal {
			maxTotal = total
		}
	}
	if maxTotal == 0 {
		return nil
	}
	bars := make([]panelBar, 0, len(d.Report.Days))
	for _, day := range d.Report.Days {
		bars = append(bars, panelBar{
			Read:  day.ReadBytes * panelsChartHeight / maxTotal,
			Hot:   day.HotBytes * panelsChartHeight / maxTotal,
			Brief: day.BriefBytes * panelsChartHeight / maxTotal,
		})
	}
	return bars
}

func (d servePageData) PanelCause() panelCause {
	unowned := d.Report.Effect.ZeroHitUnownedPct
	owned := 100 - unowned
	total := 0
	for _, day := range d.Report.Days {
		total += day.ReadZero
	}
	ownedN := int(float64(total) * owned / 100)
	return panelCause{
		Total:      total,
		OwnedPct:   panelsPctStr(owned),
		UnownedPct: panelsPctStr(unowned),
		OwnedN:     ownedN,
		UnownedN:   total - ownedN,
	}
}

func (d servePageData) PanelBudgets() panelBudgets {
	curHot, curBrief := 0, 0
	for _, day := range d.Report.Days {
		curHot += day.Hot
		curBrief += day.Brief
	}
	hotMax := knowledge.HotBudget(panelsBudgetKV)
	briefMax := knowledge.BriefBudget(panelsBudgetKV)
	pct := func(cur, max int) int {
		if max <= 0 {
			return 0
		}
		if cur >= max {
			return 100
		}
		return cur * 100 / max
	}
	return panelBudgets{
		Hot:   panelBudget{Cur: curHot, Max: hotMax, Pct: pct(curHot, hotMax)},
		Brief: panelBudget{Cur: curBrief, Max: briefMax, Pct: pct(curBrief, briefMax)},
	}
}

func (d servePageData) PanelP95() panelP95 {
	e := d.Report.Effect
	readOK := e.Cost.Read.P95Bytes > 0
	briefOK := e.Cost.Brief.P95Bytes > 0
	read := "조회 —"
	if readOK {
		read = panelsHumanBytes(e.Cost.Read.P95Bytes)
	}
	brief := "프로젝트 요약 —"
	if briefOK {
		brief = panelsHumanBytes(e.Cost.Brief.P95Bytes)
	}
	return panelP95{Read: read, Brief: brief, ReadOK: readOK, BriefOK: briefOK}
}

func (d servePageData) PendingMore() int {
	n := len(d.Tabs.Pending.Items) - panelsPendingPreviewLimit
	if n < 0 {
		return 0
	}
	return n
}
