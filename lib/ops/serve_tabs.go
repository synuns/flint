package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

var diagSignalKeys = []string{
	"hot_budget_saturation",
	"hot_budget_slack",
	"hot_bytes_trend",
	"hit_cost_exceeds_savings",
	"zero_near_high",
	"dead_knowledge",
	"pending_backlog",
	"recall_led_below_goal",
	"metering_silent",
}

const (
	pendingExpireSoonDays = 2
	opsSuspectPreviewCap  = 3
	lineageDepthCap       = 64
	tabsSuspectLimit      = 50
)

type HealthSignalCard struct {
	Key     string
	Present bool
	Value   string
	Action  string
}

type HealthTab struct {
	AllNormal  bool
	AlertCount int
	Signals    []HealthSignalCard
}

type PendingItemCard struct {
	ID           int
	Verdict      string
	AgeDays      int
	Topic        string
	Why          string
	Origin       string
	ExpiringSoon bool
	Claim        string
	ClaimSet     bool
}

type PendingTab struct {
	Available bool
	Err       string
	Items     []PendingItemCard
}

type MaintainSuspect struct {
	Kind      string
	IDs       []int
	Topic     string
	Days      int
	NeverRead bool
}

type LineageNode struct {
	ID       int
	Depth    int
	Children []LineageNode
}

type MaintainTab struct {
	Available     bool
	Suspects      []MaintainSuspect
	Lines         []LineageNode
	CountConflict int
	CountDup      int
	CountStale    int
}

type TuningRow struct {
	Key      string
	Value    string
	Default  string
	Consumer string
	Override bool
}

type TuningTierCap struct {
	Channel   string
	Value     float64
	Default   float64
	ValueText string
	WidthPct  int
}

type TuningChange struct {
	Key       string
	OldValue  string
	NewValue  string
	Origin    string
	Trigger   string
	Rationale string
	TS        string
}

type TuningPrediction struct {
	Key       string
	Cur       string
	New       string
	Trigger   string
	Rationale string
}

type TuningTab struct {
	Available    bool
	Rows         []TuningRow
	TierCaps     []TuningTierCap
	Changes      []TuningChange
	Predictions  []TuningPrediction
	AutoMode     string
	LastShadowAt string
}

type OpsCheckChip struct {
	Name   string
	Status string
	Detail string
}

type OpsTab struct {
	Checks          []OpsCheckChip
	CountsOK        int
	CountsWarn      int
	CountsFail      int
	CountsSkip      int
	SuspectsPreview []MaintainSuspect
	SuspectsTotal   int
	HiddenCount     int
	EngineStats     []OpsStat
}

type OpsStat struct {
	Key   string
	Value string
}

var (
	opsStatMode      = regexp.MustCompile(`^(native|container)`)
	opsStatDBSize    = regexp.MustCompile(`database size (\d+[MG]B)`)
	opsStatBackupAge = regexp.MustCompile(`last backup (\d+h)`)
	opsStatDepth     = regexp.MustCompile(`depth (\d+)`)
	opsStatSchema    = regexp.MustCompile(`schema_version=(\S+)`)
)

func opsEngineStats(checks []OpsCheckChip) []OpsStat {
	byName := map[string]string{}
	for _, c := range checks {
		byName[c.Name] = c.Detail
	}
	extract := func(name string, re *regexp.Regexp) (string, bool) {
		m := re.FindStringSubmatch(byName[name])
		if m == nil {
			return "", false
		}
		return m[1], true
	}
	out := make([]OpsStat, 0, 5)
	if v, ok := extract("engine", opsStatMode); ok {
		out = append(out, OpsStat{Key: "mode", Value: v})
	}
	if v, ok := extract("db_size", opsStatDBSize); ok {
		out = append(out, OpsStat{Key: "db_size", Value: v})
	}
	if v, ok := extract("backup-age", opsStatBackupAge); ok {
		out = append(out, OpsStat{Key: "backup_age", Value: v})
	}
	if v, ok := extract(doltLogDepthName, opsStatDepth); ok {
		out = append(out, OpsStat{Key: "depth", Value: v})
	}
	if v, ok := extract("schema", opsStatSchema); ok {
		out = append(out, OpsStat{Key: "schema", Value: v})
	}
	return out
}

type TabsData struct {
	Health   HealthTab
	Pending  PendingTab
	Maintain MaintainTab
	Tuning   TuningTab
	Ops      OpsTab
}

func BuildTabsData(ctx context.Context, st wire.Store, rep ReportOutput) TabsData {
	suspects := tabsSuspects(ctx, st)
	preview, hidden := opsSuspectPreview(suspects)
	return TabsData{
		Health:   tabsHealth(rep),
		Pending:  tabsPending(ctx, st),
		Maintain: tabsMaintain(ctx, st, suspects),
		Tuning:   tabsTuning(ctx, st),
		Ops:      tabsOps(ctx, st, preview, hidden),
	}
}

func tabsHealth(rep ReportOutput) HealthTab {
	bySignal := map[string]DiagnosisItem{}
	for _, d := range rep.Diagnosis {
		d.Signal = render.Masked(d.Signal)
		d.Value = render.Masked(d.Value)
		d.Action = render.Masked(d.Action)
		bySignal[d.Signal] = d
	}
	tab := HealthTab{AllNormal: len(rep.Diagnosis) == 0, AlertCount: len(rep.Diagnosis)}
	for _, key := range diagSignalKeys {
		card := HealthSignalCard{Key: key}
		if d, ok := bySignal[key]; ok {
			card.Present, card.Value, card.Action = true, d.Value, d.Action
		}
		tab.Signals = append(tab.Signals, card)
	}
	return tab
}

type pendingJSONItem struct {
	ID      int    `json:"id"`
	Verdict string `json:"verdict"`
	AgeDays int    `json:"age_days"`
	Origin  string `json:"origin"`
	Topic   string `json:"topic"`
	Claim   string `json:"claim"`
	Why     string `json:"why"`
}

type pendingJSONDoc struct {
	Status string            `json:"status"`
	Items  []pendingJSONItem `json:"items"`
}

func tabsPending(ctx context.Context, st wire.Store) PendingTab {
	expireOverduePending(ctx, st)
	var buf bytes.Buffer
	if code := knowledge.RunPending(ctx, st, []string{"--json"}, strings.NewReader(""), &buf); code != 0 {
		return PendingTab{Err: "pending unavailable"}
	}
	var doc pendingJSONDoc
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		return PendingTab{Err: "pending unavailable"}
	}
	th := knowledge.WriteThresholds(ctx, st)
	tab := PendingTab{Available: true, Items: make([]PendingItemCard, 0, len(doc.Items))}
	for _, it := range doc.Items {
		expiring := it.Verdict != "expire" && th.PendingAgeDays > 0 &&
			it.AgeDays >= th.PendingAgeDays-pendingExpireSoonDays
		claimSet := it.Claim != "" && it.Claim != "event"
		tab.Items = append(tab.Items, PendingItemCard{
			ID: it.ID, Verdict: it.Verdict, AgeDays: it.AgeDays,
			Topic: it.Topic, Why: it.Why, Origin: it.Origin, ExpiringSoon: expiring,
			Claim: it.Claim, ClaimSet: claimSet,
		})
	}
	return tab
}

func tabsSuspects(ctx context.Context, st wire.Store) []MaintainSuspect {
	var out []MaintainSuspect
	if cs, ok := st.(ConflictStore); ok {
		th := store.DefaultThresholds()
		if loaded, err := wire.LoadThresholds(ctx, st); err == nil && loaded.ConflictDupThreshold > 0 {
			th = loaded
		}
		if groups, err := cs.ConflictGroups(ctx, tabsSuspectLimit); err == nil {
			for _, g := range groups {
				if !IsConflictGroup(g, th.ConflictDupThreshold) {
					continue
				}
				out = append(out, MaintainSuspect{Kind: "conflict", IDs: g.IDs, Topic: render.Text(g.Topic)})
			}
		}
	}
	if ds, ok := st.(interface {
		DupGroups(ctx context.Context, limit int) ([]db.DupGroup, error)
	}); ok {
		if groups, err := ds.DupGroups(ctx, tabsSuspectLimit); err == nil {
			for _, g := range groups {
				out = append(out, MaintainSuspect{Kind: "dup", IDs: g.IDs, Topic: render.Text(g.Topic)})
			}
		}
	}
	out = append(out, tabsStaleSuspects(ctx, st)...)
	return out
}

func tabsStaleSuspects(ctx context.Context, st wire.Store) []MaintainSuspect {
	th, err := wire.LoadThresholds(ctx, st)
	if err != nil || th.StaleDays <= 0 {
		th = store.DefaultThresholds()
	}
	cutoff := db.DaysCutoff(th.StaleDays, time.Now())
	rows, err := wire.QueryOnce(ctx, st, `
		SELECT id, topic, last_read_at, ingested_at, read_count
		FROM knowledge
		WHERE status = 'active' AND invalid_at IS NULL
		  AND ((last_read_at IS NOT NULL AND last_read_at < $1)
		   OR (read_count = 0 AND ingested_at < $1))
		ORDER BY COALESCE(last_read_at, ingested_at) ASC
		LIMIT $2`, []any{cutoff, tabsSuspectLimit})
	if err != nil {
		return nil
	}
	var out []MaintainSuspect
	for _, r := range rows {
		if len(r) < 5 {
			continue
		}
		id, ok := render.CellToInt(r[0])
		if !ok {
			continue
		}
		topic, _ := r[1].(string)
		readCount, _ := render.CellToInt(r[4])
		ref, okT := AnyToTimeFn(r[2])
		if !okT || ref.IsZero() {
			ref, okT = AnyToTimeFn(r[3])
		}
		if !okT || !ref.Before(cutoff) {
			continue
		}
		out = append(out, MaintainSuspect{
			Kind: "stale", IDs: []int{id}, Topic: render.Text(topic),
			NeverRead: readCount == 0, Days: int(time.Since(ref).Hours() / 24),
		})
	}
	return out
}

func tabsMaintain(ctx context.Context, st wire.Store, suspects []MaintainSuspect) MaintainTab {
	tab := MaintainTab{Available: true, Suspects: suspects, Lines: tabsLineage(ctx, st)}
	for _, s := range suspects {
		switch s.Kind {
		case "conflict":
			tab.CountConflict++
		case "dup":
			tab.CountDup++
		case "stale":
			tab.CountStale++
		}
	}
	return tab
}

func tabsLineage(ctx context.Context, st wire.Store) []LineageNode {
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT id, superseded_by FROM knowledge WHERE superseded_by IS NOT NULL ORDER BY id`, nil)
	if err != nil {
		return nil
	}
	children := map[int][]int{}
	isOld := map[int]bool{}
	for _, r := range rows {
		if len(r) < 2 {
			continue
		}
		id, ok1 := render.CellToInt(r[0])
		by, ok2 := render.CellToInt(r[1])
		if !ok1 || !ok2 || id == by {
			continue
		}
		children[by] = append(children[by], id)
		isOld[id] = true
	}
	seenRoot := map[int]bool{}
	var roots []int
	for _, r := range rows {
		if len(r) < 2 {
			continue
		}
		by, ok := render.CellToInt(r[1])
		if !ok || isOld[by] || seenRoot[by] {
			continue
		}
		seenRoot[by] = true
		roots = append(roots, by)
	}
	out := make([]LineageNode, 0, len(roots))
	for _, id := range roots {
		out = append(out, buildLineageNode(id, 0, children))
	}
	return out
}

func buildLineageNode(id, depth int, children map[int][]int) LineageNode {
	n := LineageNode{ID: id, Depth: depth}
	if depth >= lineageDepthCap {
		return n
	}
	for _, c := range children[id] {
		n.Children = append(n.Children, buildLineageNode(c, depth+1, children))
	}
	return n
}

func tabsTuning(ctx context.Context, st wire.Store) TuningTab {
	th, raw, err := TuningCurrent(ctx, st)
	if err != nil {
		return TuningTab{}
	}
	km := TuningKeyMap()
	rows := make([]TuningRow, 0, 32)
	for _, k := range tuningKeyList() {
		info := km[k]
		overridden := raw[k] != ""
		rows = append(rows, TuningRow{
			Key: k, Value: tuningEffectiveValue(info, th, overridden),
			Default: info.Default, Consumer: info.Consumer, Override: overridden,
		})
	}
	for _, mk := range TuningMetaKeys() {
		value, overridden := mk.Default, false
		if v, ok := raw[mk.Key]; ok {
			value, overridden = v, true
		}
		rows = append(rows, TuningRow{Key: mk.Key, Value: value, Default: mk.Default, Override: overridden})
	}
	autoMode := "off"
	if v := raw["auto_mode"]; v != "" {
		autoMode = v
	}
	return TuningTab{
		Available:    true,
		Rows:         rows,
		TierCaps:     tabsTierCaps(ctx, st),
		Changes:      tabsThresholdChanges(ctx, st),
		Predictions:  tabsTuningPredictions(ctx, st),
		AutoMode:     autoMode,
		LastShadowAt: tabsLastShadowAt(ctx, st),
	}
}

func tabsLastShadowAt(ctx context.Context, st wire.Store) string {
	rows, err := wire.QueryOnce(ctx, st, `SELECT key, value FROM meta WHERE key = 'last_shadow_at'`, nil)
	if err != nil {
		return ""
	}
	for _, r := range rows {
		if len(r) < 2 || fmt.Sprint(r[0]) != "last_shadow_at" {
			continue
		}
		if t, ok := AnyToTimeFn(r[1]); ok && !t.IsZero() {
			return t.Format("01-02 15:04")
		}
		return ""
	}
	return ""
}

func tabsTierCaps(ctx context.Context, st wire.Store) []TuningTierCap {
	rows, err := wire.QueryOnce(ctx, st, `SELECT key, value FROM meta WHERE key LIKE 'tier_cap_%'`, nil)
	if err != nil {
		return nil
	}
	pairs := make([][2]any, 0, len(rows))
	for _, r := range rows {
		if len(r) >= 2 {
			pairs = append(pairs, [2]any{r[0], r[1]})
		}
	}
	caps := store.ParseTierCaps(pairs)
	defaults := store.DefaultTierCaps()
	out := make([]TuningTierCap, 0, len(tierCapChannelOrder))
	for _, ch := range tierCapChannelOrder {
		v := caps[ch]
		pct := int(math.Round(v * 100))
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		out = append(out, TuningTierCap{
			Channel: ch, Value: v, Default: defaults[ch],
			ValueText: strconv.FormatFloat(v, 'f', -1, 64), WidthPct: pct,
		})
	}
	return out
}

var tierCapChannelOrder = []string{"manual", "hook", "import"}

func tabsThresholdChanges(ctx context.Context, st wire.Store) []TuningChange {
	rows, err := wire.QueryOnce(ctx, st, `
		SELECT ts, key, old_value, new_value,
		       COALESCE(origin, ''), COALESCE(trigger, ''), COALESCE(rationale, '')
		FROM threshold_snapshots
		ORDER BY ts DESC LIMIT 3`, nil)
	if err != nil {
		return nil
	}
	out := make([]TuningChange, 0, len(rows))
	for _, r := range rows {
		if len(r) < 7 {
			continue
		}
		ts := render.Text(fmt.Sprint(r[0]))
		if t, ok := AnyToTimeFn(r[0]); ok && !t.IsZero() {
			ts = t.Format("01-02 15:04")
		}
		out = append(out, TuningChange{
			TS: ts, Key: render.Text(fmt.Sprint(r[1])),
			OldValue: render.Text(fmt.Sprint(r[2])), NewValue: render.Text(fmt.Sprint(r[3])),
			Origin: render.Text(fmt.Sprint(r[4])), Trigger: render.Text(fmt.Sprint(r[5])),
			Rationale: render.Text(fmt.Sprint(r[6])),
		})
	}
	return out
}

func tabsTuningPredictions(ctx context.Context, st wire.Store) []TuningPrediction {
	rows, err := wire.QueryOnce(ctx, st, `
		SELECT key, cur, new, COALESCE(rationale, ''), COALESCE(trigger, '')
		FROM tuning_predictions
		ORDER BY ts DESC LIMIT 2`, nil)
	if err != nil {
		return nil
	}
	out := make([]TuningPrediction, 0, len(rows))
	for _, r := range rows {
		if len(r) < 5 {
			continue
		}
		out = append(out, TuningPrediction{
			Key: render.Text(fmt.Sprint(r[0])), Cur: render.Text(fmt.Sprint(r[1])),
			New: render.Text(fmt.Sprint(r[2])), Rationale: render.Text(fmt.Sprint(r[3])),
			Trigger: render.Text(fmt.Sprint(r[4])),
		})
	}
	return out
}

func opsSuspectPreview(suspects []MaintainSuspect) ([]MaintainSuspect, int) {
	if len(suspects) <= opsSuspectPreviewCap {
		return suspects, 0
	}
	return suspects[:opsSuspectPreviewCap], len(suspects) - opsSuspectPreviewCap
}

func tabsOps(ctx context.Context, st wire.Store, preview []MaintainSuspect, hidden int) OpsTab {
	tab := OpsTab{SuspectsPreview: preview, SuspectsTotal: len(preview) + hidden, HiddenCount: hidden}
	th := doctorThresholds(ctx, st)
	for _, spec := range doctorChecks() {
		c := runCheckSpec(ctx, st, th, spec)
		switch c.Status {
		case "ok":
			tab.CountsOK++
		case "warn":
			tab.CountsWarn++
		case "fail":
			tab.CountsFail++
		default:
			tab.CountsSkip++
		}
		tab.Checks = append(tab.Checks, OpsCheckChip{Name: c.Name, Status: c.Status, Detail: c.Detail})
	}
	tab.EngineStats = opsEngineStats(tab.Checks)
	return tab
}
