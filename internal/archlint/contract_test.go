package archlint

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLayerRules(t *testing.T) {
	rules, _ := LayerRules()
	if len(rules) == 0 {
		t.Fatalf("no rules")
	}
	first := rules[0]
	if first.Dir != "lib/wire" || !slices.Contains(first.Allow, "lib/i18n") || !slices.Contains(first.Allow, "lib/store") {
		t.Fatalf("first rule = %v", first)
	}
}

func TestNoLayerViolations(t *testing.T) {
	rules, exceptions := LayerRules()
	var got []string
	for _, root := range []string{"../../lib", "../../cmd"} {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
				return err
			}
			src, _ := os.ReadFile(p)
			imps, _ := ExtractImports(src)
			rel, _ := filepath.Rel("../..", p)
			for _, v := range Check(rules, filepath.ToSlash(rel), imps) {
				got = append(got, v.Path+" -> "+v.Import)
			}
			return nil
		})
	}
	slices.Sort(got)
	want := slices.Clone(exceptions)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("위반 %v != 예외 %v", got, want)
	}
}
