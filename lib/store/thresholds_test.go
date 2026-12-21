package store

import (
	"math"
	"testing"
)

func TestThresholdsDefaults(t *testing.T) {
	got, err := ParseThresholds(nil)
	if err != nil {
		t.Fatalf("ParseThresholds(nil) 에러: %v", err)
	}
	want := Thresholds{PendingMax: 50, DupSuspMax: 20, ConfFloor: 0.8, StaleSessions: 3}
	if got != want {
		t.Errorf("ParseThresholds(nil) = %+v, want %+v", got, want)
	}
}

func TestThresholdsPartialSet(t *testing.T) {
	got, err := ParseThresholds([][2]any{
		{"pending_max", "50"},
		{"conf_floor", "0.8"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds 에러: %v", err)
	}
	want := Thresholds{PendingMax: 50, DupSuspMax: 20, ConfFloor: 0.8, StaleSessions: 3}
	if got != want {
		t.Errorf("ParseThresholds = %+v, want %+v", got, want)
	}
}

func TestThresholdsAllSet(t *testing.T) {
	got, err := ParseThresholds([][2]any{
		{"pending_max", "10"},
		{"dup_susp_max", "5"},
		{"conf_floor", "0.5"},
		{"stale_sessions", "7"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds 에러: %v", err)
	}
	want := Thresholds{PendingMax: 10, DupSuspMax: 5, ConfFloor: 0.5, StaleSessions: 7}
	if got != want {
		t.Errorf("ParseThresholds = %+v, want %+v", got, want)
	}
}

func TestThresholdsConfFloorBoundaries(t *testing.T) {
	cases := []struct {
		name string
		val  any
		want float64
	}{
		{"zero", "0", 0},
		{"one", "1", 1},
		{"string", "high", 0.8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseThresholds([][2]any{{"conf_floor", tc.val}})
			if err != nil {
				t.Fatalf("ParseThresholds(%s) 에러: %v", tc.name, err)
			}
			if math.Abs(got.ConfFloor-tc.want) > 1e-9 {
				t.Errorf("conf_floor %v = %v, want %v", tc.val, got.ConfFloor, tc.want)
			}
		})
	}
}

func TestThresholdsInvalidFallback(t *testing.T) {
	got, err := ParseThresholds([][2]any{
		{"pending_max", "abc"},
		{"dup_susp_max", -1},
		{"stale_sessions", ""},
	})
	if err != nil {
		t.Fatalf("잘못된 값에도 에러 반환하면 안 됨(폴백 원칙): %v", err)
	}
	if got.PendingMax != 50 {
		t.Errorf("pending_max 폴백 = %d, want 50", got.PendingMax)
	}
	if got.DupSuspMax != 20 {
		t.Errorf("dup_susp_max 폴백 = %d, want 20", got.DupSuspMax)
	}
	if got.StaleSessions != 3 {
		t.Errorf("stale_sessions 폴백 = %d, want 3", got.StaleSessions)
	}
}

func TestThresholdsNonStringValues(t *testing.T) {
	got, err := ParseThresholds([][2]any{
		{"pending_max", 30},
		{"conf_floor", 0.9},
	})
	if err != nil {
		t.Fatalf("ParseThresholds 에러: %v", err)
	}
	if got.PendingMax != 30 {
		t.Errorf("pending_max = %d, want 30", got.PendingMax)
	}
	if math.Abs(got.ConfFloor-0.9) > 1e-9 {
		t.Errorf("conf_floor = %v, want 0.9", got.ConfFloor)
	}
}

func TestThresholdsUnknownKeyIgnored(t *testing.T) {
	got, err := ParseThresholds([][2]any{{"unknown_key", "999"}})
	if err != nil {
		t.Fatalf("ParseThresholds 에러: %v", err)
	}
	if got.PendingMax != 50 || got.DupSuspMax != 20 || got.StaleSessions != 3 {
		t.Errorf("unknown 키가 폴백 영향: %+v", got)
	}
}

func TestVaultThresholdKeys(t *testing.T) {

	def := DefaultThresholds()
	if def.VaultScanMaxFiles != 10000 {
		t.Errorf("VaultScanMaxFiles 기본값=%d, want 10000", def.VaultScanMaxFiles)
	}
	if def.VaultSummaryMaxRunes != 200 {
		t.Errorf("VaultSummaryMaxRunes 기본값=%d, want 200", def.VaultSummaryMaxRunes)
	}
	if def.VaultSkipDirs != ".obsidian,.trash" {
		t.Errorf("VaultSkipDirs 기본값=%q, want \".obsidian,.trash\"", def.VaultSkipDirs)
	}

	th, err := ParseThresholds([][2]any{
		{"vault_scan_max_files", "500"},
		{"vault_summary_max_runes", "80"},
		{"vault_skip_dirs", ".git,node_modules"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if th.VaultScanMaxFiles != 500 {
		t.Errorf("vault_scan_max_files 오버라이드=%d, want 500", th.VaultScanMaxFiles)
	}
	if th.VaultSummaryMaxRunes != 80 {
		t.Errorf("vault_summary_max_runes 오버라이드=%d, want 80", th.VaultSummaryMaxRunes)
	}
	if th.VaultSkipDirs != ".git,node_modules" {
		t.Errorf("vault_skip_dirs 오버라이드=%q, want \".git,node_modules\"", th.VaultSkipDirs)
	}

	bad, err := ParseThresholds([][2]any{
		{"vault_scan_max_files", "abc"},
		{"vault_summary_max_runes", "-1"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if bad.VaultScanMaxFiles != 10000 || bad.VaultSummaryMaxRunes != 200 {
		t.Errorf("무효값 폴백: scan=%d runes=%d, want 10000·200",
			bad.VaultScanMaxFiles, bad.VaultSummaryMaxRunes)
	}

	mism, err := ParseThresholds([][2]any{{"vault_skip_dirs", true}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if mism.VaultSkipDirs != ".obsidian,.trash" {
		t.Errorf("타입 불일치 폴백=%q, want \".obsidian,.trash\"", mism.VaultSkipDirs)
	}

	unset, err := ParseThresholds([][2]any{{"pending_max", "50"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if unset.VaultScanMaxFiles != 0 || unset.VaultSummaryMaxRunes != 0 || unset.VaultSkipDirs != "" {
		t.Errorf("unset 폴백: scan=%d runes=%d skip=%q, want 0·0·\"\"",
			unset.VaultScanMaxFiles, unset.VaultSummaryMaxRunes, unset.VaultSkipDirs)
	}
}

func TestDistillThresholdKeys(t *testing.T) {

	def := DefaultThresholds()
	if def.DistillMinScore != 1.0 {
		t.Errorf("DistillMinScore 기본값=%v, want 1.0", def.DistillMinScore)
	}

	th, err := ParseThresholds([][2]any{
		{"distill_min_score", "5.5"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if th.DistillMinScore != 5.5 {
		t.Errorf("distill_min_score 오버라이드=%v, want 5.5", th.DistillMinScore)
	}

	neg, err := ParseThresholds([][2]any{
		{"distill_min_score", "-0.5"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if neg.DistillMinScore != 1.0 {
		t.Errorf("음수 거부=%v, want 1.0(폴백)", neg.DistillMinScore)
	}

	unset, err := ParseThresholds([][2]any{{"pending_max", "50"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if unset.DistillMinScore != 0 {
		t.Errorf("unset 폴백: distill_min_score=%v, want 0", unset.DistillMinScore)
	}
}

func TestDistillMaxRunesKeys(t *testing.T) {

	def := DefaultThresholds()
	if def.DistillMaxRunes != 20000 {
		t.Errorf("DistillMaxRunes 기본값=%d, want 20000", def.DistillMaxRunes)
	}

	th, err := ParseThresholds([][2]any{
		{"distill_max_runes", "1500"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if th.DistillMaxRunes != 1500 {
		t.Errorf("distill_max_runes 오버라이드=%d, want 1500", th.DistillMaxRunes)
	}

	neg, err := ParseThresholds([][2]any{
		{"distill_max_runes", "-5"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if neg.DistillMaxRunes != 20000 {
		t.Errorf("음수 거부=%d, want 20000(폴백)", neg.DistillMaxRunes)
	}

	unset, err := ParseThresholds([][2]any{{"pending_max", "50"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if unset.DistillMaxRunes != 0 {
		t.Errorf("unset 폴백: distill_max_runes=%d, want 0", unset.DistillMaxRunes)
	}
}

func TestRecallAuditThresholdKeys(t *testing.T) {

	def := DefaultThresholds()
	if def.RecallAuditMinBad != 2 {
		t.Errorf("RecallAuditMinBad 기본값=%d, want 2", def.RecallAuditMinBad)
	}

	th, err := ParseThresholds([][2]any{
		{"recall_audit_min_bad", "4"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if th.RecallAuditMinBad != 4 {
		t.Errorf("recall_audit_min_bad 오버라이드=%d, want 4", th.RecallAuditMinBad)
	}

	neg, err := ParseThresholds([][2]any{
		{"recall_audit_min_bad", "-1"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if neg.RecallAuditMinBad != 2 {
		t.Errorf("음수 거부=%d, want 2(폴백)", neg.RecallAuditMinBad)
	}

	unset, err := ParseThresholds([][2]any{{"pending_max", "50"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if unset.RecallAuditMinBad != 0 {
		t.Errorf("unset 폴백: recall_audit_min_bad=%d, want 0", unset.RecallAuditMinBad)
	}
}

func TestThresholdMetaAppendPropagatesParse(t *testing.T) {
	restore := ThresholdMetasAppendForTest(ThresholdMeta{
		Field: "StaleDays", Key: "zz_t3_append_probe", Default: 77,
		Type: "int", Fallback: true, Desc: "t3 append probe",
	})

	th, err := ParseThresholds([][2]any{{"zz_t3_append_probe", "9"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if th.StaleDays != 9 {
		t.Errorf("주입 키 오버라이드: stale_days=%d, want 9", th.StaleDays)
	}

	bad, err := ParseThresholds([][2]any{{"zz_t3_append_probe", "garbage"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if bad.StaleDays != 77 {
		t.Errorf("주입 키 무효값 폴백: stale_days=%d, want 77", bad.StaleDays)
	}

	restore()
	after, err := ParseThresholds([][2]any{{"zz_t3_append_probe", "9"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if after.StaleDays != 0 {
		t.Errorf("제거 후 잔류: stale_days=%d, want 0", after.StaleDays)
	}
}

func TestThresholdMetaReplaceSingleSource(t *testing.T) {
	restore := ThresholdMetasReplaceForTest(ThresholdMeta{
		Field: "StaleDays", Key: "stale_days", Default: 77,
		Type: "int", Fallback: true, Seed: true, Desc: "t3 replace probe",
	})

	if def := DefaultThresholds(); def.StaleDays != 77 {
		t.Errorf("교체 행 기본값: stale_days=%d, want 77", def.StaleDays)
	}

	seeded, err := ParseThresholds(nil)
	if err != nil {
		t.Fatalf("ParseThresholds(nil) err: %v", err)
	}
	if seeded.StaleDays != 77 {
		t.Errorf("교체 행 시드: stale_days=%d, want 77", seeded.StaleDays)
	}

	bad, err := ParseThresholds([][2]any{{"stale_days", "garbage"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if bad.StaleDays != 77 {
		t.Errorf("교체 행 무효값 폴백: stale_days=%d, want 77", bad.StaleDays)
	}

	over, err := ParseThresholds([][2]any{{"stale_days", "5"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if over.StaleDays != 5 {
		t.Errorf("교체 행 오버라이드: stale_days=%d, want 5", over.StaleDays)
	}

	restore()
	if def := DefaultThresholds(); def.StaleDays != 90 {
		t.Errorf("복원 후 기본값: stale_days=%d, want 90", def.StaleDays)
	}
	seeded2, _ := ParseThresholds(nil)
	if seeded2.StaleDays != 0 {
		t.Errorf("복원 후 시드: stale_days=%d, want 0", seeded2.StaleDays)
	}
}

func TestEngineWarnThresholdKeys(t *testing.T) {
	def := DefaultThresholds()
	if def.DoltLogDepthWarn != 10000 {
		t.Errorf("DoltLogDepthWarn 기본값=%d, want 10000", def.DoltLogDepthWarn)
	}
	if def.DbSizeWarnMB != 2048 {
		t.Errorf("DbSizeWarnMB 기본값=%d, want 2048", def.DbSizeWarnMB)
	}
	th, err := ParseThresholds([][2]any{
		{"dolt_" + "log_depth_warn", "5000"},
		{"db_size_warn_mb", "1024"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if th.DoltLogDepthWarn != 5000 {
		t.Errorf("depth warn 오버라이드=%d, want 5000", th.DoltLogDepthWarn)
	}
	if th.DbSizeWarnMB != 1024 {
		t.Errorf("db_size_warn_mb 오버라이드=%d, want 1024", th.DbSizeWarnMB)
	}

	unset, err := ParseThresholds([][2]any{{"pending_max", "50"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if unset.DoltLogDepthWarn != 0 || unset.DbSizeWarnMB != 0 {
		t.Errorf("unset 폴백: depth=%d size=%d, want 0·0",
			unset.DoltLogDepthWarn, unset.DbSizeWarnMB)
	}
}

func TestThresholdsRetrospectDefaults(t *testing.T) {
	def := DefaultThresholds()
	if def.RetrospectBudget != 50 {
		t.Errorf("RetrospectBudget 기본값=%d, want 50", def.RetrospectBudget)
	}
	if def.RetrospectMinRunes != 40 {
		t.Errorf("RetrospectMinRunes 기본값=%d, want 40", def.RetrospectMinRunes)
	}
	if m, ok := ThresholdMetaByKey("retrospect_budget"); !ok || m.Default != 50 || m.Type != "int" {
		t.Errorf("retrospect_budget 메타=%+v ok=%v, want 기본 50·int", m, ok)
	}
	if m, ok := ThresholdMetaByKey("retrospect_min_runes"); !ok || m.Default != 40 || m.Type != "int" {
		t.Errorf("retrospect_min_runes 메타=%+v ok=%v, want 기본 40·int", m, ok)
	}

	bad, err := ParseThresholds([][2]any{
		{"retrospect_budget", "abc"},
		{"retrospect_min_runes", "-1"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if bad.RetrospectBudget != 50 || bad.RetrospectMinRunes != 40 {
		t.Errorf("불량값 폴백=%d/%d, want 50/40", bad.RetrospectBudget, bad.RetrospectMinRunes)
	}
}

func TestThresholdDefaultsRecurrence(t *testing.T) {
	th := DefaultThresholds()
	if th.RetrospectRecurrenceMinDice != 0.45 || th.RetrospectRecurrenceMinDays != 30 {
		t.Fatalf("got %v %v", th.RetrospectRecurrenceMinDice, th.RetrospectRecurrenceMinDays)
	}
}

func TestThresholdsRetrospectOverride(t *testing.T) {
	th, err := ParseThresholds([][2]any{
		{"retrospect_budget", "10"},
		{"retrospect_min_runes", "5"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if th.RetrospectBudget != 10 {
		t.Errorf("retrospect_budget 오버라이드=%d, want 10", th.RetrospectBudget)
	}
	if th.RetrospectMinRunes != 5 {
		t.Errorf("retrospect_min_runes 오버라이드=%d, want 5", th.RetrospectMinRunes)
	}
}

func TestTaskLearnThresholds(t *testing.T) {
	th := DefaultThresholds()
	if th.TaskRepeatMin != 3 || th.PatternConfidence != 0.6 || th.StateEchoMax != 3 {
		t.Fatalf("기본값 불일치: %+v", th)
	}
}

func TestTaskLearnThresholdsMeta(t *testing.T) {
	if m, ok := ThresholdMetaByKey("task_repeat_min"); !ok || m.Default != 3 || m.Type != "int-neg" {
		t.Errorf("task_repeat_min 메타=%+v ok=%v, want 기본 3·int-neg", m, ok)
	}
	if m, ok := ThresholdMetaByKey("pattern_confidence"); !ok || m.Default != 0.6 || m.Type != "ratio" {
		t.Errorf("pattern_confidence 메타=%+v ok=%v, want 기본 0.6·ratio", m, ok)
	}
	if m, ok := ThresholdMetaByKey("state_echo_max"); !ok || m.Default != 3 || m.Type != "int-neg" {
		t.Errorf("state_echo_max 메타=%+v ok=%v, want 기본 3·int-neg", m, ok)
	}
}

func TestStateEchoMaxNegativeOverride(t *testing.T) {
	off, err := ParseThresholds([][2]any{{"state_echo_max", "-1"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if off.StateEchoMax != -1 {
		t.Fatalf("state_echo_max=-1 수용=%d, want -1(메타 끔)", off.StateEchoMax)
	}
	zero, err := ParseThresholds([][2]any{{"state_echo_max", "0"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if zero.StateEchoMax != 0 {
		t.Fatalf("state_echo_max=0 수용=%d, want 0(소비자 폴백 대상)", zero.StateEchoMax)
	}
	bad, err := ParseThresholds([][2]any{{"state_echo_max", "-2"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if bad.StateEchoMax != 3 {
		t.Fatalf("state_echo_max=-2 폴백=%d, want 3(fresh DB 기본)", bad.StateEchoMax)
	}
	if fresh := DefaultThresholds(); fresh.StateEchoMax != 3 {
		t.Fatalf("fresh DB 기본=%d, want 3", fresh.StateEchoMax)
	}
}

func TestTaskLearnThresholdsOverride(t *testing.T) {
	th, err := ParseThresholds([][2]any{
		{"task_repeat_min", "-1"},
		{"pattern_confidence", "0.9"},
		{"state_echo_max", "5"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if th.TaskRepeatMin != -1 {
		t.Errorf("task_repeat_min 오버라이드=%d, want -1", th.TaskRepeatMin)
	}
	if th.PatternConfidence != 0.9 {
		t.Errorf("pattern_confidence 오버라이드=%v, want 0.9", th.PatternConfidence)
	}
	if th.StateEchoMax != 5 {
		t.Errorf("state_echo_max 오버라이드=%d, want 5", th.StateEchoMax)
	}

	bad, err := ParseThresholds([][2]any{
		{"task_repeat_min", "-2"},
		{"pattern_confidence", "1.5"},
		{"state_echo_max", "-2"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if bad.TaskRepeatMin != 3 || bad.PatternConfidence != 0.6 || bad.StateEchoMax != 3 {
		t.Errorf("불량값 폴백=%d/%v/%d, want 3/0.6/3", bad.TaskRepeatMin, bad.PatternConfidence, bad.StateEchoMax)
	}
}

func TestCurationSplitThreshold(t *testing.T) {
	th := DefaultThresholds()
	if th.CurationSplitMin != 3 {
		t.Fatalf("curation_split_min 기본값: %d", th.CurationSplitMin)
	}
	if m, ok := ThresholdMetaByKey("curation_split_min"); !ok || m.Default != 3 || m.Type != "int-neg" {
		t.Errorf("curation_split_min 메타=%+v ok=%v, want 기본 3·int-neg", m, ok)
	}
	enable, err := ParseThresholds([][2]any{{"curation_split_min", "-1"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if enable.CurationSplitMin != -1 {
		t.Errorf("curation_split_min=-1 허용=%d, want -1", enable.CurationSplitMin)
	}
	bad, err := ParseThresholds([][2]any{{"curation_split_min", "-2"}})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if bad.CurationSplitMin != 3 {
		t.Errorf("curation_split_min=-2 폴백=%d, want 3", bad.CurationSplitMin)
	}
}

func TestCurationThresholds(t *testing.T) {
	th := DefaultThresholds()
	if th.CurationClusterMin != 3 || th.CurationConfidence != 0.6 {
		t.Fatalf("기본값 불일치: %+v", th)
	}
}

func TestCurationThresholdsMeta(t *testing.T) {
	if m, ok := ThresholdMetaByKey("curation_cluster_min"); !ok || m.Default != 3 || m.Type != "int-neg" {
		t.Errorf("curation_cluster_min 메타=%+v ok=%v, want 기본 3·int-neg", m, ok)
	}
	if m, ok := ThresholdMetaByKey("curation_confidence"); !ok || m.Default != 0.6 || m.Type != "ratio" {
		t.Errorf("curation_confidence 메타=%+v ok=%v, want 기본 0.6·ratio", m, ok)
	}
}

func TestCurationThresholdsOverride(t *testing.T) {
	th, err := ParseThresholds([][2]any{
		{"curation_cluster_min", "-1"},
		{"curation_confidence", "0.9"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if th.CurationClusterMin != -1 {
		t.Errorf("curation_cluster_min 오버라이드=%d, want -1", th.CurationClusterMin)
	}
	if th.CurationConfidence != 0.9 {
		t.Errorf("curation_confidence 오버라이드=%v, want 0.9", th.CurationConfidence)
	}

	bad, err := ParseThresholds([][2]any{
		{"curation_cluster_min", "-2"},
		{"curation_confidence", "1.5"},
	})
	if err != nil {
		t.Fatalf("ParseThresholds err: %v", err)
	}
	if bad.CurationClusterMin != 3 || bad.CurationConfidence != 0.6 {
		t.Errorf("불량값 폴백=%d/%v, want 3/0.6", bad.CurationClusterMin, bad.CurationConfidence)
	}
}
