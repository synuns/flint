package assets

import (
	"os"
	"strings"
	"testing"
)

func appJSSource(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatalf("read app.js: %v", err)
	}
	return string(b)
}

func TestAppKnowledgeURL(t *testing.T) {
	src := appJSSource(t)
	if !strings.Contains(src, `var KNOWLEDGE_URL = '/api/knowledge.json'`) {
		t.Fatal("KNOWLEDGE_URL constant '/api/knowledge.json' missing in app.js")
	}
	if !strings.Contains(src, "fetch(KNOWLEDGE_URL") {
		t.Fatal("knowledge fetch must go through KNOWLEDGE_URL")
	}
}

func TestAppKnowledgeNoInnerHTML(t *testing.T) {
	src := appJSSource(t)
	if strings.Contains(src, "innerHTML") {
		t.Fatal("innerHTML must never be used in app.js (XSS)")
	}
	if !strings.Contains(src, "textContent") {
		t.Fatal("app.js must insert text via textContent")
	}
}

func TestAppKnowledgeI18nKeys(t *testing.T) {
	src := appJSSource(t)
	keys := []string{
		"tab.knowledge.loading",
		"tab.knowledge.empty",
		"tab.knowledge.error",
		"tab.knowledge.not_found",
		"tab.knowledge.retry",
		"tab.knowledge.total_fmt",
		"tab.knowledge.truncated",
		"tab.knowledge.detail_content",
		"tab.knowledge.detail_links",
		"tab.knowledge.detail_origin",
		"tab.knowledge.superseded_fmt",
	}
	for _, k := range keys {
		if !strings.Contains(src, "'"+k+"'") {
			t.Errorf("i18n key %q not referenced in app.js", k)
		}
	}
}

func TestAppKnowledgeAccordionMount(t *testing.T) {
	src := appJSSource(t)
	for _, needle := range []string{
		"flint-accordion-knowledge",
		".tabs-accordion-body",
		"(max-width: 390px)",
		"'toggle'",
	} {
		if !strings.Contains(src, needle) {
			t.Errorf("accordion mount handling missing in app.js: %q", needle)
		}
	}
}

func TestAppKnowledgeDetailId(t *testing.T) {
	src := appJSSource(t)
	if !strings.Contains(src, ".knowledge-card[data-id]") {
		t.Fatal("card selector .knowledge-card[data-id] missing in app.js")
	}
	if !strings.Contains(src, "'?id='") {
		t.Fatal("detail fetch '?id=' query assembly missing in app.js")
	}
	if !strings.Contains(src, "encodeURIComponent") {
		t.Fatal("detail id must be passed through encodeURIComponent")
	}
}
