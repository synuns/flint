package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/wire"
)

func knowledgeFakeStore() *fakeStore {
	return &fakeStore{queryFn: knowledgeFakeRows}
}

func knowledgeFakeRows(sql string, args ...any) ([][]any, error) {
	switch {
	case strings.Contains(sql, "knowledge_links"):
		return [][]any{{"related", int64(7), "gateway"}}, nil
	case strings.Contains(sql, "count(*) FROM active_knowledge"):
		return [][]any{{int64(1)}}, nil
	case strings.Contains(sql, "WHERE ak.id = $1"):
		if len(args) == 1 {
			if id, ok := args[0].(int); ok && id == 3 {
				return [][]any{{int64(3), "api gateway", "decision", "hook", 0.8, "adr",
					1.2, int64(5), "",
					"The gateway retries idempotent POSTs twice.", int64(0)}}, nil
			}
		}
		return nil, nil
	default:
		return [][]any{{int64(3), "api gateway", "decision", "hook", 0.8, "adr",
			1.2, int64(5), ""}}, nil
	}
}

func knowledgeListPayload(t *testing.T, h http.Handler, path string) map[string]any {
	t.Helper()
	rec := dashboardGet(t, h, path)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s status = %d, want 200", path, rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("%s body not JSON: %v", path, err)
	}
	return payload
}

func TestKnowledgeBrowserIntegration(t *testing.T) {
	h := NewHandler(func(ctx context.Context) (wire.Store, error) {
		return knowledgeFakeStore(), nil
	}, 7)

	payload := knowledgeListPayload(t, h, "/api/knowledge.json")
	items, ok := payload["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items = %v, want array with 1 card", payload["items"])
	}
	if _, ok := payload["total"].(float64); !ok {
		t.Fatalf("total not number: %v", payload["total"])
	}
	if _, ok := payload["truncated"].(bool); !ok {
		t.Fatalf("truncated not bool: %v", payload["truncated"])
	}

	rec := dashboardGet(t, h, "/api/knowledge.json?id=999")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing id status = %d, want 404", rec.Code)
	}
	var nf map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &nf); err != nil {
		t.Fatalf("404 body not JSON: %v", err)
	}
	if nf["error"] != "not_found" {
		t.Fatalf("404 error = %v, want not_found", nf["error"])
	}

	rec = dashboardGet(t, h, "/api/knowledge.json?id=abc")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want 400", rec.Code)
	}
	var bad map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &bad); err != nil {
		t.Fatalf("400 body not JSON: %v", err)
	}
	if bad["error"] != "invalid id" {
		t.Fatalf("400 error = %v, want invalid id", bad["error"])
	}
}

func TestKnowledgePageRendersTab(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, marker := range []string{
		`id="flint-tab-knowledge"`,
		`id="flint-tab-knowledge-panel"`,
		`id="knowledge-list"`,
		`id="knowledge-detail"`,
		`id="knowledge-claim-filter"`,
		`id="knowledge-search"`,
		`id="flint-accordion-knowledge"`,
		`data-i18n="tab.knowledge"`,
		`data-i18n-placeholder="tab.knowledge.search_ph"`,
	} {
		if !strings.Contains(body, marker) {
			t.Fatalf("page body missing marker %q — knowledge 탭 조립 깨짐", marker)
		}
	}
}

func TestKnowledgeE2E(t *testing.T) {
	h := NewHandler(func(ctx context.Context) (wire.Store, error) {
		return knowledgeFakeStore(), nil
	}, 7)

	list := knowledgeListPayload(t, h, "/api/knowledge.json")
	items := list["items"].([]any)
	card := items[0].(map[string]any)
	cardID, ok := card["id"].(float64)
	if !ok || cardID != 3 {
		t.Fatalf("items[0].id = %v, want 3", card["id"])
	}

	detail := knowledgeListPayload(t, h, "/api/knowledge.json?id="+strconv.Itoa(int(cardID)))
	if detail["id"] != cardID {
		t.Fatalf("detail id = %v, want %v — 카드 id 왕복 실패", detail["id"], cardID)
	}
	if detail["content"] != "The gateway retries idempotent POSTs twice." {
		t.Fatalf("detail content = %v", detail["content"])
	}
	links, ok := detail["links"].([]any)
	if !ok || len(links) != 1 {
		t.Fatalf("links = %v, want 1", detail["links"])
	}
	link := links[0].(map[string]any)
	if link["rel"] != "related" || link["id"] != float64(7) || link["topic"] != "gateway" {
		t.Fatalf("link = %v", link)
	}
}

func TestKnowledgeLoopbandAriaHook(t *testing.T) {
	h := dashboardFixture(t)
	rec := dashboardGet(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	idx := strings.Index(body, `class="loop-trans"`)
	if idx < 0 {
		t.Fatal("loop-trans 커넥터 미렌더 — 페이지 조립에서 loopband 전이 부재")
	}
	end := idx + len(`class="loop-trans"`) + 200
	if end > len(body) {
		end = len(body)
	}
	if !strings.Contains(body[idx:end], `data-i18n-aria-label="`) {
		t.Fatal("loop-trans li에 data-i18n-aria-label 훅 부재 — EN 전환 시 잔존")
	}
}

func TestKnowledgeBuilderLastRecalledFallback(t *testing.T) {
	raw := "raw fallback note"
	st := &fakeStore{queryFn: func(sql string, args ...any) ([][]any, error) {
		if strings.Contains(sql, "count(*) FROM active_knowledge") {
			return [][]any{{int64(1)}}, nil
		}
		return [][]any{{int64(3), "api gateway", "decision", "hook", 0.8, "adr",
			1.2, int64(5), raw}}, nil
	}}
	out, err := ops.BuildKnowledgeList(context.Background(), st, 50)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(out.Items))
	}
	if out.Items[0].LastRecalledAt != render.Masked(raw) {
		t.Fatalf("last_recalled = %q, want Masked(raw) = %q — fallback 살균 경유 실패",
			out.Items[0].LastRecalledAt, render.Masked(raw))
	}
}
