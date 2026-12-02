package knowledge

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/store"
)

func TestClaimExportMatchesSwitch(t *testing.T) {
	want := []string{"decision", "procedure", "lesson", "event"}
	got := ClaimVocabulary()
	if !slices.Equal(got, want) {
		t.Fatalf("ClaimVocabulary = %v, want %v", got, want)
	}
	got[0] = "mutated"
	if !slices.Equal(ClaimVocabulary(), want) {
		t.Fatal("ClaimVocabulary가 내부 등록표 미복사")
	}
	derived := strings.Join(ClaimVocabulary(), "|")
	for _, c := range want {
		var out bytes.Buffer
		if code := RunRead(context.Background(), &fakeStore{},
			[]string{"--claim", c, "demo"}, strings.NewReader(""), &out); code != 0 {
			t.Fatalf("read --claim %s exit = %d, want 0: %s", c, code, out.String())
		}
	}
	var out bytes.Buffer
	if code := RunRead(context.Background(), &fakeStore{},
		[]string{"--claim", "bogus", "demo"}, strings.NewReader(""), &out); code != 3 {
		t.Fatalf("read --claim bogus exit = %d, want 3: %s", code, out.String())
	}
	if !strings.Contains(out.String(), derived) {
		t.Fatalf("claim 오류 문구가 등록표 파생이 아님: %s", out.String())
	}
}

func TestPamSupersedesConst(t *testing.T) {
	if RelSupersedes != "supersedes" {
		t.Fatalf("RelSupersedes = %q, want supersedes", RelSupersedes)
	}
	doc := fmt.Sprintf(`{
 "schema": "portable-ai-memory",
 "memories": [
  {"id":"po1","type":"fact","content":"v1 demo","status":"active","provenance":{"platform":"demo"},"confidence":{"current":0.5}},
  {"id":"pn2","type":"fact","content":"v2 demo","status":"active","provenance":{"platform":"demo"},"confidence":{"current":0.5}}
 ],
 "relations": [
  {"type": %q, "from": "pn2", "to": "po1"}
 ]}`, RelSupersedes)
	res, err := ParsePAM([]byte(doc))
	if err != nil {
		t.Fatalf("ParsePAM err: %v", err)
	}
	if len(res.SupersedePairs) != 1 {
		t.Fatalf("SupersedePairs = %v, want 1", res.SupersedePairs)
	}
	if p := res.SupersedePairs[0]; p.From != "pn2" || p.To != "po1" {
		t.Fatalf("pair = (%q,%q), want (pn2,po1)", p.From, p.To)
	}
	sup := 12
	t0 := time.Date(2026, 11, 2, 10, 30, 0, 0, time.UTC)
	rows := []ExportRow{
		{ID: 8, Topic: "demo-old", Content: "대체되는 데모 행", Kind: "note",
			Status: "invalidated", Confidence: 0.5, Tags: []string{"demo"},
			CreatedAt: t0, UpdatedAt: t0, SupersededBy: &sup},
		{ID: 12, Topic: "demo-new", Content: "대체하는 데모 행", Kind: "note",
			Status: "active", Confidence: 0.8, Tags: []string{"demo"},
			CreatedAt: t0.Add(2 * time.Hour), UpdatedAt: t0},
	}
	out, err := FormatPAM(rows, "flint-test")
	if err != nil {
		t.Fatalf("FormatPAM err: %v", err)
	}
	rels, _ := pamParseDoc(t, out)["relations"].([]any)
	if len(rels) != 1 {
		t.Fatalf("relations 수 = %d, want 1", len(rels))
	}
	r, _ := rels[0].(map[string]any)
	if r["type"] != RelSupersedes {
		t.Fatalf("relation type = %v, want %q", r["type"], RelSupersedes)
	}
}

func TestEchoRelationsInStoreVocab(t *testing.T) {
	vocab := store.RelationVocabulary()
	for _, rel := range []string{EchoRelationDuplicates, EchoRelationContradicts} {
		if !slices.Contains(vocab, rel) {
			t.Fatalf("echo 관계 %q가 store 관계 어휘 밖: %v", rel, vocab)
		}
		if !store.ValidRelation(rel) {
			t.Fatalf("echo 관계 %q가 store.ValidRelation 통과 실패", rel)
		}
	}
}
