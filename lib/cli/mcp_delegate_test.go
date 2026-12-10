package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/mcp"
	"github.com/synuns/flint/lib/wire"
)

type capStore struct {
	wire.HistoryStubs
	existsHash bool
	dupMeta    knowledge.DupMeta
	approved   []int
	readEvents []db.ReadEvent
	usage      []string
	commits    int
}

func (f *capStore) Migrate(ctx context.Context) error { return nil }
func (f *capStore) InsertBatch(ctx context.Context, r []map[string]any) ([]int, error) {
	return []int{5}, nil
}
func (f *capStore) ExistsHash(ctx context.Context, hash string) (bool, error) {
	return f.existsHash, nil
}
func (f *capStore) ExistsProject(ctx context.Context, name string) (bool, error) {
	return false, nil
}
func (f *capStore) Commit(ctx context.Context, msg string) (string, error) {
	f.commits++
	return "abc123", nil
}
func (f *capStore) Ping(ctx context.Context) error { return nil }
func (f *capStore) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
	return nil, nil
}
func (f *capStore) Close() {}

func (f *capStore) Approve(ctx context.Context, id int, claim string) error {
	f.approved = append(f.approved, id)
	return nil
}
func (f *capStore) DupRowByHash(ctx context.Context, hash string) (knowledge.DupMeta, bool, error) {
	return f.dupMeta, f.existsHash, nil
}
func (f *capStore) DupIDByHash(ctx context.Context, hash string) (int, bool, error) {
	return f.dupMeta.ID, f.existsHash, nil
}
func (f *capStore) RecordUsage(ctx context.Context, kind, source string) error {
	f.usage = append(f.usage, kind+"/"+source)
	return nil
}
func (f *capStore) RecordReadEvent(ctx context.Context, ev db.ReadEvent) error {
	f.readEvents = append(f.readEvents, ev)
	return nil
}

var _ wire.Store = (*capStore)(nil)

func injectDelegateStore(t *testing.T, st wire.Store) {
	t.Helper()
	mcp.Configure(mcp.Config{
		Version: VersionString(),
		RunWithStore: func(args []string, stdin io.Reader, stdout io.Writer, _ wire.Store) int {
			return RunWithStore(args, stdin, stdout, st)
		},
		OpenStore: func() (wire.Store, error) { return nil, nil },
	})
}

func TestRunDelegatesToRunWithStore(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"help", []string{"help"}},
		{"no_args", nil},
		{"unknown", []string{"no-such-cmd"}},
	}
	for _, tc := range cases {
		t.Run(tc.name+"_equivalent", func(t *testing.T) {
			var a, b bytes.Buffer
			ca := Run(tc.args, strings.NewReader(""), &a)
			cb := RunWithStore(tc.args, strings.NewReader(""), &b, nil)
			if ca != cb {
				t.Fatalf("exit Run=%d RunWithStore(nil)=%d — 불일치", ca, cb)
			}
			if a.String() != b.String() {
				t.Fatalf("출력 불일치: Run=%q RunWithStore=%q", a.String(), b.String())
			}
		})
	}
	t.Run("server_down_exit2_both", func(t *testing.T) {
		t.Setenv("FLINT_DSN", "postgres://flint:flint@127.0.0.1:1/flint?sslmode=disable")
		var a, b bytes.Buffer
		ca := Run([]string{"hot"}, strings.NewReader(""), &a)
		cb := RunWithStore([]string{"hot"}, strings.NewReader(""), &b, nil)
		if ca != 2 || cb != 2 {
			t.Fatalf("exit Run=%d RunWithStore=%d, want 2/2(server_down)", ca, cb)
		}
		if a.String() != b.String() {
			t.Fatalf("서버다운 출력 불일치: %q vs %q", a.String(), b.String())
		}
		if strings.TrimSpace(a.String()) != `{"error":"server_down"}` {
			t.Fatalf("server_down 한 줄 JSON 계약: %q", a.String())
		}
	})
}

func TestDispatchApprovePromotesViaServerStore(t *testing.T) {
	f := &capStore{}
	injectDelegateStore(t, f)
	out, code := mcp.DispatchTool("flint_approve", map[string]any{"id": 7})
	if code != 0 {
		t.Fatalf("code = %d, want 0; out=%s", code, out)
	}
	if out != `{"status":"approved","id":7}` {
		t.Fatalf("out = %q, want approved JSON", out)
	}
	if len(f.approved) != 1 || f.approved[0] != 7 {
		t.Fatalf("Approve 위임 미도달: %v", f.approved)
	}
}

func TestDispatchWriteDuplicateEchoesMetaViaServerStore(t *testing.T) {
	f := &capStore{}
	injectDelegateStore(t, f)
	payload := map[string]any{
		"topic": "demo mcp wrapper", "summary": "합성 데모 — 래퍼 위임 회귀", "confidence": 0.9,
	}
	out, code := mcp.DispatchTool("flint_write", map[string]any{"kind": "knowledge", "payload": payload})
	if code != 0 || !strings.Contains(out, `"status":"committed"`) {
		t.Fatalf("1회차 code=%d out=%q, want committed", code, out)
	}
	f.existsHash = true
	f.dupMeta = knowledge.DupMeta{ID: 5, Topic: "demo mcp wrapper", State: "active"}
	out, code = mcp.DispatchTool("flint_write", map[string]any{"kind": "knowledge", "payload": payload})
	if code != 0 {
		t.Fatalf("2회차 code=%d, want 0; out=%s", code, out)
	}
	for _, want := range []string{`"status":"duplicate"`, `"id":5`, `"topic":"demo mcp wrapper"`, `"state":"active"`} {
		if !strings.Contains(out, want) {
			t.Errorf("duplicate 응답에 %s 누락: %q", want, out)
		}
	}
}

func TestDispatchReadRecordsReadEventSourceMCP(t *testing.T) {
	f := &capStore{}
	injectDelegateStore(t, f)
	out, code := mcp.DispatchTool("flint_read", map[string]any{"query": "demo"})
	if code != 0 {
		t.Fatalf("code = %d, want 0; out=%s", code, out)
	}
	if len(f.readEvents) != 1 {
		t.Fatalf("RecordReadEvent 위임 미도달: %d건", len(f.readEvents))
	}
	if got := f.readEvents[0].Source; got != "mcp" {
		t.Fatalf("read_events.source = %q, want mcp", got)
	}
}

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

func TestMCPCapabilityRoundtripRealSlow(t *testing.T) {
	dsn, real := seamRealDSN()
	if !real {
		t.Skip("SUPERLITE_REAL=1일 때만 실DB 위임 라운드트립")
	}
	realDBLock(t)
	t.Setenv("FLINT_DSN", dsn)

	ctx := context.Background()
	st, err := OpenServerStore()
	if err != nil {
		t.Skipf("real store unavailable: %v", err)
	}
	t.Cleanup(st.Close)
	injectDelegateStore(t, st)

	uniq := fmt.Sprintf("demo mcp wrapper slow %d", time.Now().UnixNano())
	cleanup := func() {
		_, _ = st.Query(ctx, `DELETE FROM knowledge WHERE topic = $1`, uniq)
	}
	cleanup()
	t.Cleanup(cleanup)

	payload := map[string]any{
		"topic": uniq, "summary": "합성 데모 slow 본문 — 래퍼 실경로 회귀", "confidence": 0.1,
	}

	out, code := mcp.DispatchTool("flint_write", map[string]any{"kind": "knowledge", "payload": payload})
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

	out, code = mcp.DispatchTool("flint_approve", map[string]any{"id": id})
	if code != 3 || !strings.Contains(out, `"error":"usage"`) || !strings.Contains(out, "--claim") {
		t.Fatalf("② claim 게이트 code=%d out=%q, want exit 3+--claim 유도", code, out)
	}
	rows, err := st.Query(ctx, `SELECT status FROM knowledge WHERE id = $1`, id)
	if err != nil || len(rows) != 1 || fmt.Sprint(rows[0][0]) != "pending" {
		t.Fatalf("② 게이트 미적용: %v (%v)", rows, err)
	}

	out, code = mcp.DispatchTool("flint_approve", map[string]any{"id": id, "claim": "decision"})
	if code != 0 || !strings.Contains(out, `"status":"approved"`) || !strings.Contains(out, fmt.Sprintf(`"id":%d`, id)) {
		t.Fatalf("② approve(--claim) code=%d out=%q, want approved id=%d", code, out, id)
	}
	rows, err = st.Query(ctx, `SELECT status FROM knowledge WHERE id = $1`, id)
	if err != nil || len(rows) != 1 || fmt.Sprint(rows[0][0]) != "active" {
		t.Fatalf("② 승격 미반영: %v (%v)", rows, err)
	}

	out, code = mcp.DispatchTool("flint_write", map[string]any{"kind": "knowledge", "payload": payload})
	if code != 0 {
		t.Fatalf("③ 재전송 code=%d out=%q, want 0", code, out)
	}
	for _, want := range []string{`"status":"duplicate"`, fmt.Sprintf(`"id":%d`, id), `"topic":` + jsonStr(t, uniq), `"state":"active"`} {
		if !strings.Contains(out, want) {
			t.Errorf("③ duplicate 응답에 %s 누락: %q", want, out)
		}
	}

	before := countReadEvents(t, st, ctx)
	out, code = mcp.DispatchTool("flint_read", map[string]any{"query": uniq})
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
