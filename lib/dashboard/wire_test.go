package dashboard_test

import (
	"strings"
	"testing"

	_ "github.com/synuns/flint/lib/dashboard/components/graph"
	_ "github.com/synuns/flint/lib/dashboard/components/grass"
	_ "github.com/synuns/flint/lib/dashboard/components/hero"
	_ "github.com/synuns/flint/lib/dashboard/components/loopband"
	_ "github.com/synuns/flint/lib/dashboard/components/panels"
	_ "github.com/synuns/flint/lib/dashboard/components/settings"
	_ "github.com/synuns/flint/lib/dashboard/components/tabs"
	_ "github.com/synuns/flint/lib/dashboard/components/topbar"
	"github.com/synuns/flint/lib/ops"
)

func TestComponentSlotsRegistered(t *testing.T) {
	slots := ops.RegisteredServeSlots()
	joined := strings.Join(slots, "\n")
	for _, define := range []string{
		`{{define "heat_band"}}`,
		`{{define "loop_band"}}`,
	} {
		if !strings.Contains(joined, define) {
			t.Fatalf("ops serve slot missing %s — component init registration broken", define)
		}
	}
}
