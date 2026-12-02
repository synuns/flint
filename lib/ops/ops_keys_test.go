package ops

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

func withSourceVocabulary(t *testing.T, vocab []string) {
	t.Helper()
	restore := sourceVocabularyFn
	sourceVocabularyFn = func() []string { return append([]string(nil), vocab...) }
	t.Cleanup(func() { sourceVocabularyFn = restore })
}

func TestSeedKeysDerived(t *testing.T) {
	seedN := 0
	for _, m := range wire.ThresholdMetas() {
		if m.Seed {
			seedN++
		}
		if got := zeroMeansUnset(m.Key); got == m.Seed {
			t.Fatalf("zeroMeansUnset(%q)=%v, want !Seed=%v", m.Key, got, !m.Seed)
		}
	}
	if seedN == 0 || seedN == len(wire.ThresholdMetas()) {
		t.Fatalf("seed derivation trivial: %d of %d", seedN, len(wire.ThresholdMetas()))
	}
	restore := wire.ThresholdMetasAppendForTest(store.ThresholdMeta{
		Field: "TestSeedZero", Key: "test_seed_zero", Default: 5, Type: "int", Seed: true,
	})
	defer restore()
	if zeroMeansUnset("test_seed_zero") {
		t.Fatal("appended Seed=true key must derive zeroMeansUnset=false")
	}
	if !zeroMeansUnset("nope") {
		t.Fatal("zeroMeansUnset(unknown) = false, want true")
	}
}

func TestDiagnosisKeysKnown(t *testing.T) {
	withSourceVocabulary(t, []string{"hook", "manual", "mcp", "correction", "gap"})
	var out ReportOutput
	out.Days = make([]ReportDay, 30)
	for i := range out.Days {
		hb := 100
		if i >= 15 {
			hb = 10000
		}
		out.Days[i] = ReportDay{HotBytes: hb}
	}
	out.Effect.Bytes.Hot.AvgBytes = 10000
	out.Effect.Cost.SavingsLowerBoundBytes = 1
	out.Effect.Cost.HitInjectionCostBytes = 2
	out.Effect.ReadEventsN = 100
	out.Effect.DeadPct = 50
	out.Effect.RecallLedPct = 10
	out.ZeroNearPct = 50
	out.Counts.Pending = 1

	items := Diagnose(out, store.DefaultThresholds(), 1000)
	got := map[string]bool{}
	for _, it := range items {
		if it.TuningKey == "" {
			continue
		}
		if !TuningKeyKnown(it.TuningKey) {
			t.Fatalf("diagnosis %q references unknown tuning key %q", it.Signal, it.TuningKey)
		}
		got[it.TuningKey] = true
	}
	want := []string{"hot_budget", "diag_trend_pct", "zero_near_warn_pct", "diag_dead_warn", "pending_age_days", "diag_recall_led_goal"}
	for _, k := range want {
		if !got[k] {
			t.Fatalf("expected diagnosis tuning key %q not fired (got %v)", k, got)
		}
	}
}

func TestDefaultSourceVocabularyMatchesRegistry(t *testing.T) {
	got := defaultSourceVocabulary()
	want := knowledge.SourceVocabulary()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("defaultSourceVocabulary() = %v, want knowledge.SourceVocabulary() = %v", got, want)
	}
	found := false
	for _, s := range got {
		if s == "vault_digest" {
			found = true
		}
	}
	if !found {
		t.Fatal("defaultSourceVocabulary() lacks vault_digest — report dup breakdown is env-gated")
	}
}

func TestReportCountersDerived(t *testing.T) {
	m := buildDailyFlatFields()
	for _, s := range knowledge.SourceVocabulary() {
		setter, ok := m["dup_"+s]
		if !ok {
			t.Fatalf("dup_%s missing from daily counters", s)
		}
		var d ReportDay
		setter(&d, 7)
		b, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		var flat map[string]any
		if err := json.Unmarshal(b, &flat); err != nil {
			t.Fatal(err)
		}
		if flat["dup_"+s] != float64(7) {
			t.Fatalf("dup_%s not applied to ReportDay (json=%v)", s, flat["dup_"+s])
		}
	}
	var d ReportDay
	m["dup_vault_digest"](&d, 5)
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var flat map[string]any
	if err := json.Unmarshal(b, &flat); err != nil {
		t.Fatal(err)
	}
	if flat["dup_vault_digest"] != float64(5) {
		t.Fatalf("dup_vault_digest = %v, want 5 (RecordDups breakdown must reach ReportDay)", flat["dup_vault_digest"])
	}
	withSourceVocabulary(t, []string{"zzz"})
	if _, ok := buildDailyFlatFields()["dup_zzz"]; ok {
		t.Fatal("dup_zzz derived from injected vocabulary — dup counters must be explicit fields")
	}
}

func TestClampRejectsUnknown(t *testing.T) {
	if !TuningKeyKnown(collectionFreshnessKey) {
		t.Fatalf("%s is not a registered tuning key", collectionFreshnessKey)
	}
	if !TuningKeyKnown(pluginVersionGapKey) {
		t.Fatalf("%s is not a registered tuning key", pluginVersionGapKey)
	}
	if TuningKeyKnown("nope") || TuningKeyKnown("") {
		t.Fatal("unknown keys must not be known")
	}
	def := store.DefaultThresholds()
	if got := store.ClampThresholdInt(collectionFreshnessKey, 5); got != def.CollectionFreshnessH {
		t.Fatalf("clamp %s: got %d, want default %d", collectionFreshnessKey, got, def.CollectionFreshnessH)
	}
	if got := store.ClampThresholdInt(pluginVersionGapKey, 99); got != def.PluginVersionGapMinors {
		t.Fatalf("clamp %s: got %d, want default %d", pluginVersionGapKey, got, def.PluginVersionGapMinors)
	}
}

func TestMaintainRetentionDefaultDerived(t *testing.T) {
	m, ok := store.ThresholdMetaByKey("daily_retention_days")
	if !ok {
		t.Fatal("daily_retention_days not registered")
	}
	want, ok := m.Default.(int)
	if !ok {
		t.Fatalf("daily_retention_days default is not int: %T", m.Default)
	}
	if got := maintainRetentionDefault(); got != want {
		t.Fatalf("maintainRetentionDefault()=%d, want %d", got, want)
	}
}
