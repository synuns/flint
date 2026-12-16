package cli

import (
	"context"
	"os"
	"path/filepath"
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
