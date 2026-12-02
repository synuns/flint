package db

import (
	"os"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/store"
)

func TestNewKindsExposed(t *testing.T) {
	kinds := MeteringKinds("usage")
	seen := map[string]bool{}
	for _, k := range kinds {
		seen[k] = true
	}
	for _, want := range []string{"echo_link", "vault_digest_write", "vault_digest_approve"} {
		if !seen[want] {
			t.Errorf("usage 그룹에 %s 미등록 — diagnosis 순회 미노출(MEDIUM-3)", want)
		}
		if !meteringKindAllowed("usage", want) {
			t.Errorf("kind %s 거부 — RecordUsage 회로 편승 불가", want)
		}
	}
}

func TestPruneKeysConst(t *testing.T) {
	keys := map[string]string{
		thresholdKeyPairWindowMin:     "rollup.go",
		thresholdKeyWeeklyRollupsRetD: "rollup.go",
		thresholdKeyThSnapshotsRetD:   "snapshot.go",
		thresholdKeyEventsRetentionD:  "usage.go",
		thresholdKeyHotRetentionD:     "usage.go",
		thresholdKeyKreadsRetentionD:  "usage.go",
		thresholdKeyDailyRetentionD:   "usage.go",
	}
	for k, src := range keys {
		if k == "" {
			t.Fatalf("%s prune 키 상수 공백", src)
		}
		if _, ok := store.ThresholdMetaByKey(k); !ok {
			t.Errorf("prune 키 %q(%s) 등록표 미등록 — 침묵 폴백 회귀", k, src)
		}
	}
	for _, path := range []string{"rollup.go", "snapshot.go"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s 읽기: %v", path, err)
		}
		if !strings.Contains(string(b), "thresholdsForPrune(ctx,") {
			t.Fatalf("%s thresholdsForPrune 호출 부재", path)
		}
	}
	usageSrc, err := os.ReadFile("usage.go")
	if err != nil {
		t.Fatalf("usage.go 읽기: %v", err)
	}
	for _, lit := range []string{
		"pair_window_minutes", "weekly_rollups_retention_days",
		"threshold_snapshots_retention_days", "events_retention_days",
		"hot_events_retention_days", "knowledge_reads_retention_days",
		"daily_retention_days",
	} {
		total := strings.Count(string(usageSrc), `"`+lit+`"`)
		for _, path := range []string{"rollup.go", "snapshot.go"} {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%s 읽기: %v", path, err)
			}
			total += strings.Count(string(b), `"`+lit+`"`)
		}
		if total != 1 {
			t.Errorf("키 리터럴 %q 등장 %d회 — 정의 1회만 허용(호출부 상수 참조 위반)", lit, total)
		}
	}
}

func TestRegisteredThresholdKeyGuard(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("미등록 키인데 panic 없음 — 침묵 폴백 허용")
		}
	}()
	_ = registeredThresholdKey("no_such_threshold_key")
}

func TestRollupNumeratorDenominator(t *testing.T) {
	b, err := os.ReadFile("rollup.go")
	if err != nil {
		t.Fatalf("rollup.go 읽기: %v", err)
	}
	src := string(b)
	if !strings.Contains(src, "(week_start, metric, num, den)") {
		t.Fatal("weekly_rollups 적립 열이 (week_start, metric, num, den) 아님 — 파생 비율 저장 의심")
	}
	if !strings.Contains(src, "ws, m.name, m.num, den") {
		t.Fatal("적립 인자가 (분자 m.num, 분모 den) 원카운트 아님 — 파생 비율 금지 위반")
	}
	if !strings.Contains(src, "num = EXCLUDED.num, den = EXCLUDED.den") {
		t.Fatal("upsert 갱신이 num·den 원카운트 아님")
	}
	if strings.Contains(src, "m.num/den") || strings.Contains(src, "m.num / den") ||
		strings.Contains(src, "float64(m.num)") || strings.Contains(src, "float64(den)") {
		t.Fatal("rollup 경로 분자·분모 외 파생 계산 존재 — 비율 저장 금지 위반")
	}
}
