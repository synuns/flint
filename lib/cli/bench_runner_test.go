package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/synuns/flint/data"
	"github.com/synuns/flint/lib/wire"
)

type benchNopStore struct{ Store }

func (benchNopStore) Close() {}

func TestBenchConditionDropsDatabase(t *testing.T) {
	var events []string
	var ensured, dropped []string
	prevEnsure, prevNew, prevDrop := seedEnsureDBFn, newStore, benchDropDBFn
	defer func() {
		seedEnsureDBFn, newStore, benchDropDBFn = prevEnsure, prevNew, prevDrop
	}()
	seedEnsureDBFn = func(ctx context.Context, adminDSN, dbName string) error {
		ensured = append(ensured, dbName)
		return nil
	}
	newStore = func(ctx context.Context, dsn string) (Store, error) {
		return benchNopStore{nil}, nil
	}
	benchDropDBFn = func(ctx context.Context, adminDSN, dbName string) error {
		dropped = append(dropped, dbName)
		events = append(events, "drop")
		return nil
	}
	log, err := benchRunCondition("postgresql://flint:pw@127.0.0.1:5499/flint_test", "flint",
		func(ctx context.Context, st Store, c benchCorpus) (ConditionLog, error) {
			return ConditionLog{}, nil
		}, benchCorpus{})
	if err != nil {
		t.Fatal(err)
	}
	if len(ensured) != 1 || len(dropped) != 1 || ensured[0] != dropped[0] {
		t.Fatalf("ensured=%v dropped=%v", ensured, dropped)
	}
	if log.Condition != "flint" {
		t.Fatalf("condition=%q", log.Condition)
	}
}

func TestRunnerOpsGuard(t *testing.T) {
	dir := t.TempDir()
	prev := wire.ConfigDir
	wire.ConfigDir = func() string { return dir }
	defer func() { wire.ConfigDir = prev }()

	opsDSN := "postgresql://flint:pw@127.0.0.1:6543/flint_ops"
	if err := os.WriteFile(filepath.Join(dir, "config.json"),
		[]byte(`{"engine_url":"`+opsDSN+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runConditions(opsDSN, data.BenchCorpusJSONL()); err == nil {
		t.Fatal("ops guard 미발동")
	}
}

func TestRunnerOpsGuardEquivalentHost(t *testing.T) {
	dir := t.TempDir()
	prev := wire.ConfigDir
	wire.ConfigDir = func() string { return dir }
	defer func() { wire.ConfigDir = prev }()

	if err := os.WriteFile(filepath.Join(dir, "config.json"),
		[]byte(`{"engine_url":"postgresql://flint:pw@localhost:6543/flint_ops?sslmode=disable"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runConditions("postgresql://flint:pw@127.0.0.1:6543/flint_ops", data.BenchCorpusJSONL()); err == nil {
		t.Fatal("동등 표기(localhost/127.0.0.1) ops DSN 거부 미발동")
	}
}

func TestBenchDSNEqualNormalizesEquivalentSpellings(t *testing.T) {
	cases := [][2]string{
		{"postgresql://flint:pw@localhost:5499/flint_test", "postgresql://flint:pw@127.0.0.1:5499/flint_test"},
		{"postgresql://flint:pw@127.0.0.1:5499/flint_test", "postgresql://flint:pw@127.0.0.1:5499/flint_test?sslmode=disable"},
		{"postgresql://flint:pw@127.0.0.1:5499/flint_test", "postgresql://flint:pw@127.0.0.1:5499/flint_test/"},
	}
	for _, c := range cases {
		if !benchDSNEqual(c[0], c[1]) {
			t.Fatalf("동등 판정 실패: %s vs %s", c[0], c[1])
		}
	}
	if benchDSNEqual("postgresql://flint:pw@127.0.0.1:5499/flint_test", "postgresql://flint:pw@127.0.0.1:5499/other_db") {
		t.Fatal("다른 dbname 은 동등하면 안 됨")
	}
}

func TestBenchWantMappingSharedAcrossConditions(t *testing.T) {
	prev := benchReadIDsFn
	benchReadIDsFn = func(context.Context, Store, string, int) ([]int64, error) { return nil, nil }
	defer func() { benchReadIDsFn = prev }()

	c := benchCorpus{Queries: []benchQuery{{Query: "q", WantIDs: []int64{1, 99}}}}
	labels := map[int64]int64{1: 101}
	var flintLog, naiveLog ConditionLog
	if err := benchScoreQueries(context.Background(), benchNopStore{nil}, c, labels, &flintLog); err != nil {
		t.Fatal(err)
	}
	if err := benchScoreQueriesNaive(context.Background(), benchNopStore{nil}, c, labels, &naiveLog); err != nil {
		t.Fatal(err)
	}
	if len(flintLog.MissedIDs) != 1 || len(naiveLog.MissedIDs) != 1 ||
		!reflect.DeepEqual(flintLog.MissedIDs[0], naiveLog.MissedIDs[0]) {
		t.Fatalf("missed flint=%v naive=%v", flintLog.MissedIDs, naiveLog.MissedIDs)
	}
}

func TestBenchStaleRecallsCountsEveryQuery(t *testing.T) {
	prev := benchReadIDsFn
	var queried []string
	benchReadIDsFn = func(_ context.Context, _ Store, q string, _ int) ([]int64, error) {
		queried = append(queried, q)
		return []int64{7}, nil
	}
	defer func() { benchReadIDsFn = prev }()

	c := benchCorpus{
		Queries: []benchQuery{{Query: "subj q", WantIDs: []int64{1}}, {Query: "unrelated q"}},
		Invals:  []benchInval{{SubjectID: 1}},
	}
	var log ConditionLog
	if err := benchStaleRecalls(context.Background(), benchNopStore{nil}, c, map[int64]int64{1: 7}, &log); err != nil {
		t.Fatal(err)
	}
	if len(queried) != 2 {
		t.Fatalf("전 질의 조회 필요: queried=%v", queried)
	}
	if log.StaleRecalls != 2 {
		t.Fatalf("stale=%d", log.StaleRecalls)
	}
}

func TestBenchConditionSurfacesDropFailure(t *testing.T) {
	prevEnsure, prevNew, prevDrop := seedEnsureDBFn, newStore, benchDropDBFn
	defer func() { seedEnsureDBFn, newStore, benchDropDBFn = prevEnsure, prevNew, prevDrop }()
	seedEnsureDBFn = func(context.Context, string, string) error { return nil }
	newStore = func(context.Context, string) (Store, error) { return benchNopStore{nil}, nil }
	benchDropDBFn = func(context.Context, string, string) error { return errors.New("drop boom") }

	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStderr := os.Stderr
	os.Stderr = wErr
	log, runErr := benchRunCondition("postgresql://flint:pw@127.0.0.1:5499/flint_test", "flint",
		func(context.Context, Store, benchCorpus) (ConditionLog, error) { return ConditionLog{}, nil }, benchCorpus{})
	wErr.Close()
	os.Stderr = oldStderr
	stderrBytes, _ := io.ReadAll(rErr)

	if runErr != nil {
		t.Fatal(runErr)
	}
	if log.DropErr == "" {
		t.Fatal("drop 실패가 ConditionLog 에 표면화되지 않음")
	}
	if !strings.Contains(string(stderrBytes), "bench:") {
		t.Fatalf("stderr 미출력: %q", stderrBytes)
	}
	r := judgeBench([]ConditionLog{log})
	if r.DropError == "" {
		t.Fatal("JSON 트레일러 필드(drop_error) 누락")
	}
}

func TestRunnerNaiveGrows(t *testing.T) {
	dsn := os.Getenv("FLINT_TEST_DSN")
	if dsn == "" {
		t.Skip("engine down")
	}
	logs, err := runConditions(dsn, data.BenchCorpusJSONL())
	if err != nil {
		t.Fatal(err)
	}
	var naive, flint ConditionLog
	for _, l := range logs {
		if l.Condition == "naive" {
			naive = l
		}
		if l.Condition == "flint" {
			flint = l
		}
	}
	if naive.VaultRows <= flint.VaultRows {
		t.Fatalf("naive %d flint %d", naive.VaultRows, flint.VaultRows)
	}
}
