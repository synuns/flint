package data

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBenchCorpusValid(t *testing.T) {
	for _, line := range strings.Split(strings.TrimSpace(BenchCorpusJSONL()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("%v: %s", err, line)
		}
	}
}

func TestBenchCorpusVersion(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(BenchCorpusJSONL()), "\n")
	var m map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &m); err != nil {
		t.Fatalf("%v: %s", err, lines[0])
	}
	if m["version"] != "bench-1" {
		t.Fatalf("got %v", m["version"])
	}
}
