package mcp

import (
	"io"
	"strings"
	"testing"

	_ "github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/wire"
)

func TestManifestMatchesNames(t *testing.T) {
	want := ToolNames()
	got := ToolsManifest()
	if len(got) != len(want) {
		t.Fatalf("manifest has %d tools, ToolNames has %d", len(got), len(want))
	}
	for i, name := range want {
		if got[i].Name != name {
			t.Errorf("manifest[%d].Name = %q, want %q", i, got[i].Name, name)
		}
	}
}

func TestDispatchCoversNames(t *testing.T) {
	orig := runFn
	runFn = func(cliArgs []string, stdin io.Reader, stdout io.Writer) int {
		return 0
	}
	t.Cleanup(func() { runFn = orig })
	for _, name := range ToolNames() {
		out, _ := DispatchTool(name, map[string]any{})
		if strings.Contains(out, "unknown tool") {
			t.Errorf("DispatchTool(%q) fell through to unknown tool", name)
		}
	}
}

func TestVerbMapHasWireLookup(t *testing.T) {
	for _, name := range ToolNames() {
		verb, ok := toolVerbs[name]
		if !ok {
			t.Errorf("tool %q has no verb mapping", name)
			continue
		}
		if _, ok := wire.Lookup(verb); !ok {
			t.Errorf("wire.Lookup(%q) for tool %q: not found", verb, name)
		}
	}
}

func TestServeAssemblesManifest(t *testing.T) {
	names := ToolNames()
	if len(names) < 2 {
		t.Fatal("ToolNames must list at least the read and write tools")
	}
	instr := serverInstructions()
	for _, name := range names[:2] {
		if !strings.Contains(instr, name) {
			t.Errorf("serverInstructions missing tool name %q", name)
		}
	}
	res, err := handleRPC("tools/list", map[string]any{})
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	m, ok := res.(map[string]any)
	if !ok {
		t.Fatalf("tools/list result type %T", res)
	}
	tools, ok := m["tools"].([]ToolDef)
	if !ok {
		t.Fatalf("tools/list tools type %T", m["tools"])
	}
	if len(tools) != len(names) {
		t.Errorf("tools/list returned %d tools, want %d", len(tools), len(names))
	}
}
