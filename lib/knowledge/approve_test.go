package knowledge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/synuns/flint/internal/testengine"
	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

func seamRealDSN() (string, bool) {
	if os.Getenv("SUPERLITE_REAL") != "1" {
		return "", false
	}
	return testengine.ResolveDSN(), true
}

type fakeApprove struct {
	err     error
	gotID   int
	calledN int

	capErr           error
	approveIDs       []int
	heldIDs          []int
	superseded       []supersedeCall
	bumped           [][]int
	readEvents       []db.ReadEvent
	hotEvents        []string
	recordedUses     []countCall
	dupIDQueries     []string
	dupRowQueries    []string
	countedUses      []countCall
	staleAgents      []string
	playbookUses     []playbookUse
	sessionUpdates   []sessionUpdate
	recordedBytes    []bytesCall
	kreads           []kreadsCallV
	telemetryCmds    []string
	replayedRecall   []db.RecallReplay
	pendingSummaries []string
}

type kreadsCallV struct {
	ids     []int
	session string
	kind    string
}

type supersedeCall struct{ oldID, newID int }

type playbookUse struct {
	id int
	ok bool
}

type sessionUpdate struct {
	id             int
	summary, tasks string
}

func (f *fakeApprove) Approve(ctx context.Context, id int, claim string) error {
	f.approveIDs = append(f.approveIDs, id)
	return f.capErr
}

func (f *fakeApprove) HoldPending(ctx context.Context, id int) error {
	f.heldIDs = append(f.heldIDs, id)
	return f.capErr
}

func (f *fakeApprove) Supersede(ctx context.Context, oldID, newID int, at time.Time) (int64, error) {
	f.superseded = append(f.superseded, supersedeCall{oldID, newID})
	return 0, f.capErr
}

func (f *fakeApprove) SetSupersededRef(ctx context.Context, oldID, newID int) (int64, error) {
	f.superseded = append(f.superseded, supersedeCall{oldID, newID})
	return 1, f.capErr
}

func (f *fakeApprove) BumpReads(ctx context.Context, ids []int) error {
	f.bumped = append(f.bumped, ids)
	return f.capErr
}

func (f *fakeApprove) BumpRecallScores(ctx context.Context, ids []int) error {
	return f.capErr
}

func (f *fakeApprove) ReplayRecallEvents(ctx context.Context, items []db.RecallReplay) error {
	f.replayedRecall = append(f.replayedRecall, items...)
	return f.capErr
}

func (f *fakeApprove) RecordReadEvent(ctx context.Context, ev db.ReadEvent) error {
	f.readEvents = append(f.readEvents, ev)
	return f.capErr
}

func (f *fakeApprove) RecordHotEvent(ctx context.Context, ids string) error {
	f.hotEvents = append(f.hotEvents, ids)
	return f.capErr
}

func (f *fakeApprove) RecordUsage(ctx context.Context, kind, source string) error {
	f.recordedUses = append(f.recordedUses, countCall{kind, source, 1})
	return f.capErr
}

func (f *fakeApprove) DupIDByHash(ctx context.Context, hash string) (int, bool, error) {
	f.dupIDQueries = append(f.dupIDQueries, hash)
	return 0, false, f.capErr
}

func (f *fakeApprove) DupRowByHash(ctx context.Context, hash string) (DupMeta, bool, error) {
	f.dupRowQueries = append(f.dupRowQueries, hash)
	return DupMeta{}, false, f.capErr
}

func (f *fakeApprove) RecordUsageCount(ctx context.Context, kind, source string, count int) error {
	f.countedUses = append(f.countedUses, countCall{kind, source, count})
	return f.capErr
}

func (f *fakeApprove) RecordBytes(ctx context.Context, kind string, n int) error {
	f.recordedBytes = append(f.recordedBytes, bytesCall{kind, n})
	return f.capErr
}

func (f *fakeApprove) RecordKnowledgeReads(ctx context.Context, ids []int, session, kind string) error {
	f.kreads = append(f.kreads, kreadsCallV{ids, session, kind})
	return f.capErr
}

func (f *fakeApprove) StaleSessionRuns(ctx context.Context, agent string) (int, error) {
	f.staleAgents = append(f.staleAgents, agent)
	return 0, f.capErr
}

func (f *fakeApprove) LogPlaybookUse(ctx context.Context, id int, ok bool) error {
	f.playbookUses = append(f.playbookUses, playbookUse{id, ok})
	return f.capErr
}

func (f *fakeApprove) UpdateSessionSummary(ctx context.Context, id int, summary, tasks string) (int64, error) {
	f.sessionUpdates = append(f.sessionUpdates, sessionUpdate{id, summary, tasks})
	return 0, f.capErr
}

func (f *fakeApprove) CommitTelemetry(ctx context.Context, cmd string) error {
	f.telemetryCmds = append(f.telemetryCmds, cmd)
	return f.capErr
}

func (f *fakeApprove) UpdatePendingSummary(ctx context.Context, id int, summary string) (int64, error) {
	f.pendingSummaries = append(f.pendingSummaries, fmt.Sprintf("%d:%s", id, summary))
	if f.capErr != nil {
		return 0, f.capErr
	}
	return 1, nil
}

func (f *fakeApprove) OpenWorkState(ctx context.Context, rec map[string]any) (int, string, error) {
	return 0, "open", f.capErr
}

func (f *fakeApprove) ResolveWorkState(ctx context.Context, id int, byKnowledgeID int) error {
	return f.capErr
}

func (f *fakeApprove) ListOpenWorkState(ctx context.Context, projectID int, limit int) []map[string]any {
	return nil
}

func withApproveFake(t *testing.T, f *fakeApprove) {
	t.Helper()
	prev := ApproveFn
	dsn, real := seamRealDSN()
	if real {
		repo, err := db.NewRepo(context.Background(), dsn)
		if err != nil {
			t.Skipf("real db unavailable: %v", err)
		}
		repo.Close()
	}
	ApproveFn = func(ctx context.Context, id int) error {
		f.calledN++
		f.gotID = id
		if f.err != nil {
			return f.err
		}
		if !real {
			return nil
		}
		repo, err := db.NewRepo(ctx, dsn)
		if err != nil {
			return err
		}
		defer repo.Close()
		return repo.Approve(ctx, id, "")
	}
	t.Cleanup(func() { ApproveFn = prev })
}

func mustApprove(t *testing.T, args []string) (string, int) {
	t.Helper()
	h, ok := wire.Lookup("approve")
	if !ok {
		t.Fatal("approve 미등록")
	}
	var out bytes.Buffer
	code := h(context.Background(), nil, args, strings.NewReader(""), &out)
	return out.String(), code
}

func TestApproveOK(t *testing.T) {
	f := &fakeApprove{}
	withApproveFake(t, f)
	id := 7
	if dsn, real := seamRealDSN(); real {
		repo, err := db.NewRepo(context.Background(), dsn)
		if err != nil {
			t.Skipf("real db unavailable: %v", err)
		}
		defer repo.Close()
		uniq := fmt.Sprintf("approve-ok-%d", time.Now().UnixNano())
		ids, err := repo.InsertBatch(context.Background(), []map[string]any{{
			"kind": "knowledge", "topic": uniq, "summary": "approve 승격 회귀(합성 데모)",
			"tags": ":approve:", "confidence": 0.9, "content_hash": uniq,
			"status": "pending", "ingested_at": time.Now(),
		}})
		if err != nil {
			t.Skipf("real seeding unavailable: %v", err)
		}
		id = ids[0]
		pool, err := db.Connect(context.Background(), dsn)
		if err != nil {
			t.Skipf("real db unavailable: %v", err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(context.Background(),
				`DELETE FROM knowledge WHERE topic = $1`, uniq); err != nil {
				t.Errorf("시딩 행 정리 실패: %v", err)
			}
			pool.Close()
		})
	}
	out, code := mustApprove(t, []string{"--id", strconv.Itoa(id)})
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (out: %s)", code, out)
	}
	if want := fmt.Sprintf(`{"status":"approved","id":%d}`, id); strings.TrimSpace(out) != want {
		t.Errorf("out = %q, want %s", out, want)
	}
	if f.gotID != id || f.calledN != 1 {
		t.Errorf("Approve 호출 (id=%d, n=%d), want (%d, 1)", f.gotID, f.calledN, id)
	}
}

func TestApproveMissing(t *testing.T) {
	withApproveFake(t, &fakeApprove{err: db.ErrNotFound})
	out, code := mustApprove(t, []string{"--id", "999"})
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (out: %s)", code, out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 {
		t.Fatalf("한 줄이어야 함: %q", out)
	}
	if !strings.Contains(lines[0], `"error":"not_found"`) {
		t.Errorf("out = %q, want not_found 에러", out)
	}
}

func TestApproveUsage(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"no flag", nil},
		{"missing value", []string{"--id"}},
		{"non int", []string{"--id", "abc"}},
		{"unknown flag", []string{"--wat", "1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withApproveFake(t, &fakeApprove{})
			out, code := mustApprove(t, tc.args)
			if code != 3 {
				t.Fatalf("exit = %d, want 3 (out: %s)", code, out)
			}

			if !strings.Contains(out, `"error":"usage"`) {
				t.Errorf("out = %q, want error:usage", out)
			}
		})
	}
}

func TestApproveUsageHint(t *testing.T) {
	withApproveFake(t, &fakeApprove{})
	out, code := mustApprove(t, []string{"--wat", "1"})
	if code != 3 {
		t.Fatalf("exit = %d, want 3 (out: %s)", code, out)
	}
	if !strings.Contains(out, `"error":"usage"`) {
		t.Errorf("out = %q, want error:usage", out)
	}
	if !strings.Contains(out, "--id N [--supersede OLD]") {
		t.Errorf("out = %q, want 사용법 안내(--id N [--supersede OLD]) 포함", out)
	}
}

func TestApproveOtherError(t *testing.T) {
	withApproveFake(t, &fakeApprove{err: errors.New("boom")})
	out, code := mustApprove(t, []string{"--id", "3"})
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (out: %s)", code, out)
	}
	if !strings.Contains(out, `"error"`) {
		t.Errorf("out = %q, want 에러 JSON", out)
	}
}

type approveStoreFake struct {
	*fakeStore

	approveN       int
	gotID          int
	approveErr     error
	approveErrByID map[int]error
	approveIDs     []int
	approveClaims  []string
}

func (a *approveStoreFake) Approve(ctx context.Context, id int, claim string) error {
	a.approveN++
	a.gotID = id
	a.approveIDs = append(a.approveIDs, id)
	a.approveClaims = append(a.approveClaims, claim)
	if a.approveErrByID != nil {
		if err := a.approveErrByID[id]; err != nil {
			return err
		}
	}
	return a.approveErr
}

var errSelfConnectDisabled = &selfConnectError{}

type selfConnectError struct{}

func (*selfConnectError) Error() string { return "self-connect path must not run" }

func TestApproveUsesInjectedStore(t *testing.T) {
	f := &approveStoreFake{fakeStore: &fakeStore{}}

	prev := ApproveFn
	selfConn := 0
	ApproveFn = func(ctx context.Context, id int) error {
		selfConn++
		return errSelfConnectDisabled
	}
	t.Cleanup(func() { ApproveFn = prev })

	var out bytes.Buffer
	code := RunApprove(context.Background(), f,
		[]string{"--id", "7"}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit = %d, want 0; out=%s", code, out.String())
	}
	if selfConn != 0 {
		t.Fatalf("자체 연결 경로(ApproveFn) 호출 %d회, want 0 — st 재배선 미적용", selfConn)
	}
	if f.approveN != 1 || f.gotID != 7 {
		t.Fatalf("주입 st Approve 호출 (n=%d, id=%d), want (1, 7)", f.approveN, f.gotID)
	}
	if !strings.Contains(out.String(), `"status":"approved"`) {
		t.Fatalf("out=%q, want approved JSON", out.String())
	}
}

type originCounterFakeV struct {
	origin string
	cap    *counterCaptureV
}

func (o *originCounterFakeV) fn(sql string, args []any) ([][]any, error) {
	o.cap.queries = append(o.cap.queries, capturedQueryV{sql, args})
	if strings.Contains(sql, "SELECT origin FROM knowledge") {
		return [][]any{{o.origin}}, nil
	}
	return nil, nil
}

func TestApproveOriginCounters(t *testing.T) {
	today := counterToday()
	cases := []struct {
		name     string
		origin   string
		wantKind string
	}{
		{"correction 소스", "correction", "daily:correction_approved:" + today},
		{"gap 소스", "gap", "daily:gap_approved:" + today},
		{"비대상 소스(agent)", "agent", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cap := &counterCaptureV{}
			o := &originCounterFakeV{origin: tc.origin, cap: cap}
			f := &approveStoreFake{fakeStore: &fakeStore{queryFn: o.fn}}
			var out bytes.Buffer
			if code := RunApprove(context.Background(), f, []string{"--id", "7"},
				strings.NewReader(""), &out); code != 0 {
				t.Fatalf("exit=%d, want 0; out=%s", code, out.String())
			}
			if got := cap.sum("daily:approve_done:" + today); got != 1 {
				t.Errorf("approve_done 증분=%d, want 1(병행 발화)", got)
			}
			if tc.wantKind != "" {
				if got := cap.sum(tc.wantKind); got != 1 {
					t.Errorf("%s 증분=%d, want 1", tc.wantKind, got)
				}
			}
			other := "daily:correction_approved:" + today
			if tc.wantKind == other {
				other = "daily:gap_approved:" + today
			}
			if got := cap.sum(other); got != 0 {
				t.Errorf("비발화 키 %s 증분=%d, want 0", other, got)
			}
		})
	}
}

func TestApproveOriginCounterQuietOnLookupFailure(t *testing.T) {
	for name, st := range map[string]wire.Store{
		"쿼리 실패": &approveStoreFake{fakeStore: &fakeStore{queryErr: fmt.Errorf("db down")}},
		"행 부재":  &approveStoreFake{fakeStore: &fakeStore{}},
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if code := RunApprove(context.Background(), st, []string{"--id", "7"},
				strings.NewReader(""), &out); code != 0 {
				t.Fatalf("exit=%d, want 0; out=%s", code, out.String())
			}
			if !strings.Contains(out.String(), `"status":"approved"`) {
				t.Fatalf("out=%q, want approved JSON", out.String())
			}
		})
	}
}

func TestIdsBulkApprove(t *testing.T) {
	f := &approveStoreFake{fakeStore: &fakeStore{}}
	var out bytes.Buffer
	code := RunApprove(context.Background(), f,
		[]string{"--ids", "5,6", "--claim", "decision"},
		strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out.String())
	}
	if want := `{"status":"approved","ids":[5,6]}`; strings.TrimSpace(out.String()) != want {
		t.Errorf("out=%q, want %s", out.String(), want)
	}
	if len(f.approveIDs) != 2 || f.approveIDs[0] != 5 || f.approveIDs[1] != 6 {
		t.Errorf("Approve ids=%v, want [5 6]", f.approveIDs)
	}
	for _, c := range f.approveClaims {
		if c != "decision" {
			t.Errorf("Approve claim=%q, want decision", c)
		}
	}
}

func TestIdsInvalidNumberUsageError(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"non int", []string{"--ids", "5,x"}},
		{"missing value", []string{"--ids"}},
		{"zero id", []string{"--ids", "0,3"}},
		{"empty part", []string{"--ids", "5,,6"}},
		{"id 와 병용", []string{"--id", "5", "--ids", "6"}},
		{"supersede 와 병용", []string{"--ids", "6", "--supersede", "5"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &approveStoreFake{fakeStore: &fakeStore{}}
			var out bytes.Buffer
			code := RunApprove(context.Background(), f, tc.args,
				strings.NewReader(""), &out)
			if code != 3 {
				t.Fatalf("exit=%d, want 3; out=%s", code, out.String())
			}
			if !strings.Contains(out.String(), `"error":"usage"`) {
				t.Errorf("out=%q, want error:usage", out.String())
			}
			if len(f.approveIDs) != 0 {
				t.Errorf("usage 오류 시 Approve 호출되면 안 됨: %v", f.approveIDs)
			}
		})
	}
}

type bulkClaimRowFake struct {
	claim string
	seen  int
}

func (o *bulkClaimRowFake) fn(sql string, args []any) ([][]any, error) {
	if strings.Contains(sql, "SELECT claim FROM knowledge") {
		o.seen++
		return [][]any{{o.claim}}, nil
	}
	return nil, nil
}

func TestExistingClaimRespected(t *testing.T) {
	for name, rowClaim := range map[string]string{
		"행 claim 유효":    "lesson",
		"행 claim event": "event",
	} {
		t.Run(name, func(t *testing.T) {
			wantClaim := "decision"
			if rowClaim != "event" {
				wantClaim = ""
			}
			o := &bulkClaimRowFake{claim: rowClaim}
			f := &approveStoreFake{fakeStore: &fakeStore{queryFn: o.fn}}
			var out bytes.Buffer
			code := RunApprove(context.Background(), f,
				[]string{"--ids", "7", "--claim", "decision"},
				strings.NewReader(""), &out)
			if code != 0 {
				t.Fatalf("exit=%d, want 0; out=%s", code, out.String())
			}
			if len(f.approveClaims) != 1 || f.approveClaims[0] != wantClaim {
				t.Errorf("Approve claim=%v, want [%s]", f.approveClaims, wantClaim)
			}
		})
	}
}

func TestIdsPartialFailureReported(t *testing.T) {
	f := &approveStoreFake{
		fakeStore:      &fakeStore{},
		approveErrByID: map[int]error{6: db.ErrNotFound},
	}
	var out bytes.Buffer
	code := RunApprove(context.Background(), f,
		[]string{"--ids", "5,6"}, strings.NewReader(""), &out)
	if code != 1 {
		t.Fatalf("exit=%d, want 1; out=%s", code, out.String())
	}
	if !strings.Contains(out.String(), `"ids":[5]`) {
		t.Errorf("out=%q, want 성공 목록 [5] 포함", out.String())
	}
	if !strings.Contains(out.String(), `"failed":[6]`) {
		t.Errorf("out=%q, want 실패 id [6] 포함", out.String())
	}
}

type approveRowFake struct {
	byID    map[int][2]string
	domains map[int]string
}

func (o *approveRowFake) fn(sql string, args []any) ([][]any, error) {
	if strings.Contains(sql, "SELECT COALESCE(domain, '')") {
		id, _ := args[0].(int)
		if d, ok := o.domains[id]; ok {
			return [][]any{{d}}, nil
		}
		return nil, nil
	}
	if strings.Contains(sql, "SELECT status, COALESCE(claim, '')") {
		id, _ := args[0].(int)
		if row, ok := o.byID[id]; ok {
			return [][]any{{row[0], row[1]}}, nil
		}
		return nil, nil
	}
	if strings.Contains(sql, "SELECT claim FROM knowledge") {
		id, _ := args[0].(int)
		if row, ok := o.byID[id]; ok {
			return [][]any{{row[1]}}, nil
		}
		return nil, nil
	}
	return nil, nil
}

func runApproveStore(t *testing.T, st wire.Store, args []string) (string, int) {
	t.Helper()
	var out bytes.Buffer
	code := RunApprove(context.Background(), st, args, strings.NewReader(""), &out)
	return out.String(), code
}

func TestReclassifyNoopReports(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		rowClaim string
		want     string
		wantArg  string
	}{
		{"active 재분류", []string{"--id", "7", "--claim", "procedure"}, "event",
			`{"status":"reclassified","id":7,"claim":"procedure"}`, "procedure"},
		{"동일 claim 재시도", []string{"--id", "7", "--claim", "procedure"}, "procedure",
			`{"status":"noop","id":7}`, "procedure"},
		{"active 플래그 없음", []string{"--id", "7"}, "lesson",
			`{"status":"noop","id":7}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows := &approveRowFake{byID: map[int][2]string{7: {"active", tc.rowClaim}}}
			f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
			out, code := runApproveStore(t, f, tc.args)
			if code != 0 {
				t.Fatalf("exit=%d, want 0; out=%s", code, out)
			}
			if got := strings.TrimSpace(out); got != tc.want {
				t.Errorf("out=%q, want %q", got, tc.want)
			}
			if len(f.approveClaims) != 1 || f.approveClaims[0] != tc.wantArg {
				t.Errorf("Approve claim=%v, want [%s]", f.approveClaims, tc.wantArg)
			}
		})
	}
	t.Run("active event 행 게이트", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{7: {"active", "event"}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--id", "7"})
		if code != 3 {
			t.Fatalf("exit=%d, want 3; out=%s", code, out)
		}
		if len(f.approveIDs) != 0 {
			t.Errorf("게이트 위반 시 Approve 호출되면 안 됨: %v", f.approveIDs)
		}
	})
	t.Run("무효 claim", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{7: {"active", "event"}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--id", "7", "--claim", "wat"})
		if code != 3 {
			t.Fatalf("exit=%d, want 3; out=%s", code, out)
		}
	})
}

func TestIdsBulkReclassify(t *testing.T) {
	t.Run("전량 active 재분류", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{
			5: {"active", "event"}, 6: {"active", "decision"}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--ids", "5,6", "--claim", "procedure"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		want := `{"status":"reclassified","ids":[5,6],"claim":"procedure"}`
		if got := strings.TrimSpace(out); got != want {
			t.Errorf("out=%q, want %q", got, want)
		}
	})
	t.Run("pending 승격 혼합", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{
			7: {"pending", "event"}, 8: {"active", "event"}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--ids", "7,8", "--claim", "procedure"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		want := `{"status":"approved","ids":[7],"reclassified":[8],"claim":"procedure"}`
		if got := strings.TrimSpace(out); got != want {
			t.Errorf("out=%q, want %q", got, want)
		}
	})
	t.Run("전량 noop", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{
			5: {"active", "procedure"}, 6: {"active", "procedure"}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--ids", "5,6", "--claim", "procedure"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		want := `{"status":"noop","ids":[5,6]}`
		if got := strings.TrimSpace(out); got != want {
			t.Errorf("out=%q, want %q", got, want)
		}
	})
}

func TestPendingPromotionOutputGolden(t *testing.T) {
	for name, args := range map[string][]string{
		"플래그 없음":   {"--id", "7"},
		"claim 지정": {"--id", "7", "--claim", "decision"},
	} {
		t.Run(name, func(t *testing.T) {
			rows := &approveRowFake{byID: map[int][2]string{7: {"pending", "decision"}}}
			f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
			out, code := runApproveStore(t, f, args)
			if code != 0 {
				t.Fatalf("exit=%d, want 0; out=%s", code, out)
			}
			if got := strings.TrimSpace(out); got != `{"status":"approved","id":7}` {
				t.Errorf("pending 승격 출력 골든 위반: out=%q", got)
			}
		})
	}
}

func seedReclassifyScratch(t *testing.T) (wire.Store, *pgxpool.Pool, int) {
	t.Helper()
	ctx := context.Background()
	scratchDSN := testengine.Scratch(t)
	repo, err := db.NewRepo(ctx, scratchDSN)
	if err != nil {
		t.Skipf("repo unavailable: %v", err)
	}
	t.Cleanup(repo.Close)
	if err := repo.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	for _, g := range db.SchemaGates() {
		if err := g.Ensure(ctx, repo); err != nil {
			t.Fatalf("schema gate v%d: %v", g.Version, err)
		}
	}
	pool, err := db.Connect(ctx, scratchDSN)
	if err != nil {
		t.Skipf("pool unavailable: %v", err)
	}
	t.Cleanup(pool.Close)
	st := &writeRealStore{Repo: repo, pool: pool}
	uniq := fmt.Sprintf("reclassify demo %d", time.Now().UnixNano())
	seeded := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ids, err := st.InsertBatch(ctx, []map[string]any{{
		"kind": "knowledge", "topic": uniq, "summary": "합성 데모 claim 재분류 회귀",
		"confidence": 0.9, "content_hash": uniq, "status": "active",
		"claim": "event", "ingested_at": time.Now(), "invalid_at": seeded,
	}})
	if err != nil {
		t.Fatalf("시딩 실패: %v", err)
	}
	return st, pool, ids[0]
}

func TestActiveRowClaimUpdated(t *testing.T) {
	if _, ok := seamRealDSN(); !ok {
		t.Skip("SUPERLITE_REAL=1 required")
	}
	ctx := context.Background()
	st, pool, id := seedReclassifyScratch(t)
	repo := st.(*writeRealStore).Repo
	if err := repo.Approve(ctx, id, "procedure"); err != nil {
		t.Fatalf("Approve(active 재분류): %v", err)
	}
	var status, claim string
	var invalidAt time.Time
	if err := pool.QueryRow(ctx,
		`SELECT status, claim, invalid_at FROM knowledge WHERE id = $1`, id).
		Scan(&status, &claim, &invalidAt); err != nil {
		t.Fatalf("행 조회 실패: %v", err)
	}
	if status != "active" || claim != "procedure" {
		t.Fatalf("status/claim=%q/%q, want active/procedure", status, claim)
	}
	want := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !invalidAt.Equal(want) {
		t.Fatalf("invalid_at=%v, want %v(불변)", invalidAt, want)
	}
	if err := repo.Approve(ctx, id, "procedure"); err != nil {
		t.Fatalf("Approve(동일 claim 재시도, want no-op nil): %v", err)
	}
	if err := repo.Approve(ctx, id, ""); err != nil {
		t.Fatalf("Approve(빈 claim, want no-op nil): %v", err)
	}
	if err := pool.QueryRow(ctx,
		`SELECT claim FROM knowledge WHERE id = $1`, id).Scan(&claim); err != nil || claim != "procedure" {
		t.Fatalf("재시도 후 claim=%q err=%v, want procedure(빈 claim 재시도도 기존값 보존)", claim, err)
	}
}

func TestReclassifyCommitMessage(t *testing.T) {
	if _, ok := seamRealDSN(); !ok {
		t.Skip("SUPERLITE_REAL=1 required")
	}
	ctx := context.Background()
	st, pool, id := seedReclassifyScratch(t)
	out, code := runApproveStore(t, st, []string{"--id", strconv.Itoa(id), "--claim", "procedure"})
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	want := fmt.Sprintf(`{"status":"reclassified","id":%d,"claim":"procedure"}`, id)
	if got := strings.TrimSpace(out); got != want {
		t.Fatalf("out=%q, want %q", got, want)
	}
	rows, err := pool.Query(ctx,
		db.DoltLogRecentMessages)
	if err != nil {
		t.Fatalf("재분류 커밋 로그 조회 실패: %v", err)
	}
	defer rows.Close()
	var found bool
	for rows.Next() {
		var msg string
		if err := rows.Scan(&msg); err != nil {
			t.Fatalf("재분류 커밋 메시지 scan 실패: %v", err)
		}
		if msg == fmt.Sprintf("approve: id=%d claim event→procedure (reclassify) [session:0]", id) {
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("재분류 커밋 로그 반복 실패: %v", err)
	}
	if !found {
		t.Fatalf("재분류 커밋 메시지 미발견(커밋 로그 상위 3)")
	}
	out2, code2 := runApproveStore(t, st, []string{"--id", strconv.Itoa(id), "--claim", "procedure"})
	if code2 != 0 {
		t.Fatalf("재시도 exit=%d, want 0; out=%s", code2, out2)
	}
	if want2 := fmt.Sprintf(`{"status":"noop","id":%d}`, id); strings.TrimSpace(out2) != want2 {
		t.Fatalf("재시도 out=%q, want %q", strings.TrimSpace(out2), want2)
	}
}

func TestApproveBulkSkipsPreference(t *testing.T) {
	t.Run("혼합 벌크", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{
			5: {"pending", "decision"}, 6: {"pending", "decision"}},
			domains: map[int]string{6: "preference"}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--ids", "5,6"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		want := `{"status":"approved","ids":[5],"skipped_preference":[6]}`
		if got := strings.TrimSpace(out); got != want {
			t.Errorf("out=%q, want %q", got, want)
		}
		if len(f.approveIDs) != 1 || f.approveIDs[0] != 5 {
			t.Errorf("Approve ids=%v, want [5]", f.approveIDs)
		}
	})
	t.Run("전량 preference", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{
			5: {"pending", "decision"}, 6: {"pending", "decision"}},
			domains: map[int]string{5: "preference", 6: "preference"}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--ids", "5,6"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		want := `{"status":"skipped_preference","skipped_preference":[5,6]}`
		if got := strings.TrimSpace(out); got != want {
			t.Errorf("out=%q, want %q", got, want)
		}
		if len(f.approveIDs) != 0 {
			t.Errorf("Approve ids=%v, want 미호출", f.approveIDs)
		}
	})
	t.Run("대소문자·여백 정규화", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{
			5: {"pending", "decision"}, 6: {"pending", "decision"}},
			domains: map[int]string{6: " Preference "}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--ids", "5,6"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		want := `{"status":"approved","ids":[5],"skipped_preference":[6]}`
		if got := strings.TrimSpace(out); got != want {
			t.Errorf("out=%q, want %q", got, want)
		}
	})
}

func TestApproveSinglePreferenceAllowed(t *testing.T) {
	rows := &approveRowFake{byID: map[int][2]string{7: {"pending", "decision"}},
		domains: map[int]string{7: "preference"}}
	f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
	out, code := runApproveStore(t, f, []string{"--id", "7"})
	if code != 0 {
		t.Fatalf("exit=%d, want 0; out=%s", code, out)
	}
	if got := strings.TrimSpace(out); got != `{"status":"approved","id":7}` {
		t.Errorf("out=%q, want 단건 승격 허용 JSON", got)
	}
	if len(f.approveIDs) != 1 || f.approveIDs[0] != 7 {
		t.Errorf("Approve ids=%v, want [7]", f.approveIDs)
	}
}

func TestApproveBasisInCommitContract(t *testing.T) {
	t.Run("재분류 basis 커밋", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{7: {"active", "event"}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f,
			[]string{"--id", "7", "--claim", "procedure", "--basis", "합성 데모 근거 한 줄"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		if want := `{"status":"reclassified","id":7,"claim":"procedure"}`; strings.TrimSpace(out) != want {
			t.Errorf("out=%q, want %q", strings.TrimSpace(out), want)
		}
		wantMsg := "approve: id=7 claim event→procedure basis=합성 데모 근거 한 줄"
		if len(f.commits) != 1 || f.commits[0] != wantMsg {
			t.Errorf("commits=%q, want [%q]", f.commits, wantMsg)
		}
	})
	t.Run("미지정 시 기존 형식", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{7: {"active", "event"}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--id", "7", "--claim", "procedure"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		if len(f.commits) != 0 {
			t.Errorf("basis 미지정 시 보조 커밋 없어야 함: %q", f.commits)
		}
	})
	t.Run("승격 claim basis 커밋", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{7: {"pending", "event"}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f,
			[]string{"--id", "7", "--claim", "decision", "--basis", "합성 데모 근거"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0; out=%s", code, out)
		}
		wantMsg := "approve: id=7 claim event→decision basis=합성 데모 근거"
		if len(f.commits) != 1 || f.commits[0] != wantMsg {
			t.Errorf("commits=%q, want [%q]", f.commits, wantMsg)
		}
	})
	t.Run("여러 줄 basis는 첫 줄만", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{7: {"active", "event"}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		_, code := runApproveStore(t, f,
			[]string{"--id", "7", "--claim", "procedure", "--basis", "첫 줄\n둘째 줄"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0", code)
		}
		wantMsg := "approve: id=7 claim event→procedure basis=첫 줄"
		if len(f.commits) != 1 || f.commits[0] != wantMsg {
			t.Errorf("commits=%q, want [%q]", f.commits, wantMsg)
		}
	})
	t.Run("ids 병용 불가", func(t *testing.T) {
		f := &approveStoreFake{fakeStore: &fakeStore{}}
		out, code := runApproveStore(t, f, []string{"--ids", "5", "--basis", "x"})
		if code != 3 {
			t.Fatalf("exit=%d, want 3; out=%s", code, out)
		}
		if !strings.Contains(out, `"error":"usage"`) {
			t.Errorf("out=%q, want error:usage", out)
		}
		if len(f.approveIDs) != 0 {
			t.Errorf("usage 오류 시 Approve 호출되면 안 됨: %v", f.approveIDs)
		}
	})
	t.Run("claim 동반 필요", func(t *testing.T) {
		f := &approveStoreFake{fakeStore: &fakeStore{}}
		out, code := runApproveStore(t, f, []string{"--id", "7", "--basis", "x"})
		if code != 3 {
			t.Fatalf("exit=%d, want 3; out=%s", code, out)
		}
		if !strings.Contains(out, `"error":"usage"`) {
			t.Errorf("out=%q, want error:usage", out)
		}
	})
	t.Run("기존 claim 공백에도 basis 커밋", func(t *testing.T) {
		rows := &approveRowFake{byID: map[int][2]string{7: {"pending", ""}}}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		_, code := runApproveStore(t, f,
			[]string{"--id", "7", "--claim", "decision", "--basis", "합성 데모 근거"})
		if code != 0 {
			t.Fatalf("exit=%d, want 0", code)
		}
		wantMsg := "approve: id=7 claim none→decision basis=합성 데모 근거"
		if len(f.commits) != 1 || f.commits[0] != wantMsg {
			t.Errorf("commits=%q, want [%q]", f.commits, wantMsg)
		}
	})
}

func TestCurationCounterKindsV1170(t *testing.T) {

	if len(curationCounterKinds) != 17 {
		t.Fatalf("curationCounterKinds count=%d, want 17", len(curationCounterKinds))
	}
	if !curationCounterKinds["recurrence_recurred"] {
		t.Errorf("curationCounterKinds에 %q 미등록", "recurrence_recurred")
	}
	for _, k := range []string{"correction_approved", "gap_approved", "survived_sessions"} {
		if !curationCounterKinds[k] {
			t.Errorf("curationCounterKinds에 %q 미등록", k)
		}
	}
	if curationCounterKinds["typo_kind"] {
		t.Error("미지원 종류가 등록된 것으로 집계됨")
	}
}

func TestCurationKindsRecurrence(t *testing.T) {
	kinds := db.MeteringKinds("curation")
	if !slices.Contains(kinds, "recurrence_recurred") {
		t.Fatalf("recurrence_recurred 미등록: %v", kinds)
	}
}
