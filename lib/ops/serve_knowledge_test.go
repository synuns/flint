package ops

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/wire"
)

func stubKnowledgeQueries(t *testing.T, fn func(sql string, args []any) ([][]any, error)) {
	t.Helper()
	orig := knowledgeQueryFn
	knowledgeQueryFn = func(ctx context.Context, st wire.Store, sql string, args []any) ([][]any, error) {
		return fn(sql, args)
	}
	t.Cleanup(func() { knowledgeQueryFn = orig })
}

func knowledgeListRow(id int64) []any {
	return []any{id, "api gateway", "decision", "hook", 0.8, "adr", int64(12), int64(5), "12-15"}
}

func knowledgeDetailRow(id int64, content string, supersededBy any) []any {
	return append(knowledgeListRow(id)[:9:9], content, supersededBy)
}

func TestBuildKnowledgeListEmpty(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "count(*) FROM active_knowledge") {
			return [][]any{{int64(0)}}, nil
		}
		return nil, nil
	})
	got, err := BuildKnowledgeList(context.Background(), nil, 50)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got.Items) != 0 {
		t.Fatalf("items len = %d, want 0", len(got.Items))
	}
	if got.Total != 0 {
		t.Fatalf("total = %d, want 0", got.Total)
	}
	if got.Truncated {
		t.Fatalf("truncated = true, want false")
	}
}

func TestBuildKnowledgeListMapping(t *testing.T) {
	var listSQL string
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "count(*) FROM active_knowledge") {
			return [][]any{{int64(1)}}, nil
		}
		listSQL = sql
		if len(args) != 1 || args[0] != 50 {
			t.Errorf("list args = %v, want [50]", args)
		}
		return [][]any{knowledgeListRow(3)}, nil
	})
	got, err := BuildKnowledgeList(context.Background(), nil, 50)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got.Items) != 1 {
		t.Fatalf("items len = %d, want 1", len(got.Items))
	}
	c := got.Items[0]
	if c.ID != 3 || c.Topic != "api gateway" || c.Claim != "decision" || c.Origin != "hook" {
		t.Errorf("card identity = %+v", c)
	}
	if c.Confidence != 0.8 || c.Tags != "adr" || c.RecallScore != 12 || c.ReadCount != 5 {
		t.Errorf("card metrics = %+v", c)
	}
	if c.LastRecalledAt != "12-15" {
		t.Errorf("last recalled = %q, want 12-15", c.LastRecalledAt)
	}
	if got.Total != 1 || got.Truncated {
		t.Errorf("total = %d truncated = %v", got.Total, got.Truncated)
	}
	if !strings.Contains(listSQL, "FROM active_knowledge") {
		t.Errorf("list SQL not on active_knowledge view: %q", listSQL)
	}
	if !strings.Contains(listSQL, "ORDER BY COALESCE(re.cnt, 0) DESC") {
		t.Errorf("list SQL missing recall ordering: %q", listSQL)
	}
}

func TestBuildKnowledgeListTruncated(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "count(*) FROM active_knowledge") {
			return [][]any{{int64(5)}}, nil
		}
		if len(args) != 1 || args[0] != 3 {
			t.Errorf("list args = %v, want [3]", args)
		}
		return [][]any{knowledgeListRow(1), knowledgeListRow(2), knowledgeListRow(3)}, nil
	})
	got, err := BuildKnowledgeList(context.Background(), nil, 3)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got.Items) != 3 {
		t.Fatalf("items len = %d, want 3", len(got.Items))
	}
	if got.Total != 5 {
		t.Fatalf("total = %d, want 5", got.Total)
	}
	if !got.Truncated {
		t.Fatalf("truncated = false, want true")
	}
}

func TestBuildKnowledgeListQueryError(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		return nil, errors.New("store down")
	})
	if _, err := BuildKnowledgeList(context.Background(), nil, 50); err == nil {
		t.Fatalf("err = nil, want store failure")
	}
}

func TestBuildKnowledgeDetailNotFound(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		return nil, nil
	})
	got, ok := BuildKnowledgeDetail(context.Background(), nil, 999)
	if ok {
		t.Fatalf("ok = true, want false")
	}
	if got.Card.ID != 0 || got.Content != "" || got.Links != nil || got.SupersededBy != 0 {
		t.Fatalf("zero value expected: %+v", got)
	}
}

func TestBuildKnowledgeDetailQueryError(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		return nil, errors.New("store down")
	})
	if _, ok := BuildKnowledgeDetail(context.Background(), nil, 3); ok {
		t.Fatalf("ok = true, want false on store failure")
	}
}

func TestBuildKnowledgeDetailMasked(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "knowledge_links") {
			return nil, nil
		}
		return [][]any{knowledgeDetailRow(3,
			"secret token ghp_0123456789abcdefghijklmnopqrst in content", nil)}, nil
	})
	got, ok := BuildKnowledgeDetail(context.Background(), nil, 3)
	if !ok {
		t.Fatalf("ok = false, want true")
	}
	if strings.Contains(got.Content, "ghp_0123456789") {
		t.Fatalf("raw github token leaked: %q", got.Content)
	}
	if !strings.Contains(got.Content, "[REDACTED:github-token]") {
		t.Fatalf("masked marker missing: %q", got.Content)
	}
}

func TestBuildKnowledgeDetailMapping(t *testing.T) {
	var linkSQL, detailSQL string
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "knowledge_links") {
			linkSQL = sql
			if len(args) != 1 || args[0] != 3 {
				t.Errorf("link args = %v, want [3]", args)
			}
			return [][]any{{"related", int64(7), "gateway"}}, nil
		}
		detailSQL = sql
		return [][]any{knowledgeDetailRow(3,
			"The gateway retries idempotent POSTs twice.", nil)}, nil
	})
	got, ok := BuildKnowledgeDetail(context.Background(), nil, 3)
	if !ok {
		t.Fatalf("ok = false, want true")
	}
	if got.Card.ID != 3 || got.Card.Topic != "api gateway" || got.Card.Claim != "decision" {
		t.Errorf("card identity = %+v", got.Card)
	}
	if got.Card.Confidence != 0.8 || got.Card.RecallScore != 12 || got.Card.ReadCount != 5 {
		t.Errorf("card metrics = %+v", got.Card)
	}
	if got.Card.LastRecalledAt != "12-15" {
		t.Errorf("last recalled = %q, want 12-15", got.Card.LastRecalledAt)
	}
	if got.Content != "The gateway retries idempotent POSTs twice." {
		t.Errorf("content = %q", got.Content)
	}
	if len(got.Links) != 1 {
		t.Fatalf("links len = %d, want 1", len(got.Links))
	}
	want := KnowledgeLink{Rel: "related", ID: 7, Topic: "gateway"}
	if got.Links[0] != want {
		t.Errorf("link = %+v, want %+v", got.Links[0], want)
	}
	if got.SupersededBy != 0 {
		t.Errorf("superseded_by = %d, want 0", got.SupersededBy)
	}
	if !strings.Contains(linkSQL, "knowledge_links") {
		t.Errorf("link SQL not on knowledge_links: %q", linkSQL)
	}
	if !strings.Contains(detailSQL, "to_char(re.last_at, 'MM-DD')") {
		t.Errorf("detail SQL missing to_char MM-DD formatting: %q", detailSQL)
	}
	if strings.Contains(detailSQL, "last_recalled_at::text") {
		t.Errorf("detail SQL still casts raw timestamp text: %q", detailSQL)
	}
}

func TestBuildKnowledgeDetailSuperseded(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "knowledge_links") {
			return nil, nil
		}
		return [][]any{knowledgeDetailRow(3, "superseded body", int64(9))}, nil
	})
	got, ok := BuildKnowledgeDetail(context.Background(), nil, 3)
	if !ok {
		t.Fatalf("ok = false, want true")
	}
	if got.SupersededBy != 9 {
		t.Fatalf("superseded_by = %d, want 9", got.SupersededBy)
	}
}

func TestBuildKnowledgeDetailLinksFailure(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "knowledge_links") {
			return nil, errors.New("links down")
		}
		return [][]any{knowledgeDetailRow(3, "body", nil)}, nil
	})
	got, ok := BuildKnowledgeDetail(context.Background(), nil, 3)
	if !ok {
		t.Fatalf("ok = false, want true with empty links")
	}
	if len(got.Links) != 0 {
		t.Fatalf("links len = %d, want 0", len(got.Links))
	}
}

func TestBuildKnowledgeListRecallScoreInt32(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "count(*) FROM active_knowledge") {
			return [][]any{{int64(1)}}, nil
		}
		return [][]any{{int32(3), "api gateway", "decision", "hook", float64(0.8), "adr", int32(12), int32(5), nil}}, nil
	})
	got, err := BuildKnowledgeList(context.Background(), nil, 50)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got.Items) != 1 {
		t.Fatalf("items len = %d, want 1", len(got.Items))
	}
	if got.Items[0].RecallScore != 12 {
		t.Errorf("recall score = %v, want 12", got.Items[0].RecallScore)
	}
	if got.Items[0].ReadCount != 5 {
		t.Errorf("read count = %d, want 5", got.Items[0].ReadCount)
	}
}

func TestBuildKnowledgeListLastRecalledSQLFormat(t *testing.T) {
	var listSQL string
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "count(*) FROM active_knowledge") {
			return [][]any{{int64(1)}}, nil
		}
		listSQL = sql
		return [][]any{{int64(3), "api gateway", "decision", "hook", 0.8, "adr", int64(12), int64(5), "12-15"}}, nil
	})
	got, err := BuildKnowledgeList(context.Background(), nil, 50)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got.Items) != 1 {
		t.Fatalf("items len = %d, want 1", len(got.Items))
	}
	if got.Items[0].LastRecalledAt != "12-15" {
		t.Errorf("last recalled = %q, want 12-15", got.Items[0].LastRecalledAt)
	}
	if !strings.Contains(listSQL, "to_char(re.last_at, 'MM-DD')") {
		t.Errorf("list SQL missing to_char MM-DD formatting: %q", listSQL)
	}
	if strings.Contains(listSQL, "last_recalled_at::text") {
		t.Errorf("list SQL still casts raw timestamp text: %q", listSQL)
	}
}

func TestBuildKnowledgeListLastRecalledSecretMasked(t *testing.T) {
	stubKnowledgeQueries(t, func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "count(*) FROM active_knowledge") {
			return [][]any{{int64(1)}}, nil
		}
		return [][]any{{int64(3), "api gateway", "decision", "hook", 0.8, "adr", int64(12), int64(5),
			"2026-12-15 09:00:00+09 ghp_0123456789abcdefghijklmnopqrst"}}, nil
	})
	got, err := BuildKnowledgeList(context.Background(), nil, 50)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got.Items) != 1 {
		t.Fatalf("items len = %d, want 1", len(got.Items))
	}
	lr := got.Items[0].LastRecalledAt
	if lr == "12-15" {
		t.Fatalf("last recalled = MM-DD, want masked raw string")
	}
	if strings.Contains(lr, "ghp_0123456789") {
		t.Fatalf("raw github token leaked: %q", lr)
	}
	if !strings.Contains(lr, "[REDACTED:github-token]") {
		t.Fatalf("masked marker missing: %q", lr)
	}
}

func TestKnowledgeSQLUsesRecallEventsAggregate(t *testing.T) {
	for name, sql := range map[string]string{
		"list":   knowledgeListSQL,
		"detail": knowledgeDetailSQL,
	} {
		if !strings.Contains(sql, knowledge.RecallAggregateSQL) {
			t.Errorf("%s SQL not joined via RecallAggregateSQL: %q", name, sql)
		}
		if !strings.Contains(sql, "re.knowledge_id = ak.id") {
			t.Errorf("%s SQL missing recall_events join on active_knowledge: %q", name, sql)
		}
	}
}

func TestKnowledgeSQLNoDirectRecallColumns(t *testing.T) {
	for name, sql := range map[string]string{
		"list":   knowledgeListSQL,
		"detail": knowledgeDetailSQL,
	} {
		if strings.Contains(sql, "k.recall_score") {
			t.Errorf("%s SQL references k.recall_score (knowledge table has no such column): %q", name, sql)
		}
		if strings.Contains(sql, "k.last_recalled_at") {
			t.Errorf("%s SQL references k.last_recalled_at (knowledge table has no such column): %q", name, sql)
		}
	}
}
