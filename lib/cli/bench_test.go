package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/wire"
)

func TestBenchCommandRegistered(t *testing.T) {
	if _, ok := wire.Lookup("bench"); !ok {
		t.Fatal("bench 미등록")
	}
}

func TestBenchCommandRefusesEquivalentOpsDSN(t *testing.T) {
	prev := ResolveDSN
	ResolveDSN = func() string { return "postgresql://flint:pw@localhost:5499/flint_ops" }
	defer func() { ResolveDSN = prev }()
	t.Setenv("FLINT_TEST_DSN", "postgresql://flint:pw@127.0.0.1:5499/flint_ops?sslmode=disable")
	var out strings.Builder
	if code := RunBench(context.Background(), nil, []string{"--text"}, strings.NewReader(""), &out); code != 1 {
		t.Fatalf("exit=%d out=%s", code, out.String())
	}
}
