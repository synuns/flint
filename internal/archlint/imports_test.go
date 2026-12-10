package archlint

import (
	"testing"
)

func TestExtractImports(t *testing.T) {
	got, err := ExtractImports([]byte("package m\nimport \"github.com/synuns/flint/lib/cli\"\nimport (\n\t\"os\"\n)\n"))
	if err != nil || len(got) != 2 || got[0] != "github.com/synuns/flint/lib/cli" {
		t.Fatalf("got %v %v", got, err)
	}
}

func TestCheckLongestPrefix(t *testing.T) {
	rules := []Rule{{Dir: "lib", Allow: []string{"lib/store"}}, {Dir: "lib/dashboard", Allow: []string{}}}
	v := Check(rules, "lib/dashboard/components/x.go", []string{"github.com/synuns/flint/lib/db", "os"})
	if len(v) != 1 || v[0].Path != "lib/dashboard/components/x.go" {
		t.Fatalf("got %v", v)
	}
}

func TestCheckSiblingPrefixNotMatched(t *testing.T) {
	rules := []Rule{{Dir: "lib/db", Allow: []string{}}, {Dir: "lib/dbx", Allow: []string{"lib/db"}}}
	v := Check(rules, "lib/dbx/y.go", []string{"github.com/synuns/flint/lib/db"})
	if len(v) != 0 {
		t.Fatalf("got %v", v)
	}
	v = Check(rules, "lib/db/y.go", []string{"github.com/synuns/flint/lib/dbx"})
	if len(v) != 1 || v[0].Import != "github.com/synuns/flint/lib/dbx" {
		t.Fatalf("got %v", v)
	}
}

func TestCheckSubtreeExemptionAndAllowSubpackage(t *testing.T) {
	rules := []Rule{{Dir: "lib/dashboard", Allow: []string{"lib/store"}}}
	v := Check(rules, "lib/dashboard/components/x.go", []string{
		"github.com/synuns/flint/lib/dashboard/components",
		"github.com/synuns/flint/lib/store/sub",
		"github.com/synuns/flint/lib/db",
	})
	if len(v) != 1 || v[0].Import != "github.com/synuns/flint/lib/db" {
		t.Fatalf("got %v", v)
	}
}

func TestCheckUnmatchedPath(t *testing.T) {
	v := Check([]Rule{{Dir: "lib/db", Allow: []string{}}}, "lib/newpkg/x.go", []string{"github.com/synuns/flint/lib/db"})
	if len(v) != 1 || v[0].Path != "lib/newpkg/x.go" {
		t.Fatalf("got %v", v)
	}
}

func TestCheckPathNormalization(t *testing.T) {
	v := Check([]Rule{{Dir: "lib/db", Allow: []string{}}}, "./lib/db/x.go", []string{"github.com/synuns/flint/lib/db"})
	if len(v) != 0 {
		t.Fatalf("got %v", v)
	}
}
