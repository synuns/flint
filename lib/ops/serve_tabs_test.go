package ops

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
)

type tabsFake struct {
	fakeStore
	dup            []db.DupGroup
	conflict       []db.ConflictGroup
	pendingRows    [][]any
	activeRows     [][]any
	staleRows      [][]any
	lineageRows    [][]any
	metaRows       [][]any
	snapshotRows   [][]any
	predictionRows [][]any
}

func (f *tabsFake) DupGroups(ctx context.Context, limit int) ([]db.DupGroup, error) {
	return f.dup, nil
}

func (f *tabsFake) ConflictGroups(ctx context.Context, limit int) ([]db.ConflictGroup, error) {
	return f.conflict, nil
}

func newTabsFake() *tabsFake {
	f := &tabsFake{}
	f.queryFn = func(sql string, args []any) ([][]any, error) {
		switch {
		case strings.Contains(sql, "superseded_by IS NOT NULL"):
			return f.lineageRows, nil
		case strings.Contains(sql, "last_read_at"):
			return f.staleRows, nil
		case strings.Contains(sql, "status = 'pending'"):
			return f.pendingRows, nil
		case strings.Contains(sql, "status = 'active'"):
			return f.activeRows, nil
		case strings.Contains(sql, "FROM threshold_snapshots"):
			return f.snapshotRows, nil
		case strings.Contains(sql, "FROM tuning_predictions"):
			return f.predictionRows, nil
		case strings.Contains(sql, "FROM meta"):
			return f.metaRows, nil
		}
		return nil, nil
	}
	return f
}

func daysAgo(n int) time.Time {
	return time.Now().UTC().AddDate(0, 0, -n)
}

func pendingFixtureRows() [][]any {
	long := strings.Repeat("요약", 40)
	return [][]any{
		{201, "session[a] 로그 홀더 조건", long, "hook", daysAgo(9)},
		{202, "session[b] 짧은 항목", "짧", "import:demo.jsonl", daysAgo(6)},
		{203, "session[c] 회상 프로맵", long, "hook", daysAgo(1)},
	}
}

func TestHealthTabNineSignalsAllNormal(t *testing.T) {
	data := BuildTabsData(context.Background(), newTabsFake(), ReportOutput{})
	if !data.Health.AllNormal {
		t.Fatalf("all-normal = false, want true (빈 진단)")
	}
	if len(data.Health.Signals) != len(diagSignalKeys) {
		t.Fatalf("signal cards = %d, want %d(진단 열거 전량)", len(data.Health.Signals), len(diagSignalKeys))
	}
	seen := map[string]bool{}
	for _, s := range data.Health.Signals {
		seen[s.Key] = true
	}
	for _, key := range diagSignalKeys {
		if !seen[key] {
			t.Errorf("signal %q missing from health tab", key)
		}
	}
}

func TestHealthTabPresentSignalWarnTone(t *testing.T) {
	rep := ReportOutput{Diagnosis: []DiagnosisItem{{
		Signal: "metering_silent",
		Value:  "3 registry kinds never fired",
		Basis:  "observation-kind registry",
		Action: "check the metering wiring",
	}}}
	data := BuildTabsData(context.Background(), newTabsFake(), rep)
	if data.Health.AllNormal {
		t.Error("all-normal banner shown despite a present signal")
	}
	found := false
	for _, s := range data.Health.Signals {
		if s.Key == "metering_silent" && s.Present && s.Action == "check the metering wiring" {
			found = true
		}
	}
	if !found {
		t.Errorf("present signal lacks warn status/action: %+v", data.Health.Signals)
	}
}

func TestPendingTabVerdictsAndAlarmTones(t *testing.T) {
	f := newTabsFake()
	f.pendingRows = pendingFixtureRows()
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if !data.Pending.Available {
		t.Fatalf("pending tab unavailable: %s", data.Pending.Err)
	}
	if len(data.Pending.Items) != 3 {
		t.Fatalf("pending items = %d, want 3", len(data.Pending.Items))
	}
	byID := map[int]PendingItemCard{}
	for _, it := range data.Pending.Items {
		byID[it.ID] = it
	}
	if byID[201].Verdict != "expire" {
		t.Errorf("id 201 verdict = %q, want expire", byID[201].Verdict)
	}
	if byID[201].AgeDays != 9 {
		t.Errorf("id 201 age days = %d, want 9", byID[201].AgeDays)
	}
	if !byID[202].ExpiringSoon {
		t.Errorf("id 202 ExpiringSoon = false, want true (6d vs 7d threshold)")
	}
	if byID[203].Verdict != "promote" {
		t.Errorf("id 203 verdict = %q, want promote", byID[203].Verdict)
	}
	if byID[202].Origin == "" {
		t.Errorf("id 202 origin label missing")
	}
}

func TestMaintainTabClassificationAndLineage(t *testing.T) {
	f := newTabsFake()
	f.dup = []db.DupGroup{{Topic: "로그 홀더 조건", IDs: []int{1019, 1043}}}
	f.conflict = []db.ConflictGroup{{
		Topic: "포트 구성", IDs: []int{988, 1043},
		Summaries: []string{"port 5433 binds the engine", "database migration notes"},
	}}
	f.staleRows = [][]any{
		{974, "오래된 노트", daysAgo(120), daysAgo(200), 3},
		{655, "미독 항목", daysAgo(110), daysAgo(150), 0},
	}
	f.lineageRows = [][]any{{10, 20}, {20, 30}}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if len(data.Maintain.Suspects) != 4 {
		t.Fatalf("suspects = %d, want 4 (1 dup + 1 conflict + 2 stale)", len(data.Maintain.Suspects))
	}
	kinds := map[string]int{}
	for _, s := range data.Maintain.Suspects {
		kinds[s.Kind]++
	}
	if kinds["conflict"] != 1 || kinds["dup"] != 1 || kinds["stale"] != 2 {
		t.Errorf("suspect kinds = %v, want 1 conflict·1 dup·2 stale", kinds)
	}
	var root *LineageNode
	for i := range data.Maintain.Lines {
		if data.Maintain.Lines[i].ID == 30 {
			root = &data.Maintain.Lines[i]
		}
	}
	if root == nil {
		t.Fatalf("lineage root 30 missing: %+v", data.Maintain.Lines)
	}
	if len(root.Children) != 1 || root.Children[0].ID != 20 || len(root.Children[0].Children) != 1 || root.Children[0].Children[0].ID != 10 {
		t.Errorf("lineage chain wrong: %+v", *root)
	}
}

func TestOpsTabDoctorChecksDynamic(t *testing.T) {
	f := newTabsFake()
	f.dup = []db.DupGroup{
		{Topic: "a", IDs: []int{1, 2}},
		{Topic: "b", IDs: []int{3, 4}},
	}
	f.conflict = []db.ConflictGroup{{
		Topic: "c", IDs: []int{5, 6},
		Summaries: []string{"alpha beta gamma", "one two three four"},
	}}
	f.staleRows = [][]any{
		{7, "s1", daysAgo(120), daysAgo(200), 2},
		{8, "s2", daysAgo(130), daysAgo(210), 1},
	}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if len(data.Ops.Checks) != len(doctorChecks()) {
		t.Errorf("ops checks = %d, want %d (enumeration-driven)", len(data.Ops.Checks), len(doctorChecks()))
	}
	sum := data.Ops.CountsOK + data.Ops.CountsWarn + data.Ops.CountsFail + data.Ops.CountsSkip
	if sum != len(doctorChecks()) {
		t.Errorf("status counts sum = %d, want %d", sum, len(doctorChecks()))
	}
	if len(data.Ops.SuspectsPreview) != 3 {
		t.Errorf("suspects preview = %d, want 3", len(data.Ops.SuspectsPreview))
	}
	if data.Ops.HiddenCount != 2 {
		t.Errorf("HiddenCount = %d, want 2 (5 suspects - 3 shown)", data.Ops.HiddenCount)
	}
}

func TestTuningTabRowsCurrentDefaultOverride(t *testing.T) {
	f := newTabsFake()
	f.metaRows = [][]any{{"conf_floor", "0.85"}, {"hot_budget", "2500"}}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if !data.Tuning.Available {
		t.Fatalf("tuning tab unavailable")
	}
	byKey := map[string]TuningRow{}
	for _, r := range data.Tuning.Rows {
		byKey[r.Key] = r
	}
	cf, ok := byKey["conf_floor"]
	if !ok {
		t.Fatal("conf_floor row missing")
	}
	if cf.Value != "0.85" || !cf.Override {
		t.Errorf("conf_floor = %+v, want value 0.85 override", cf)
	}
	if cf.Default == "" {
		t.Error("conf_floor default missing")
	}
	if cf.Consumer == "" {
		t.Error("conf_floor consumer description missing")
	}
	hb, ok := byKey["hot_budget"]
	if !ok || hb.Value != "2500" {
		t.Errorf("hot_budget row = %+v, want value 2500", hb)
	}
}

func TestTuningTabAutoModeAndLastShadowAt(t *testing.T) {
	f := newTabsFake()
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if !data.Tuning.Available {
		t.Fatalf("tuning tab unavailable")
	}
	if data.Tuning.AutoMode != "off" {
		t.Errorf("기본 AutoMode = %q, want off", data.Tuning.AutoMode)
	}
	if data.Tuning.LastShadowAt != "" {
		t.Errorf("스탬프 없을 때 LastShadowAt = %q, want 빈 문자열", data.Tuning.LastShadowAt)
	}

	f.metaRows = [][]any{
		{"auto_mode", "shadow"},
		{"last_shadow_at", time.Now().UTC()},
	}
	data = BuildTabsData(context.Background(), f, ReportOutput{})
	if data.Tuning.AutoMode != "shadow" {
		t.Errorf("AutoMode = %q, want shadow", data.Tuning.AutoMode)
	}
	if !timeFmtRe.MatchString(data.Tuning.LastShadowAt) {
		t.Errorf("LastShadowAt = %q, want MM-DD HH:MM 형식", data.Tuning.LastShadowAt)
	}
}

var timeFmtRe = regexp.MustCompile(`^\d{2}-\d{2} \d{2}:\d{2}$`)

func TestTuningTabTierCaps(t *testing.T) {
	f := newTabsFake()
	f.metaRows = [][]any{{"tier_cap_hook", "0.7"}}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if len(data.Tuning.TierCaps) != 3 {
		t.Fatalf("tier caps = %d, want 3 (manual·hook·import)", len(data.Tuning.TierCaps))
	}
	byChannel := map[string]TuningTierCap{}
	for _, c := range data.Tuning.TierCaps {
		byChannel[c.Channel] = c
	}
	if c := byChannel["manual"]; c.Value != 1.0 || c.Default != 1.0 {
		t.Errorf("manual cap = %+v, want 1.0/1.0 (default)", c)
	}
	if c := byChannel["hook"]; c.Value != 0.7 || c.Default != 0.9 {
		t.Errorf("hook cap = %+v, want override 0.7 / default 0.9", c)
	}
	if c := byChannel["import"]; c.Value != 0.8 || c.Default != 0.8 {
		t.Errorf("import cap = %+v, want 0.8/0.8 (default)", c)
	}
}

func TestTuningTabThresholdChanges(t *testing.T) {
	f := newTabsFake()
	ts := time.Date(2026, 11, 27, 14, 2, 0, 0, time.UTC)
	f.snapshotRows = [][]any{
		{ts, "conf_floor", "0.80", "0.85", "auto", "zero_near_high", "빈 검색 근접 대응"},
		{time.Date(2026, 11, 24, 9, 31, 0, 0, time.UTC), "stale_days", "90", "75", "manual", "", "저장 성장에 맞춰 조정"},
	}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if len(data.Tuning.Changes) != 2 {
		t.Fatalf("changes = %d, want 2", len(data.Tuning.Changes))
	}
	first := data.Tuning.Changes[0]
	if first.Key != "conf_floor" || first.OldValue != "0.80" || first.NewValue != "0.85" {
		t.Errorf("first change = %+v, want conf_floor 0.80 → 0.85", first)
	}
	if first.Origin != "auto" || first.Rationale != "빈 검색 근접 대응" {
		t.Errorf("first change origin/rationale = %q/%q", first.Origin, first.Rationale)
	}
	if first.TS != "11-27 14:02" {
		t.Errorf("first change TS = %q, want 11-27 14:02", first.TS)
	}
	if data.Tuning.Changes[1].Trigger != "" || data.Tuning.Changes[1].Origin != "manual" {
		t.Errorf("second change trigger/origin wrong: %+v", data.Tuning.Changes[1])
	}
}

func TestTuningTabShadowPredictions(t *testing.T) {
	f := newTabsFake()
	f.predictionRows = [][]any{
		{"conf_floor", "0.80", "0.85", "빈 검색 근접 31% → 24% 예상", "zero_near_high"},
	}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if len(data.Tuning.Predictions) != 1 {
		t.Fatalf("predictions = %d, want 1", len(data.Tuning.Predictions))
	}
	p := data.Tuning.Predictions[0]
	if p.Key != "conf_floor" || p.Cur != "0.80" || p.New != "0.85" {
		t.Errorf("prediction = %+v, want conf_floor 0.80 → 0.85", p)
	}
	if p.Rationale != "빈 검색 근접 31% → 24% 예상" {
		t.Errorf("prediction rationale = %q", p.Rationale)
	}
}

func TestTuningTabMissingHistoryTablesDegrade(t *testing.T) {
	f := newTabsFake()
	f.queryErr = nil
	f.queryFn = func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM threshold_snapshots") || strings.Contains(sql, "FROM tuning_predictions") {
			return nil, errFakeQuery
		}
		return nil, nil
	}
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if !data.Tuning.Available {
		t.Fatal("tuning tab should stay available when history tables are unsupported")
	}
	if data.Tuning.Changes != nil || data.Tuning.Predictions != nil {
		t.Errorf("changes/predictions should be nil on store error: %+v", data.Tuning)
	}
}

func TestPendingTabExpiresOverdueOnServe(t *testing.T) {
	shortRetry(t)
	cap := &counterCaptureV{}
	base := &fakeStore{}
	f := &fakeMaintStore{fakeStore: base}
	base.queryFn = cap.wrap(func(sql string, args []any) ([][]any, error) {
		switch {
		case strings.Contains(sql, "status IN ('pending', 'hold')"):
			return [][]any{{int64(201), "오래된 후보", "요약 본문", daysAgo(9)}}, nil
		case strings.Contains(sql, "status = 'pending'"):
			return [][]any{
				{202, "session[b] 짧은 항목", "짧", "import:demo.jsonl", daysAgo(6)},
			}, nil
		}
		return nil, nil
	})
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if !data.Pending.Available {
		t.Fatalf("pending tab unavailable: %s", data.Pending.Err)
	}
	if len(f.invalidatedIDs) != 1 || len(f.invalidatedIDs[0]) != 1 || f.invalidatedIDs[0][0] != 201 {
		t.Fatalf("invalidatedIDs = %v, want [[201]] — 만료 경과 항목 미무효화", f.invalidatedIDs)
	}
	if !strings.Contains(strings.Join(f.commits, ";"), "expire-pending: invalidated 1 rows") {
		t.Fatalf("expire 커밋 메시지 누락: %v", f.commits)
	}
	if got := cap.sum("daily:maintain_expire:" + counterToday()); got != 1 {
		t.Fatalf("maintain_expire 카운터 증분=%d, want 1", got)
	}
	byID := map[int]PendingItemCard{}
	for _, it := range data.Pending.Items {
		byID[it.ID] = it
	}
	if _, ok := byID[201]; ok {
		t.Error("만료된 항목 201이 리스트에 잔존")
	}
	if _, ok := byID[202]; !ok {
		t.Error("미만료 항목 202가 리스트에서 누락")
	}
}

func TestBuildTabsDataToleratesStoreErrors(t *testing.T) {
	f := newTabsFake()
	f.queryErr = errFakeQuery
	data := BuildTabsData(context.Background(), f, ReportOutput{})
	if data.Pending.Available {
		t.Error("pending tab should degrade on store error")
	}
}

var errFakeQuery = &fakeQueryErr{}

type fakeQueryErr struct{}

func (e *fakeQueryErr) Error() string { return "fake query failure" }

func TestOpsEngineStatsExtractedFromChecks(t *testing.T) {
	checks := []OpsCheckChip{
		{Name: "engine", Status: "ok", Detail: "native engine mode — container port check not applicable"},
		{Name: "db_size", Status: "ok", Detail: "database size 472MB"},
		{Name: "backup-age", Status: "ok", Detail: "last backup 9h ago — check the flint done hook or run backup manually"},
		{Name: doltLogDepthName, Status: "ok", Detail: db.DoltLogTable + " depth 142"},
		{Name: "schema", Status: "ok", Detail: "schema_version=v19"},
	}
	stats := opsEngineStats(checks)
	byKey := map[string]string{}
	for _, s := range stats {
		byKey[s.Key] = s.Value
	}
	if byKey["mode"] != "native" {
		t.Errorf("mode stat = %q, want native", byKey["mode"])
	}
	if byKey["db_size"] != "472MB" {
		t.Errorf("db_size stat = %q, want 472MB", byKey["db_size"])
	}
	if byKey["backup_age"] != "9h" {
		t.Errorf("backup_age stat = %q, want 9h", byKey["backup_age"])
	}
	if byKey["depth"] != "142" {
		t.Errorf("depth stat = %q, want 142", byKey["depth"])
	}
	if byKey["schema"] != "v19" {
		t.Errorf("schema stat = %q, want v19", byKey["schema"])
	}
	if len(stats) != 5 {
		t.Errorf("stats = %d, want 5", len(stats))
	}
	empty := opsEngineStats([]OpsCheckChip{{Name: "x", Status: "ok", Detail: "nothing matches"}})
	if len(empty) != 0 {
		t.Errorf("비정합 디테일에서 스탯 %d개 생성 — 추출 실패 시 생략 필요", len(empty))
	}
}
