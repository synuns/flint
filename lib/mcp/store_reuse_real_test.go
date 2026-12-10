package mcp

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/synuns/flint/internal/testengine"
	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

func realDBLock(t *testing.T) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(os.TempDir(), "flint-drill.lock"),
		os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		t.Fatalf("잠금 파일: %v", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		t.Fatalf("flock: %v", err)
	}
	t.Cleanup(func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	})
}

func realTestDSN(t *testing.T) string {
	t.Helper()
	if err := testengine.EnsureEngine(context.Background()); err != nil {
		t.Skipf("전용 테스트 엔진 기동 불가: %v", err)
	}
	return testengine.ResolveDSN()
}

type realPoolStore struct {
	wire.HistoryStubs
	pool *pgxpool.Pool
	mu   sync.Mutex
}

func (s *realPoolStore) Migrate(ctx context.Context) error { return nil }
func (s *realPoolStore) InsertBatch(ctx context.Context, r []map[string]any) ([]int, error) {
	return nil, nil
}
func (s *realPoolStore) ExistsHash(ctx context.Context, hash string) (bool, error) {
	return false, nil
}
func (s *realPoolStore) ExistsProject(ctx context.Context, name string) (bool, error) {
	return false, nil
}
func (s *realPoolStore) Commit(ctx context.Context, msg string) (string, error) {
	return "abc123", nil
}
func (s *realPoolStore) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }
func (s *realPoolStore) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pool.Close()
}

func (s *realPoolStore) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][]any
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		out = append(out, vals)
	}
	return out, rows.Err()
}

var _ wire.Store = (*realPoolStore)(nil)

func TestServerStoreRealReuseSlow(t *testing.T) {
	if os.Getenv("SUPERLITE_REAL") != "1" {
		t.Skip("SUPERLITE_REAL=1 필요")
	}
	dsn := realTestDSN(t)
	realDBLock(t)
	pool, err := db.Connect(context.Background(), dsn)
	if err != nil {
		t.Skipf("real db unavailable: %v", err)
	}
	f := &realPoolStore{pool: pool}
	t.Cleanup(f.Close)
	if err := f.Ping(context.Background()); err != nil {
		t.Skipf("ping: %v", err)
	}

	resetStoreCache(t)
	var opens int
	prevSupply := storeSupply
	storeSupply = func() (wire.Store, error) {
		opens++
		return f, nil
	}
	t.Cleanup(func() { storeSupply = prevSupply })
	prevRun := runWithStoreFn
	runWithStoreFn = func(args []string, stdin io.Reader, stdout io.Writer, st wire.Store) int {
		if _, err := st.Query(context.Background(), "SELECT 1"); err != nil {
			t.Errorf("실DB Query 실패: %v", err)
		}
		return 0
	}
	t.Cleanup(func() { runWithStoreFn = prevRun })

	for i := 0; i < 2; i++ {
		if _, code := DispatchTool("flint_hot", nil); code != 0 {
			t.Fatalf("호출 %d: code=%d", i, code)
		}
	}
	if opens != 1 {
		t.Fatalf("supply(open) %d회, want 1 — 실DB 캐시 재사용 안 됨", opens)
	}
}
