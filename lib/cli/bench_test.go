package cli

import (
	"testing"

	"github.com/synuns/flint/lib/wire"
)

func TestBenchCommandRegistered(t *testing.T) {
	if _, ok := wire.Lookup("bench"); !ok {
		t.Fatal("bench 미등록")
	}
}
