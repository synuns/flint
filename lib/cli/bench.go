package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/synuns/flint/data"
	"github.com/synuns/flint/lib/i18n"
	"github.com/synuns/flint/lib/wire"
)

const benchDSNDefault = "postgresql://flint:pw@127.0.0.1:5499/flint_test"

const benchSchemaVersion = "bench-1"

var benchConditionOrder = []string{"flint", "naive", "none"}

func init() { Register("bench", RunBench) }

func benchTestDSN() string {
	if d := os.Getenv("FLINT_TEST_DSN"); d != "" {
		return d
	}
	return benchDSNDefault
}

func RunBench(ctx context.Context, st Store, args []string, stdin io.Reader, stdout io.Writer) int {
	parsed, err := wire.ParseArgs(args, wire.ArgSpec{
		Flags: []wire.FlagSpec{
			{Name: "--text"},
			{Name: "--json"},
		},
		Usage: i18n.T("usage.bench"),
	})
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return 3
	}
	if parsed.Given("--text") && parsed.Given("--json") {
		fmt.Fprintln(stdout, wire.ErrLine(wire.UsageErrorf("%s", "bench: --text and --json are exclusive — "+i18n.T("usage.bench"))))
		return 3
	}
	dsn := benchTestDSN()
	if benchDSNEqual(dsn, ResolveDSN()) {
		fmt.Fprintln(stdout, wire.ErrLine(fmt.Errorf("bench: DSN equals the operational engine — point FLINT_TEST_DSN at the isolated test engine")))
		return 1
	}
	logs, err := runConditions(dsn, data.BenchCorpusJSONL())
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return 1
	}
	byCond := map[string][]ConditionLog{}
	for _, l := range logs {
		byCond[l.Condition] = append(byCond[l.Condition], l)
	}
	results := make([]BenchResult, 0, len(benchConditionOrder))
	for _, c := range benchConditionOrder {
		results = append(results, judgeBench(byCond[c]))
	}
	if parsed.Given("--json") {
		out := struct {
			Version string        `json:"version"`
			Results []BenchResult `json:"results"`
		}{Version: benchSchemaVersion, Results: results}
		b, err := json.Marshal(out)
		if err != nil {
			fmt.Fprintln(stdout, wire.ErrLine(err))
			return 1
		}
		fmt.Fprintln(stdout, string(b))
		return 0
	}
	for _, r := range results {
		renderBench(r, true, stdout)
	}
	return 0
}
