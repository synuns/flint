package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/synuns/flint/lib/backup"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

var QuoteJSONFn func(s string) string

type TuningKeyInfo struct {
	Key      string
	Default  string
	Consumer string
	Get      func(store.Thresholds) string
}

func TuningKeys() []TuningKeyInfo {
	metas := wire.ThresholdMetas()
	out := make([]TuningKeyInfo, 0, len(metas))
	for _, m := range metas {
		out = append(out, TuningKeyInfo{
			Key:      m.Key,
			Default:  thresholdFormatValue(m.Default),
			Consumer: m.Desc,
			Get:      thresholdFieldGet(m.Field),
		})
	}
	return out
}

func thresholdFormatValue(v any) string {
	switch x := v.(type) {
	case int:
		return strconv.Itoa(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		return x
	}
	return ""
}

func thresholdFieldGet(field string) func(store.Thresholds) string {
	return func(t store.Thresholds) string {
		fv := reflect.Indirect(reflect.ValueOf(t)).FieldByName(field)
		if !fv.IsValid() {
			return ""
		}
		return thresholdFormatValue(fv.Interface())
	}
}

type TuningMetaKey struct {
	Key      string
	Default  string
	Validate func(val string) error
}

func TuningMetaKeys() []TuningMetaKey {
	intPositive := func(key string) func(string) error {
		return func(v string) error {
			if n, err := strconv.Atoi(v); err != nil || n <= 0 {
				return fmt.Errorf("%s: must be a positive integer", key)
			}
			return nil
		}
	}
	return []TuningMetaKey{
		{Key: "hot_budget", Default: strconv.Itoa(knowledge.DefaultHotBudget), Validate: intPositive("hot_budget")},
		{Key: "backup_keep", Default: strconv.Itoa(backup.DefaultBackupKeep), Validate: intPositive("backup_keep")},
		{Key: "backup_interval_h", Default: strconv.Itoa(backup.DefaultBackupIntervalH), Validate: intPositive("backup_interval_h")},
		{Key: "exposure_profile", Default: "normal", Validate: func(v string) error {
			if v != "normal" && v != "minimal" {
				return fmt.Errorf("exposure_profile: must be normal|minimal")
			}
			return nil
		}},

		{Key: "vocab_tags", Default: "", Validate: vocabListValidator("vocab_tags")},
		{Key: "vocab_domains", Default: "", Validate: vocabListValidator("vocab_domains")},

		{Key: "backup_encrypt", Default: "false", Validate: func(v string) error {
			if v != "true" && v != "false" {
				return fmt.Errorf("backup_encrypt: must be true|false")
			}
			return nil
		}},

		{Key: "auto_mode", Default: "off", Validate: func(v string) error {
			if v != "off" && v != "shadow" {
				return fmt.Errorf("auto_mode: must be off|shadow")
			}
			return nil
		}},
	}
}

func vocabListValidator(key string) func(string) error {
	return func(v string) error {
		if strings.TrimSpace(v) == "" {
			return nil
		}
		for _, part := range strings.Split(v, ",") {
			if strings.TrimSpace(part) == "" {
				return fmt.Errorf("%s: empty items are not allowed (comma list)", key)
			}
		}
		return nil
	}
}

func TuningKeyMap() map[string]TuningKeyInfo {
	out := make(map[string]TuningKeyInfo, len(wire.ThresholdsKeys())+len(TuningMetaKeys()))
	for _, k := range TuningKeys() {
		out[k.Key] = k
	}
	return out
}

func TuningKeyAll() []string {
	all := append([]string{}, wire.ThresholdsKeys()...)
	for _, mk := range TuningMetaKeys() {
		all = append(all, mk.Key)
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(all))
	for _, k := range all {
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func tuningKeyList() []string {
	out := make([]string, 0, 22)
	for _, k := range TuningKeys() {
		out = append(out, k.Key)
	}
	sort.Strings(out)
	return out
}

func RunTuning(ctx context.Context, st wire.Store, args []string, stdin io.Reader, stdout io.Writer) int {
	if err := st.Ping(ctx); err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	cmd := "list"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "list":
		return TuningList(ctx, st, stdout)
	case "get":
		if len(args) != 2 {
			return tuningUsage(stdout, "get <key>")
		}
		return tuningGet(ctx, st, args[1], stdout)
	case "set":
		if len(args) != 3 {
			return tuningUsage(stdout, "set <key> <value>")
		}
		return tuningSet(ctx, st, args[1], args[2], stdout)
	case "reset":
		if len(args) == 2 && args[1] == "--all" {
			return TuningResetAll(ctx, st, stdout)
		}
		if len(args) != 2 {
			return tuningUsage(stdout, "reset <key> | reset --all")
		}
		return tuningReset(ctx, st, args[1], stdout)
	case "auto":
		if len(args) != 2 {
			return tuningUsage(stdout, "auto off|shadow")
		}
		return tuningAuto(ctx, st, args[1], stdout)
	case "what-if":
		if len(args) != 3 {
			return tuningUsage(stdout, "what-if <key> <value>")
		}
		return tuningWhatIf(ctx, st, args[1], args[2], stdout)
	case "status":
		if len(args) != 1 {
			return tuningUsage(stdout, "status")
		}
		return TuningStatus(ctx, st, stdout)
	}
	return tuningUsage(stdout, "list | get <key> | set <key> <value> | reset <key> | reset --all | auto off|shadow | what-if <key> <value> | status")
}

func tuningAuto(ctx context.Context, st wire.Store, mode string, stdout io.Writer) int {
	for _, mk := range TuningMetaKeys() {
		if mk.Key != "auto_mode" {
			continue
		}
		if err := mk.Validate(mode); err != nil {
			fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "auto_mode", Expect: "off|shadow"}))
			return 3
		}
		return tuningMetaUpsert(ctx, st, "auto_mode", mode, stdout)
	}

	fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "auto_mode", Expect: "off|shadow"}))
	return 3
}

func TuningAutoKeyGate(stdout io.Writer, key string) int {
	if wire.ThresholdAutoGrade(key) != "" {
		return 0
	}
	fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{
		Field:  key,
		Expect: "not an auto-tuning key — whitelist: " + strings.Join(autoWhitelistKeys(), ", "),
	}))
	return 3
}

func autoWhitelistKeys() []string {
	w := wire.ThresholdAutoWhitelist()
	out := make([]string, 0, len(w))
	for k := range w {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func tuningUsage(stdout io.Writer, usage string) int {
	fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "tuning", Expect: usage}))
	return 3
}

func TuningCurrent(ctx context.Context, st wire.Store) (store.Thresholds, map[string]string, error) {

	raw := map[string]string{}
	all := TuningKeyAll()
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT key, value FROM meta WHERE key IN ('`+strings.Join(all, "','")+`')`, nil)
	if err != nil {
		return store.Thresholds{}, raw, err
	}
	kv := make([][2]any, 0, len(rows))
	for _, r := range rows {
		if len(r) == 2 {
			k := fmt.Sprint(r[0])

			raw[k] = render.Text(fmt.Sprint(r[1]))
			kv = append(kv, [2]any{r[0], r[1]})
		}
	}
	th, perr := store.ParseThresholds(kv)
	if perr != nil {
		return th, raw, perr
	}
	th = wire.ApplyThresholdsFallback(th)
	return th, raw, nil
}

func tuningEffectiveValue(info TuningKeyInfo, th store.Thresholds, overridden bool) string {
	if overridden {
		return info.Get(th)
	}
	return info.Default
}

func TuningList(ctx context.Context, st wire.Store, stdout io.Writer) int {
	th, raw, err := TuningCurrent(ctx, st)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	km := TuningKeyMap()
	type row struct {
		Key      string `json:"key"`
		Value    string `json:"value"`
		Default  string `json:"default"`
		Consumer string `json:"consumer,omitempty"`
		Override bool   `json:"override"`
	}
	out := make([]row, 0, 22)
	for _, k := range tuningKeyList() {
		info := km[k]
		overridden := raw[k] != ""
		out = append(out, row{Key: k, Value: tuningEffectiveValue(info, th, overridden), Default: info.Default, Consumer: info.Consumer, Override: overridden})
	}

	for _, mk := range TuningMetaKeys() {
		value, overridden := mk.Default, false
		if v, ok := raw[mk.Key]; ok {
			value, overridden = v, true
		}
		out = append(out, row{Key: mk.Key, Value: value, Default: mk.Default, Override: overridden})
	}
	b, err := json.Marshal(map[string]any{"keys": out})
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return 1
	}
	fmt.Fprintln(stdout, string(b))
	return 0
}

func tuningGet(ctx context.Context, st wire.Store, key string, stdout io.Writer) int {

	for _, mk := range TuningMetaKeys() {
		if mk.Key == key {
			th, raw, err := TuningCurrent(ctx, st)
			_ = th
			if err != nil {
				fmt.Fprintln(stdout, wire.ErrLine(err))
				return store.MapExit(err)
			}
			value, overridden := mk.Default, false
			if v, ok := raw[mk.Key]; ok {
				value, overridden = v, true
			}
			b, _ := json.Marshal(map[string]any{
				"key": key, "value": value, "default": mk.Default, "override": overridden,
			})
			fmt.Fprintln(stdout, string(b))
			return 0
		}
	}
	info, ok := TuningKeyMap()[key]
	if !ok {
		return tuningUnknownKey(stdout, key)
	}
	th, raw, err := TuningCurrent(ctx, st)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	overridden := raw[key] != ""
	b, _ := json.Marshal(map[string]any{
		"key": key, "value": tuningEffectiveValue(info, th, overridden), "default": info.Default, "override": overridden,
	})
	fmt.Fprintln(stdout, string(b))
	return 0
}

func tuningSet(ctx context.Context, st wire.Store, key, val string, stdout io.Writer) int {

	for _, mk := range TuningMetaKeys() {
		if mk.Key == key {
			if err := mk.Validate(val); err != nil {
				fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: key, Expect: err.Error()}))
				return 3
			}
			return tuningMetaUpsert(ctx, st, key, val, stdout)
		}
	}
	info, ok := TuningKeyMap()[key]
	if !ok {
		return tuningUnknownKey(stdout, key)
	}

	if !tuningValueAccepted(info, val) {
		fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{
			Field:  key,
			Expect: "a valid value (default " + info.Default + ", see TUNING §2)",
		}))
		return 3
	}

	if val == "0" && zeroMeansUnset(key) {
		fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{
			Field:  key,
			Expect: "0 is not allowed (means unset) — use reset to restore defaults",
		}))
		return 3
	}
	if err := wire.SetMetaKV(ctx, st, key, val); err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	fmt.Fprintln(stdout, `{"status":"set","key":`+QuoteJSONFn(key)+`,"value":`+QuoteJSONFn(val)+"}")
	return 0
}

type metaDeleteStore interface {
	MetaDelete(ctx context.Context, keys []string) (int64, error)
}

func tuningReset(ctx context.Context, st wire.Store, key string, stdout io.Writer) int {
	_, inTh := TuningKeyMap()[key]
	inMeta := false
	for _, mk := range TuningMetaKeys() {
		if mk.Key == key {
			inMeta = true
		}
	}
	if !inTh && !inMeta {
		return tuningUnknownKey(stdout, key)
	}

	md, ok := st.(metaDeleteStore)
	if !ok {
		fmt.Fprintln(stdout, `{"error":"tuning reset: unsupported store"}`)
		return 1
	}
	if _, err := md.MetaDelete(ctx, []string{key}); err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	fmt.Fprintln(stdout, `{"status":"reset","key":`+QuoteJSONFn(key)+"}")
	return 0
}

func tuningUnknownKey(stdout io.Writer, key string) int {
	fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "tuning", Expect: "known keys: " + strings.Join(tuningKeyList()[:5], ", ") + ", …"}))
	return 3
}

func zeroMeansUnset(key string) bool {
	if m, ok := store.ThresholdMetaByKey(key); ok {
		return !m.Seed
	}
	return true
}

func TuningKeyKnown(k string) bool {
	for _, key := range TuningKeyAll() {
		if key == k {
			return true
		}
	}
	return false
}

func tuningMetaUpsert(ctx context.Context, st wire.Store, key, val string, stdout io.Writer) int {
	if err := wire.SetMetaKV(ctx, st, key, val); err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	fmt.Fprintln(stdout, `{"status":"set","key":`+QuoteJSONFn(key)+`,"value":`+QuoteJSONFn(val)+"}")
	return 0
}

func TuningResetAll(ctx context.Context, st wire.Store, stdout io.Writer) int {
	all := TuningKeyAll()
	md, ok := st.(metaDeleteStore)
	if !ok {
		fmt.Fprintln(stdout, `{"error":"tuning reset: unsupported store"}`)
		return 1
	}
	if _, err := md.MetaDelete(ctx, all); err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	fmt.Fprintln(stdout, `{"status":"reset-all","keys":`+strconv.Itoa(len(all))+"}")
	return 0
}

func tuningValueAccepted(info TuningKeyInfo, val string) bool {
	cand, err := store.ParseThresholds([][2]any{{info.Key, val}})
	reflected := err == nil && info.Get(cand) == val
	if !reflected && err == nil {
		if got, perr := strconv.ParseFloat(info.Get(cand), 64); perr == nil {
			if want, werr := strconv.ParseFloat(strings.TrimSpace(val), 64); werr == nil {
				reflected = got == want
			}
		}
	}
	return reflected
}

func autoRuleForKey(key string) (AutoRule, bool) {
	for _, r := range AutoRules() {
		if r.Key == key {
			return r, true
		}
	}
	return AutoRule{}, false
}

func tuningCellInt(v any) int {
	if f, ok := tuningCellFloat(v); ok {
		return int(f)
	}
	return 0
}

func tuningCellFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	}
	return 0, false
}

func percentileNearestRank(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(n))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	return sorted[idx]
}

func tuningWhatIf(ctx context.Context, st wire.Store, key, val string, stdout io.Writer) int {
	if code := TuningAutoKeyGate(stdout, key); code != 0 {
		return code
	}
	info, ok := TuningKeyMap()[key]
	if !ok {
		return tuningUnknownKey(stdout, key)
	}
	if !tuningValueAccepted(info, val) || (val == "0" && zeroMeansUnset(key)) {
		fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{
			Field:  key,
			Expect: "a valid value (default " + info.Default + ", see TUNING §2)",
		}))
		return 3
	}
	rule, ok := autoRuleForKey(key)
	if !ok {

		fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{
			Field:  key,
			Expect: "no auto rule registered for this key (registry drift — see docs/TUNING.md)",
		}))
		return 3
	}
	bound, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
	if err != nil {
		return tuningUsage(stdout, "what-if <key> <value>")
	}

	rows, err := wire.QueryOnce(ctx, st, AutoVerdictQuery(rule), []any{bound})
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	if len(rows) != 1 || len(rows[0]) != 3 {
		fmt.Fprintln(stdout, wire.ErrLine(fmt.Errorf("what-if: unexpected aggregate row")))
		return 1
	}
	sampleN := tuningCellInt(rows[0][0])
	zeroN := tuningCellInt(rows[0][1])
	reclassN := tuningCellInt(rows[0][2])

	drows, err := wire.QueryOnce(ctx, st, fmt.Sprintf(
		`SELECT near_score FROM read_events WHERE zero AND ts >= now() - interval '%d days' ORDER BY near_score`,
		rule.ObsWindowD), nil)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	scores := make([]float64, 0, len(drows))
	for _, r := range drows {
		if len(r) == 1 {

			if s, ok := tuningCellFloat(r[0]); ok && !math.IsNaN(s) && !math.IsInf(s, 0) && s >= 0 && s <= 1 {
				scores = append(scores, s)
			}
		}
	}
	b, err := json.Marshal(map[string]any{
		"key": key, "value": val, "auto": wire.ThresholdAutoGrade(key),
		"sample_n": sampleN, "zero_n": zeroN, "reclass_n": reclassN,
		"near_pct":       ReadZeroPct(sampleN, reclassN),
		"near_score_p50": percentileNearestRank(scores, 0.50),
		"near_score_p90": percentileNearestRank(scores, 0.90),
		"note":           "what-if — counterfactual analysis only, nothing is applied",
	})
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return 1
	}
	fmt.Fprintln(stdout, string(b))
	return 0
}

type tuningStatusRow struct {
	Key      string   `json:"key"`
	Value    string   `json:"value"`
	Default  string   `json:"default"`
	Consumer string   `json:"consumer,omitempty"`
	Override bool     `json:"override"`
	Auto     string   `json:"auto,omitempty"`
	Drift    *float64 `json:"drift,omitempty"`
}

type tuningAccumulation struct {
	Eligible bool   `json:"eligible"`
	Detail   string `json:"detail"`
}

type tuningAutoCard struct {
	Signal       string             `json:"signal"`
	Key          string             `json:"key"`
	Grade        string             `json:"grade"`
	Fired        int                `json:"fired"`
	Streak       int                `json:"streak"`
	Rounds       int                `json:"rounds"`
	Accumulation tuningAccumulation `json:"accumulation"`
}

func TuningStatus(ctx context.Context, st wire.Store, stdout io.Writer) int {
	th, raw, err := TuningCurrent(ctx, st)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	km := TuningKeyMap()
	outRows := make([]tuningStatusRow, 0, 22)
	for _, k := range tuningKeyList() {
		info := km[k]
		row := tuningStatusRow{
			Key: k, Value: tuningEffectiveValue(info, th, raw[k] != ""), Default: info.Default,
			Consumer: info.Consumer, Override: raw[k] != "",
		}
		row.Auto = wire.ThresholdAutoGrade(k)
		if cur, e1 := strconv.ParseFloat(row.Value, 64); e1 == nil {
			if def, e2 := strconv.ParseFloat(row.Default, 64); e2 == nil {
				d := math.Round((cur-def)*1e6) / 1e6
				row.Drift = &d
			}
		}
		outRows = append(outRows, row)
	}
	for _, mk := range TuningMetaKeys() {
		value, overridden := mk.Default, false
		if v, ok := raw[mk.Key]; ok {
			value, overridden = v, true
		}
		outRows = append(outRows, tuningStatusRow{
			Key: mk.Key, Value: value, Default: mk.Default, Override: overridden,
		})
	}

	rules := AutoRules()
	counters := map[string]string{}
	if len(rules) > 0 {
		keys := make([]string, 0, len(rules)*3)
		for _, r := range rules {
			keys = append(keys, "fired_auto_"+r.Signal, "auto_streak_"+r.Key, "auto_rounds_"+r.Key)
		}
		rows, err := wire.QueryOnce(ctx, st,
			`SELECT key, value FROM meta WHERE key IN ('`+strings.Join(keys, "','")+`')`, nil)
		if err != nil {
			fmt.Fprintln(stdout, wire.ErrLine(err))
			return store.MapExit(err)
		}
		for _, r := range rows {
			if len(r) == 2 {
				counters[fmt.Sprint(r[0])] = render.Text(fmt.Sprint(r[1]))
			}
		}
	}
	cards := make([]tuningAutoCard, 0, len(rules))
	for _, r := range rules {

		rounds, _ := strconv.Atoi(counters["auto_rounds_"+r.Key])
		fired, _ := strconv.Atoi(counters["fired_auto_"+r.Signal])
		streak, _ := strconv.Atoi(counters["auto_streak_"+r.Key])
		gate := AccumulationGate(AccumulationProgress{Rounds: rounds, Fires: fired, Streak: streak})
		cards = append(cards, tuningAutoCard{
			Signal: r.Signal, Key: r.Key, Grade: wire.ThresholdAutoGrade(r.Key),
			Fired: fired, Streak: streak, Rounds: rounds,
			Accumulation: tuningAccumulation(gate),
		})
	}
	mode := "off"
	if v, ok := raw["auto_mode"]; ok {
		mode = v
	}
	b, err := json.Marshal(map[string]any{"mode": mode, "keys": outRows, "auto": cards})
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return 1
	}
	fmt.Fprintln(stdout, string(b))
	return 0
}
