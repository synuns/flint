package ops

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVolclassChannelsHaveCallers(t *testing.T) {
	if got := SuggestVolClassForSource("anything", "", "human"); got != VolClassImmutable {
		t.Fatalf("source=human: %q, want %q", got, VolClassImmutable)
	}
	if got := SuggestVolClassForSource("anything", "", "correction"); got != VolClassImmutable {
		t.Fatalf("source=correction: %q, want %q", got, VolClassImmutable)
	}
	if got := SuggestVolClassForSource("tool version", "", "vault"); got != VolClassVolatile {
		t.Fatalf("source=vault: %q, want keyword fallback %q", got, VolClassVolatile)
	}
	if got := SuggestVolClassForSource("tool version", "", "import:/tmp/notes.md"); got != VolClassVolatile {
		t.Fatalf("source=import:path: %q, want keyword fallback %q", got, VolClassVolatile)
	}
}

func (f *fakeMaintStore) Reaffirm(ctx context.Context, ids []int) (int64, error) {
	return int64(len(ids)), nil
}

func TestMaintainBranches(t *testing.T) {
	shortRetry(t)
	t.Run("supersede old not active refused", func(t *testing.T) {
		f := &fakeMaintStore{fakeStore: &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
			if strings.Contains(sql, "SELECT (SELECT status FROM knowledge") {
				return [][]any{{"pending", time.Now().Add(-time.Hour)}}, nil
			}
			return nil, nil
		}}}
		out, code := runMaintainArgs(t, f, "--supersede", "3", "--by", "7")
		if code != 1 {
			t.Fatalf("exit=%d want 1, out=%s", code, out)
		}
		if !strings.Contains(out, "not active") {
			t.Fatalf("diagnostic=%q want not-active refusal", out)
		}
	})
	t.Run("reaffirm not active refused", func(t *testing.T) {
		f := &fakeMaintStore{fakeStore: &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
			if strings.Contains(sql, "SELECT id, status FROM knowledge WHERE id = ANY($1)") {
				return [][]any{{3, "pending"}}, nil
			}
			return nil, nil
		}}}
		out, code := runMaintainArgs(t, f, "--reaffirm", "--id", "3", "--yes")
		if code != 1 {
			t.Fatalf("exit=%d want 1, out=%s", code, out)
		}
		if !strings.Contains(out, "not active") {
			t.Fatalf("diagnostic=%q want not-active refusal", out)
		}
	})
	for _, name := range []string{"maintain_supersede.go", "maintain_recall.go"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		src := string(b)
		if strings.Contains(src, `== "active"`) || strings.Contains(src, `!= "active"`) {
			t.Errorf("%s: status literal comparison remains — use store.StatusActive", name)
		}
	}
}

func TestAdminStatusConsts(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "db", "admin.go"))
	if err != nil {
		t.Fatalf("read admin.go: %v", err)
	}
	src := string(b)
	for _, lit := range []string{`== "active"`, `!= "active"`, `== "invalidated"`} {
		if strings.Contains(src, lit) {
			t.Errorf("admin.go keeps status literal %s — use store.Status* consts", lit)
		}
	}
	for _, want := range []string{"store.StatusActive", "store.StatusInvalidated"} {
		if !strings.Contains(src, want) {
			t.Errorf("admin.go missing %s", want)
		}
	}
}
