package mcp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"

	"github.com/synuns/flint/lib/wire"
)

type reuseFake struct {
	wire.HistoryStubs
	mu      sync.Mutex
	queries int
	closed  int
}

func (f *reuseFake) Migrate(ctx context.Context) error { return nil }
func (f *reuseFake) InsertBatch(ctx context.Context, r []map[string]any) ([]int, error) {
	return nil, nil
}
func (f *reuseFake) ExistsHash(ctx context.Context, hash string) (bool, error) {
	return false, nil
}
func (f *reuseFake) ExistsProject(ctx context.Context, name string) (bool, error) {
	return false, nil
}
func (f *reuseFake) Commit(ctx context.Context, msg string) (string, error) {
	return "abc123", nil
}
func (f *reuseFake) Ping(ctx context.Context) error { return nil }

func (f *reuseFake) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
	f.mu.Lock()
	f.queries++
	f.mu.Unlock()
	return nil, nil
}

func (f *reuseFake) Close() {
	f.mu.Lock()
	f.closed++
	f.mu.Unlock()
}

var _ wire.Store = (*reuseFake)(nil)

func resetStoreCache(t *testing.T) {
	t.Helper()
	storeMu.Lock()
	cachedStore = nil
	storeMu.Unlock()
	t.Cleanup(func() {
		storeMu.Lock()
		cachedStore = nil
		storeMu.Unlock()
	})
}

func installRunWithStore(t *testing.T, out string, code int) *[]wire.Store {
	t.Helper()
	var got []wire.Store
	var mu sync.Mutex
	prev := runWithStoreFn
	runWithStoreFn = func(args []string, stdin io.Reader, stdout io.Writer, st wire.Store) int {
		mu.Lock()
		got = append(got, st)
		mu.Unlock()
		fmt.Fprint(stdout, out)
		return code
	}
	t.Cleanup(func() { runWithStoreFn = prev })
	return &got
}

func TestRunWithStoreReusesInjection(t *testing.T) {
	resetStoreCache(t)
	f := &reuseFake{}
	prevSupply := storeSupply
	storeSupply = func() (wire.Store, error) { return f, nil }
	t.Cleanup(func() { storeSupply = prevSupply })
	prevRun := runWithStoreFn
	runWithStoreFn = func(args []string, stdin io.Reader, stdout io.Writer, st wire.Store) int {
		if st == nil {
			t.Error("주입 store 누락(nil)")
			return 1
		}
		if _, err := st.Query(context.Background(), "SELECT 1"); err != nil {
			t.Errorf("주입 store Query 실패: %v", err)
		}
		return 0
	}
	t.Cleanup(func() { runWithStoreFn = prevRun })
	for i := 0; i < 2; i++ {
		if out, code := DispatchTool("flint_hot", nil); code != 0 || out != "" {
			t.Fatalf("호출 %d: out=%q code=%d", i, out, code)
		}
	}
	f.mu.Lock()
	q, c := f.queries, f.closed
	f.mu.Unlock()
	if q == 0 {
		t.Fatal("주입 store 미사용 — Query 도달 없음")
	}
	if c != 0 {
		t.Fatalf("주입 store Close 호출됨(%d회) — 서버 수명 위반", c)
	}
}

func TestDispatchToolReusesServerStore(t *testing.T) {
	t.Run("two_calls_one_open", func(t *testing.T) {
		resetStoreCache(t)
		f := &reuseFake{}
		var opens int
		prevSupply := storeSupply
		storeSupply = func() (wire.Store, error) {
			opens++
			return f, nil
		}
		t.Cleanup(func() { storeSupply = prevSupply })
		got := installRunWithStore(t, `{"ok":true}`, 0)
		for i := 0; i < 2; i++ {
			out, code := DispatchTool("flint_hot", nil)
			if code != 0 || out != `{"ok":true}` {
				t.Fatalf("호출 %d: out=%q code=%d", i, out, code)
			}
		}
		if opens != 1 {
			t.Fatalf("supply(open) %d회, want 1 — 캐시 재사용 안 됨", opens)
		}
		if len(*got) != 2 || (*got)[0] != (*got)[1] {
			t.Fatalf("주입 store 불일치 — 같은 서버 수명 store여야 함 (len=%d)", len(*got))
		}
	})
	t.Run("concurrent_calls_single_open", func(t *testing.T) {
		resetStoreCache(t)
		f := &reuseFake{}
		var opens int32
		var opensMu sync.Mutex
		prevSupply := storeSupply
		storeSupply = func() (wire.Store, error) {
			opensMu.Lock()
			opens++
			opensMu.Unlock()
			return f, nil
		}
		t.Cleanup(func() { storeSupply = prevSupply })
		installRunWithStore(t, `{"ok":true}`, 0)
		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				DispatchTool("flint_hot", nil)
			}()
		}
		wg.Wait()
		if opens != 1 {
			t.Fatalf("동시 경합 시 open %d회, want 1(mutex 가드)", opens)
		}
	})
	t.Run("supply_failure_nil_fallback", func(t *testing.T) {
		resetStoreCache(t)
		prevSupply := storeSupply
		storeSupply = func() (wire.Store, error) { return nil, errors.New("db down") }
		t.Cleanup(func() { storeSupply = prevSupply })
		got := installRunWithStore(t, `{"ok":true}`, 0)
		out, code := DispatchTool("flint_hot", nil)
		if code != 0 || out != `{"ok":true}` {
			t.Fatalf("폴백 경로 미실행: out=%q code=%d", out, code)
		}
		if len(*got) != 1 || (*got)[0] != nil {
			t.Fatalf("supply 실패 시 nil 주입 폴백이어야 함 (got=%v)", *got)
		}
	})
}

func TestDispatchUnwiredExplicitError(t *testing.T) {
	resetStoreCache(t)
	prevSupply := storeSupply
	prevRun := runWithStoreFn
	storeSupply, runWithStoreFn = nil, nil
	t.Cleanup(func() { storeSupply, runWithStoreFn = prevSupply, prevRun })
	out, code := DispatchTool("flint_read", map[string]any{"query": "q"})
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	want := `{"error":"mcp wiring missing","expect":"Configure(Config{OpenStore, RunWithStore})"}`
	if out != want {
		t.Fatalf("out = %q, want %q", out, want)
	}
}
