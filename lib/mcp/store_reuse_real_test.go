package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/synuns/flint/internal/testengine"
	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/wire"
)

func realDBLock(t *testing.T) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(os.TempDir(), "flint-drill.lock"),
		os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		t.Fatalf("잠금 파일: %v", err)
	}
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	if err != nil {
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
		_, err := st.Query(context.Background(), "SELECT 1")
		if err != nil {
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

type realRepoStore struct {
	*db.Repo
	pool *pgxpool.Pool
}

func (s realRepoStore) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

func (s realRepoStore) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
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

func (realRepoStore) Close() {}

func (s realRepoStore) DupRowByHash(ctx context.Context, hash string) (knowledge.DupMeta, bool, error) {
	id, topic, state, exists, err := s.Repo.DupRowByHash(ctx, hash)
	return knowledge.DupMeta{ID: id, Topic: topic, State: state}, exists, err
}

var _ wire.Store = realRepoStore{}

func TestMCPCapabilityRoundtripRealSlow(t *testing.T) {
	dsn := realTestDSN(t)
	realDBLock(t)
	resetStoreCache(t)

	ctx := context.Background()
	repo, err := db.NewRepo(ctx, dsn)
	if err != nil {
		t.Skipf("real store unavailable: %v", err)
	}
	t.Cleanup(repo.Close)
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		t.Skipf("real pool unavailable: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := repo.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st := realRepoStore{Repo: repo, pool: pool}

	uniq := fmt.Sprintf("demo mcp wrapper slow %d", time.Now().UnixNano())
	cleanup := func() {
		_, _ = st.Query(ctx, `DELETE FROM knowledge WHERE topic = $1`, uniq)
	}
	cleanup()
	t.Cleanup(cleanup)

	prevSupply, prevRun := storeSupply, runWithStoreFn
	Configure(Config{
		OpenStore: func() (wire.Store, error) { return st, nil },
		RunWithStore: func(args []string, stdin io.Reader, stdout io.Writer, st wire.Store) int {
			return wire.Run(args, stdin, stdout, func(ctx context.Context, dsn string) (wire.Store, error) {
				return st, nil
			})
		},
	})
	t.Cleanup(func() { storeSupply, runWithStoreFn = prevSupply, prevRun })

	payload := map[string]any{
		"topic": uniq, "summary": "합성 데모 slow 본문 — 래퍼 실경로 회귀", "confidence": 0.1,
		"claim": "event",
	}

	out, code := DispatchTool("flint_write", map[string]any{"kind": "knowledge", "payload": payload})
	if code != 0 || !strings.Contains(out, `"status":"committed"`) || !strings.Contains(out, `"state":"pending"`) {
		t.Fatalf("① write code=%d out=%q, want committed/pending", code, out)
	}
	var committed struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &committed); err != nil || committed.ID == 0 {
		t.Fatalf("① write 응답 id 파싱 실패: %v (%s)", err, out)
	}
	id := committed.ID

	out, code = DispatchTool("flint_approve", map[string]any{"id": id})
	if code != 3 || !strings.Contains(out, `"error":"usage"`) || !strings.Contains(out, "--claim") {
		t.Fatalf("② claim 게이트 code=%d out=%q, want exit 3+--claim 유도", code, out)
	}
	rows, err := st.Query(ctx, `SELECT status FROM knowledge WHERE id = $1`, id)
	if err != nil || len(rows) != 1 || fmt.Sprint(rows[0][0]) != "pending" {
		t.Fatalf("② 게이트 미적용: %v (%v)", rows, err)
	}

	out, code = runCall([]string{"approve", "--id", strconv.Itoa(id), "--claim", "decision"}, strings.NewReader(""))
	if code != 0 || !strings.Contains(out, `"status":"approved"`) || !strings.Contains(out, fmt.Sprintf(`"id":%d`, id)) {
		t.Fatalf("② approve(--claim) code=%d out=%q, want approved id=%d", code, out, id)
	}
	rows, err = st.Query(ctx, `SELECT status FROM knowledge WHERE id = $1`, id)
	if err != nil || len(rows) != 1 || fmt.Sprint(rows[0][0]) != "active" {
		t.Fatalf("② 승격 미반영: %v (%v)", rows, err)
	}

	out, code = DispatchTool("flint_write", map[string]any{"kind": "knowledge", "payload": payload})
	if code != 0 {
		t.Fatalf("③ 재전송 code=%d out=%q, want 0", code, out)
	}
	for _, want := range []string{`"status":"duplicate"`, fmt.Sprintf(`"id":%d`, id), `"topic":` + jsonStr(t, uniq), `"state":"active"`} {
		if !strings.Contains(out, want) {
			t.Errorf("③ duplicate 응답에 %s 누락: %q", want, out)
		}
	}

	before := countReadEvents(t, st, ctx)
	out, code = DispatchTool("flint_read", map[string]any{"query": uniq})
	if code != 0 {
		t.Fatalf("④ read code=%d out=%q, want 0", code, out)
	}
	after := countReadEvents(t, st, ctx)
	if after <= before {
		t.Fatalf("④ read_events source=mcp 미증가: before=%d after=%d (래퍼가 RecordReadEvent 차단)", before, after)
	}
}

func countReadEvents(t *testing.T, st interface {
	Query(ctx context.Context, sql string, args ...any) ([][]any, error)
}, ctx context.Context) int {
	t.Helper()
	rows, err := st.Query(ctx, `SELECT count(*) FROM read_events WHERE source = 'mcp'`)
	if err != nil || len(rows) != 1 {
		t.Fatalf("read_events 조회 실패: %v (%v)", rows, err)
	}
	n := 0
	if _, err := fmt.Sscan(fmt.Sprint(rows[0][0]), &n); err != nil {
		t.Fatalf("count 파싱 실패: %v", err)
	}
	return n
}

func jsonStr(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}
