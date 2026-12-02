package graph

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/store"
)

func TestGraphRelationsDerived(t *testing.T) {
	for _, r := range store.RelationVocabulary() {
		if !graphRelationKnown(r) {
			t.Fatalf("missing relation %q", r)
		}
	}
}

func TestNoStaleAssetCopies(t *testing.T) {
	for _, name := range []string{"graph.svg.js", "i18n.json"} {
		p := filepath.Join("..", "..", "..", "ops", "web", name)
		if _, err := os.Stat(p); err == nil {
			t.Errorf("stale asset copy %s still present", p)
		}
	}
}

func TestGraphPageRendersAllRelations(t *testing.T) {
	var b bytes.Buffer
	data := graphPageData{Poll: 0, Relations: store.RelationVocabulary()}
	if err := graphPageTmpl.Execute(&b, data); err != nil {
		t.Fatalf("template execute: %v", err)
	}
	for _, r := range store.RelationVocabulary() {
		if !strings.Contains(b.String(), `data-rel="`+r+`"`) {
			t.Errorf("filter chip for relation %q missing", r)
		}
	}
}
