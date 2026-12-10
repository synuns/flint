package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

func (f *fakeStore) Counts(ctx context.Context) (db.Counts, error) {
	return db.Counts{}, nil
}

func (f *fakeStore) DupGroups(ctx context.Context, limit int) ([]db.DupGroup, error) {
	return nil, nil
}

func (f *fakeStore) Invalidate(ctx context.Context, ids []int, reason string) (int64, error) {
	f.invalidated = append(f.invalidated, ids)
	return int64(len(ids)), nil
}

func (f *fakeStore) Supersede(ctx context.Context, oldID, newID int, at time.Time) (int64, error) {
	f.superseded = append(f.superseded, [2]int{oldID, newID})
	return 1, nil
}

func (f *fakeStore) PruneInvalidated(ctx context.Context, before time.Time) (int64, error) {
	return 0, nil
}

func (f *fakeStore) PruneRecallEvents(ctx context.Context, before time.Time) (int64, error) {
	return 0, nil
}

func (f *fakeStore) Merge(ctx context.Context, fromID, toID int) error {
	return nil
}

func maintainQueryFn(oldStatus string, newValidAt any, foundIDs []int) func(string, ...any) ([][]any, error) {
	return func(sql string, args ...any) ([][]any, error) {
		switch {
		case strings.Contains(sql, "SELECT (SELECT status FROM knowledge"):
			return [][]any{{oldStatus, newValidAt}}, nil
		case strings.Contains(sql, "WITH RECURSIVE"):
			return [][]any{{false, false}}, nil
		case strings.Contains(sql, "SELECT id FROM knowledge WHERE id = ANY($1)"):
			rows := make([][]any, 0, len(foundIDs))
			for _, id := range foundIDs {
				rows = append(rows, []any{id})
			}
			return rows, nil
		default:
			return nil, nil
		}
	}
}

func TestServeMaintainSupersedeHandler(t *testing.T) {
	fs := &fakeStore{queryFn: maintainQueryFn("active", time.Now().UTC(), nil)}
	s := NewServeServer(func(ctx context.Context) (wire.Store, error) { return fs, nil }, 7, 17621)
	if s.err != nil {
		t.Fatalf("NewServeServer: %v", s.err)
	}
	t.Cleanup(s.Close)
	h := s.Handler()

	post := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/maintain/supersede", strings.NewReader(body))
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := post(`{"old":3,"by":9}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("supersede status = %d, want 200 — body %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("supersede body not JSON: %v", err)
	}
	if payload["ok"] != true || payload["old"] != float64(3) || payload["by"] != float64(9) {
		t.Fatalf("supersede payload = %v, want ok:true old:3 by:9", payload)
	}
	if len(fs.superseded) != 1 || fs.superseded[0] != [2]int{3, 9} {
		t.Fatalf("superseded = %v, want [[3 9]] — store Supersede not called", fs.superseded)
	}

	if rec := post(`{"old":0,"by":9}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("zero old status = %d, want 400", rec.Code)
	}
	if rec := post(`{"old":4,"by":4}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("same pair status = %d, want 400", rec.Code)
	}

	fs.queryFn = maintainQueryFn("active", nil, nil)
	if rec := post(`{"old":3,"by":9}`); rec.Code != http.StatusNotFound {
		t.Fatalf("missing NEW status = %d, want 404 — body %s", rec.Code, rec.Body.String())
	}

	fs.queryFn = maintainQueryFn("invalidated", time.Now().UTC(), nil)
	if rec := post(`{"old":3,"by":9}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("inactive OLD status = %d, want 400 — body %s", rec.Code, rec.Body.String())
	}
}

func TestServeMaintainPruneHandler(t *testing.T) {
	fs := &fakeStore{queryFn: maintainQueryFn("active", nil, []int{5, 6})}
	s := NewServeServer(func(ctx context.Context) (wire.Store, error) { return fs, nil }, 7, 17622)
	if s.err != nil {
		t.Fatalf("NewServeServer: %v", s.err)
	}
	t.Cleanup(s.Close)
	h := s.Handler()

	post := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/maintain/prune", strings.NewReader(body))
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := post(`{"ids":[5,6]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("prune status = %d, want 200 — body %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("prune body not JSON: %v", err)
	}
	if payload["ok"] != true {
		t.Fatalf("prune payload = %v, want ok:true", payload)
	}
	if len(fs.invalidated) != 1 || len(fs.invalidated[0]) != 2 || fs.invalidated[0][0] != 5 || fs.invalidated[0][1] != 6 {
		t.Fatalf("invalidated = %v, want [[5 6]] — store Invalidate not called", fs.invalidated)
	}

	if rec := post(`{"ids":[]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty ids status = %d, want 400", rec.Code)
	}
	if rec := post(`{"ids":[5,-1]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("negative id status = %d, want 400", rec.Code)
	}

	fs.queryFn = maintainQueryFn("active", nil, nil)
	if rec := post(`{"ids":[5,6]}`); rec.Code != http.StatusNotFound {
		t.Fatalf("nonexistent ids status = %d, want 404 — body %s", rec.Code, rec.Body.String())
	}
}
