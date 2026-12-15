package db

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func resetRollupGateCache(t *testing.T) {
	t.Helper()
	saved := rollupGateCheckedAt.Load()
	rollupGateCheckedAt.Store(0)
	t.Cleanup(func() { rollupGateCheckedAt.Store(saved) })
}

func setRollupGate(t *testing.T, r *Repo, at time.Time) {
	t.Helper()
	if at.IsZero() {
		if _, err := r.pool.Exec(context.Background(),
			`DELETE FROM meta WHERE key = $1`, rollupGateKey); err != nil {
			t.Fatalf("게이트 키 삭제: %v", err)
		}
		return
	}
	if _, err := r.pool.Exec(context.Background(),
		`INSERT INTO meta (key, value) VALUES ($1, $2)
		 ON CONFLICT (key) DO UPDATE SET value = excluded.value`,
		rollupGateKey, at.Format(time.RFC3339)); err != nil {
		t.Fatalf("게이트 키 설정: %v", err)
	}
}

func TestLastWeekStart(t *testing.T) {
	cases := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"수요일", time.Date(2026, 11, 18, 15, 4, 5, 0, time.UTC), time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)},
		{"월요일 00시 직후 — 당일 주는 미경과", time.Date(2026, 11, 16, 0, 30, 0, 0, time.UTC), time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)},
		{"월요일 23시", time.Date(2026, 11, 16, 23, 0, 0, 0, time.UTC), time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)},
		{"일요일 — 당일 주(11/16~)는 미경과", time.Date(2026, 11, 22, 9, 0, 0, 0, time.UTC), time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)},
		{"비UTC 입력 — UTC 정규화", time.Date(2026, 11, 18, 15, 0, 0, 0, time.FixedZone("KST", 9*3600)), time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := lastWeekStart(tc.now); !got.Equal(tc.want) {
				t.Fatalf("lastWeekStart(%v) = %v, want %v(UTC 월요일 자정)", tc.now, got, tc.want)
			}
		})
	}
}

func TestRollupGateDueProbe(t *testing.T) {
	now := time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)
	if !rollupGateDue("", now) || !rollupGateDue("bad", now) {
		t.Fatal("미기록·비RFC3339 — 만료여야 함")
	}
	if rollupGateDue(now.Add(-23*time.Hour).Format(time.RFC3339), now) {
		t.Fatal("23h 경과 — 미만료여야 함")
	}
	if !rollupGateDue(now.Add(-25*time.Hour).Format(time.RFC3339), now) {
		t.Fatal("25h 경과 — 만료여야 함")
	}
	resetRollupGateCache(t)
	if !rollupGateProbe(now) {
		t.Fatal("첫 probe = false, want true")
	}
	if rollupGateProbe(now.Add(30 * time.Minute)) {
		t.Fatal("TTL 내 재probe = true, want false(1h 프로세스 캐시)")
	}
}

func TestReadHookOrderGuard(t *testing.T) {
	b, err := os.ReadFile("usage.go")
	if err != nil {
		t.Fatalf("usage.go 읽기: %v", err)
	}
	src := string(b)
	rollupAt := strings.Index(src, "r.maybeRollupWeekly(ctx)")
	pruneAt := strings.Index(src, "r.maybePruneAfterRead(ctx)")
	snapAt := strings.Index(src, "r.maybeSnapshotThresholds(ctx)")
	if rollupAt < 0 || pruneAt < 0 || snapAt < 0 {
		t.Fatalf("훅 잔여 불완전 — rollup:%d prune:%d snapshot:%d(RecordReadEvent 꼬리 3훅)", rollupAt, pruneAt, snapAt)
	}
	if !(rollupAt < pruneAt && pruneAt < snapAt) {
		t.Fatalf("훅 순서 위반 — rollup:%d prune:%d snapshot:%d(롤오버가 PruneReadEvents에 선행 필요)", rollupAt, pruneAt, snapAt)
	}
}

func rollupFixture(t *testing.T, r *Repo) time.Time {
	t.Helper()
	ctx := context.Background()
	ws := lastWeekStart(time.Now().UTC())
	for _, ev := range []struct {
		off      time.Duration
		zero     bool
		fallback bool
	}{
		{1 * time.Hour, false, false},
		{2 * time.Hour, true, false},
		{3 * time.Hour, false, true},
	} {
		if _, err := r.pool.Exec(ctx,
			`INSERT INTO read_events (ts, hits, zero, near, fallback) VALUES ($1, 1, $2, false, $3)`,
			ws.Add(ev.off), ev.zero, ev.fallback); err != nil {
			t.Fatalf("합성 이벤트 적립: %v", err)
		}
	}

	if _, err := r.pool.Exec(ctx,
		`INSERT INTO knowledge (topic, summary, tags, confidence, content_hash, ingested_at)
		 VALUES ('rollup-pair', '합성 데모', ':a:', 0.9, 'rollup-pair-1', $1)`,
		ws.Add(1*time.Hour+10*time.Minute)); err != nil {
		t.Fatalf("페어 write 적립: %v", err)
	}

	if _, err := r.pool.Exec(ctx,
		`INSERT INTO knowledge (topic, summary, tags, confidence, content_hash, ingested_at)
		 VALUES ('rollup-late', '합성 데모', ':a:', 0.9, 'rollup-late-1', $1)`,
		ws.Add(3*time.Hour+45*time.Minute)); err != nil {
		t.Fatalf("비페어 write 적립: %v", err)
	}

	for _, ts := range []time.Time{
		ws.Add(7*24*time.Hour + 1*time.Hour),
		ws.Add(-1 * time.Hour),
	} {
		if _, err := r.pool.Exec(ctx,
			`INSERT INTO read_events (ts, hits, zero, near, fallback) VALUES ($1, 1, true, false, true)`, ts); err != nil {
			t.Fatalf("창 외 이벤트 적립: %v", err)
		}
	}
	return ws
}

func rollupRow(t *testing.T, r *Repo, ws time.Time, metric string) (int64, int64) {
	t.Helper()
	var num, den int64
	err := r.pool.QueryRow(context.Background(),
		`SELECT num, den FROM weekly_rollups WHERE week_start = $1 AND metric = $2`, ws, metric).
		Scan(&num, &den)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return -1, -1
		}
		t.Fatalf("rollup 행 조회(%s): %v", metric, err)
	}
	return num, den
}

func TestWeeklyRollupAggregation(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	ws := rollupFixture(t, r)

	if err := r.RecordReadEvent(ctx, ReadEvent{Hits: 1}); err != nil {
		t.Fatalf("RecordReadEvent: %v", err)
	}
	for _, m := range []string{"zero_pct", "fallback_pct", "pair_pct"} {
		num, den := rollupRow(t, r, ws, m)
		if num != 1 || den != 3 {
			t.Fatalf("%s = (%d,%d), want (1,3)(report 산식 — den=창 내 read 수)", m, num, den)
		}
	}

	var gate string
	if err := r.pool.QueryRow(ctx,
		`SELECT value FROM meta WHERE key = $1`, rollupGateKey).Scan(&gate); err != nil {
		t.Fatalf("게이트 키 조회: %v", err)
	}
	if _, err := time.Parse(time.RFC3339, gate); err != nil {
		t.Fatalf("게이트 스탬프 %q — RFC3339 아님", gate)
	}

	setRollupGate(t, r, time.Now().UTC().Add(-25*time.Hour))
	resetRollupGateCache(t)
	r.maybeRollupWeekly(ctx)
	var rows int64
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM weekly_rollups`).Scan(&rows); err != nil {
		t.Fatalf("행 수 조회: %v", err)
	}
	if rows != 4 {
		t.Fatalf("재집계 후 %d행, want 4(UPSERT 멱등 — 픽스처 active 2행의 coverage_pct 포함)", rows)
	}
	for _, metric := range []string{"zero_pct", "fallback_pct", "pair_pct"} {
		num, den := rollupRow(t, r, ws, metric)
		if num != 1 || den != 3 {
			t.Fatalf("재집계 %s = (%d,%d), want (1,3)", metric, num, den)
		}
	}
	if num, den := rollupRow(t, r, ws, "coverage_pct"); num != 0 || den != 2 {
		t.Fatalf("재집계 coverage_pct = (%d,%d), want (0,2)(회상 없는 active 픽스처 2행)", num, den)
	}

	if _, err := r.pool.Exec(ctx,
		`INSERT INTO read_events (ts, hits, zero, near, fallback) VALUES ($1, 1, true, false, false)`,
		ws.Add(4*time.Hour)); err != nil {
		t.Fatalf("지연 이벤트 적립: %v", err)
	}
	setRollupGate(t, r, time.Now().UTC().Add(-25*time.Hour))
	resetRollupGateCache(t)
	r.maybeRollupWeekly(ctx)
	if num, den := rollupRow(t, r, ws, "zero_pct"); num != 2 || den != 4 {
		t.Fatalf("지연 반영 zero_pct = (%d,%d), want (2,4)", num, den)
	}
	if num, den := rollupRow(t, r, ws, "pair_pct"); num != 1 || den != 4 {
		t.Fatalf("지연 반영 pair_pct = (%d,%d), want (1,4)", num, den)
	}
}

func TestWeeklyRollupEmptyWeek(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	r.maybeRollupWeekly(ctx)
	var rows int64
	if err := r.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM weekly_rollups`).Scan(&rows); err != nil {
		t.Fatalf("행 수 조회: %v", err)
	}
	if rows != 0 {
		t.Fatalf("빈 주 %d행, want 0(빈 주 스킵)", rows)
	}

	var gate string
	if err := r.pool.QueryRow(context.Background(),
		`SELECT value FROM meta WHERE key = $1`, rollupGateKey).Scan(&gate); err != nil {
		t.Fatalf("게이트 키 조회: %v", err)
	}
	if _, err := time.Parse(time.RFC3339, gate); err != nil {
		t.Fatalf("게이트 스탬프 %q — 빈 주도 성공 스탬프", gate)
	}
}

func TestWeeklyRollupRetention(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	ws := lastWeekStart(time.Now().UTC())
	old := ws.Add(-100 * 24 * time.Hour)
	for _, w := range []struct {
		start time.Time
		hash  string
	}{
		{old, "expired"},
		{ws, "fresh"},
	} {
		if _, err := r.pool.Exec(ctx,
			`INSERT INTO weekly_rollups (week_start, metric, num, den)
			 VALUES ($1, 'zero_pct', 1, 2)`, w.start); err != nil {
			t.Fatalf("rollup 행 적립(%s): %v", w.hash, err)
		}
	}
	r.maybeRollupWeekly(ctx)
	var expired, fresh int64
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM weekly_rollups WHERE week_start = $1`, old).Scan(&expired); err != nil {
		t.Fatalf("만료 행 카운트: %v", err)
	}
	if expired != 0 {
		t.Fatalf("만료 행 잔존 %d건, want 0(retention 삭제)", expired)
	}
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM weekly_rollups WHERE week_start = $1`, ws).Scan(&fresh); err != nil {
		t.Fatalf("최근 행 카운트: %v", err)
	}
	if fresh != 1 {
		t.Fatalf("최근 주 행 = %d건, want 1(retention은 만료 행만 삭제 — 최근 보존)", fresh)
	}
}

func insertRollupKnowledge(t *testing.T, r *Repo, hash, status string, ingested time.Time, invalidAt *time.Time) int {
	t.Helper()
	var id int
	err := r.pool.QueryRow(context.Background(),
		`INSERT INTO knowledge (topic, summary, tags, confidence, content_hash, status, ingested_at, invalid_at)
		 VALUES ($1, '합성 데모', ':a:', 0.9, $2, $3, $4, $5) RETURNING id`,
		"토픽-"+hash, hash, status, ingested, invalidAt).Scan(&id)
	if err != nil {
		t.Fatalf("합성 지식 적립(%s): %v", hash, err)
	}
	return id
}

func insertRollupRead(t *testing.T, r *Repo, id int, kind string, at time.Time) {
	t.Helper()
	if _, err := r.pool.Exec(context.Background(),
		`INSERT INTO knowledge_reads (knowledge_id, session, kind, ts)
		 VALUES ($1, 'rollup-test', $2, $3)`, id, kind, at); err != nil {
		t.Fatalf("합성 읽기 적립(%s): %v", kind, err)
	}
}

func rollupMetricNames(t *testing.T, r *Repo, ws time.Time) []string {
	t.Helper()
	rows, err := r.pool.Query(context.Background(),
		`SELECT metric FROM weekly_rollups WHERE week_start = $1 ORDER BY metric`, ws)
	if err != nil {
		t.Fatalf("metric 목록 조회: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			t.Fatalf("metric scan: %v", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("metric 목록 순회: %v", err)
	}
	return out
}

func TestCoveragePct(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	ws := lastWeekStart(time.Now().UTC())

	k1 := insertRollupKnowledge(t, r, "cov-active-1", "active", ws.Add(-10*24*time.Hour), nil)
	k2 := insertRollupKnowledge(t, r, "cov-active-2", "active", ws.Add(-10*24*time.Hour), nil)
	k3 := insertRollupKnowledge(t, r, "cov-active-3", "active", ws.Add(-10*24*time.Hour), nil)
	kp := insertRollupKnowledge(t, r, "cov-pending", "pending", ws.Add(2*time.Hour), nil)

	for _, rc := range []struct {
		id int
		at time.Time
	}{
		{k1, ws.Add(1 * time.Hour)},
		{k2, ws.Add(2 * time.Hour)},
		{k3, ws.Add(-30 * time.Hour)},
		{kp, ws.Add(3 * time.Hour)},
	} {
		if _, err := r.pool.Exec(ctx,
			`INSERT INTO recall_events (knowledge_id, recalled_at) VALUES ($1, $2)`, rc.id, rc.at); err != nil {
			t.Fatalf("회상 이벤트 적립: %v", err)
		}
	}

	r.maybeRollupWeekly(ctx)
	num, den := rollupRow(t, r, ws, "coverage_pct")
	if num != 2 || den != 3 {
		t.Fatalf("coverage_pct = (%d,%d), want (2,3)(num=창 내 회상된 active·den=active 전체 — pending·창 외 회상 제외)", num, den)
	}
}

func TestUsedPctZeroDivideSafe(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	ws := lastWeekStart(time.Now().UTC())
	k := insertRollupKnowledge(t, r, "used-hot", "active", ws.Add(-5*24*time.Hour), nil)

	insertRollupRead(t, r, k, "used", ws.Add(1*time.Hour))
	r.maybeRollupWeekly(ctx)
	if num, den := rollupRow(t, r, ws, "used_pct"); num != -1 || den != -1 {
		t.Fatalf("hot 부재 시 used_pct 행 = (%d,%d), want 미생성(den=0 — 0 나누기 회피)", num, den)
	}

	for i := 0; i < 4; i++ {
		insertRollupRead(t, r, k, "hot", ws.Add(2*time.Hour))
	}
	setRollupGate(t, r, time.Now().UTC().Add(-25*time.Hour))
	resetRollupGateCache(t)
	r.maybeRollupWeekly(ctx)
	num, den := rollupRow(t, r, ws, "used_pct")
	if num != 1 || den != 4 {
		t.Fatalf("used_pct = (%d,%d), want (1,4)(num=사용 마킹·den=hot 회상 — 부분/전체)", num, den)
	}
}

func TestPendingFlowCounters(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	ws := lastWeekStart(time.Now().UTC())
	we := ws.Add(7 * 24 * time.Hour)

	insertRollupKnowledge(t, r, "pending-in-1", "pending", ws.Add(1*time.Hour), nil)
	insertRollupKnowledge(t, r, "pending-in-2", "pending", ws.Add(2*time.Hour), nil)
	insertRollupKnowledge(t, r, "pending-out", "pending", ws.Add(-1*time.Hour), nil)
	inv := ws.Add(4 * time.Hour)
	insertRollupKnowledge(t, r, "pending-invalid", "pending", ws.Add(3*time.Hour), &inv)

	weDay := we.Format("2006-01-02")
	for _, mc := range []struct {
		day string
		val string
	}{
		{ws.Format("2006-01-02"), "3"},
		{ws.Add(2 * 24 * time.Hour).Format("2006-01-02"), "2"},
		{weDay, "7"},
	} {
		if _, err := r.pool.Exec(ctx,
			`INSERT INTO meta (key, value) VALUES ($1, $2)`,
			"daily:approve_done:"+mc.day, mc.val); err != nil {
			t.Fatalf("일일 카운터 적립(%s): %v", mc.day, err)
		}
	}

	r.maybeRollupWeekly(ctx)
	if num, den := rollupRow(t, r, ws, "pending_in"); num != 2 || den != 1 {
		t.Fatalf("pending_in = (%d,%d), want (2,1)(창 내 유효 pending 유입 — 창 외·무효 제외)", num, den)
	}
	if num, den := rollupRow(t, r, ws, "approved"); num != 5 || den != 1 {
		t.Fatalf("approved = (%d,%d), want (5,1)(daily approve_done 창 내 합 — 창 외 일 제외)", num, den)
	}
}

func TestHotFreshDays(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	ws := lastWeekStart(time.Now().UTC())

	k1 := insertRollupKnowledge(t, r, "fresh-2d", "active", ws.Add(-2*24*time.Hour), nil)
	k2 := insertRollupKnowledge(t, r, "fresh-5d", "active", ws.Add(-4*24*time.Hour), nil)
	insertRollupRead(t, r, k1, "hot", ws)
	insertRollupRead(t, r, k2, "hot", ws.Add(24*time.Hour))

	r.maybeRollupWeekly(ctx)
	num, den := rollupRow(t, r, ws, "hot_fresh_days")
	if num != 7 || den != 2 {
		t.Fatalf("hot_fresh_days = (%d,%d), want (7,2)(num=주입 시점 나이 일수 총합·den=주입 수)", num, den)
	}
}

func TestMetricNamesMatchContract(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	ws := lastWeekStart(time.Now().UTC())

	if _, err := r.pool.Exec(ctx,
		`INSERT INTO read_events (ts, hits, zero, near, fallback) VALUES ($1, 1, false, false, false)`,
		ws.Add(1*time.Hour)); err != nil {
		t.Fatalf("합성 이벤트 적립: %v", err)
	}
	insertRollupKnowledge(t, r, "names-pending", "pending", ws.Add(1*time.Hour), nil)
	ka := insertRollupKnowledge(t, r, "names-active", "active", ws.Add(-3*24*time.Hour), nil)
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO meta (key, value) VALUES ($1, '1')`,
		"daily:approve_done:"+ws.Format("2006-01-02")); err != nil {
		t.Fatalf("일일 카운터 적립: %v", err)
	}
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO recall_events (knowledge_id, recalled_at) VALUES ($1, $2)`, ka, ws.Add(2*time.Hour)); err != nil {
		t.Fatalf("회상 이벤트 적립: %v", err)
	}
	insertRollupRead(t, r, ka, "hot", ws.Add(3*time.Hour))
	insertRollupRead(t, r, ka, "used", ws.Add(4*time.Hour))

	r.maybeRollupWeekly(ctx)
	got := rollupMetricNames(t, r, ws)
	want := []string{
		"approved", "coverage_pct", "fallback_pct", "hot_fresh_days",
		"pair_pct", "pending_in", "used_pct", "zero_pct",
	}
	if len(got) != len(want) {
		t.Fatalf("metric %d종 %v, want %d종 %v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("metric[%d] = %q, want %q(전체 %v)", i, got[i], want[i], got)
		}
	}
}

func TestWeeklyRollupQuietFailure(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	if _, err := r.pool.Exec(ctx, `DROP TABLE weekly_rollups`); err != nil {
		t.Fatalf("테이블 삭제: %v", err)
	}
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("패닉 발생: %v", rec)
		}
	}()
	r.maybeRollupWeekly(ctx)
	var n int
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM meta WHERE key = $1 AND value <> ''`, rollupGateKey).
		Scan(&n); err != nil {
		t.Fatalf("게이트 키 조회: %v", err)
	}
	if n != 0 {
		t.Fatal("실패 후 게이트 스탬프 — 재시도 하루 차단(stamp-then-fail 위반)")
	}
}

func insertRetrospectKnowledge(t *testing.T, r *Repo, hash, origin, status string) {
	t.Helper()
	if _, err := r.pool.Exec(context.Background(),
		`INSERT INTO knowledge (topic, summary, tags, confidence, content_hash, status, origin, ingested_at)
		 VALUES ($1, '합성 데모', ':a:', 0.9, $2, $3, $4, $5)`,
		"토픽-"+hash, hash, status, origin,
		lastWeekStart(time.Now().UTC()).Add(time.Hour)); err != nil {
		t.Fatalf("합성 회고 지식 적립(%s): %v", hash, err)
	}
}

func TestRollupRetrospectMetrics(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	resetRollupGateCache(t)
	ws := lastWeekStart(time.Now().UTC())

	insertRetrospectKnowledge(t, r, "retro-pend", "retrospect:git:abc1234", "pending")
	insertRetrospectKnowledge(t, r, "retro-act", "retrospect:incident:L12", "active")
	insertRetrospectKnowledge(t, r, "retro-imp", "import:seed.jsonl", "active")

	r.maybeRollupWeekly(ctx)
	if num, den := rollupRow(t, r, ws, "retrospect_in"); num != 2 || den != 1 {
		t.Fatalf("retrospect_in = (%d,%d), want (2,1)(retrospect origin pending+active 스냅숏 — 타 origin 제외)", num, den)
	}
	if num, den := rollupRow(t, r, ws, "retrospect_promoted"); num != 1 || den != 1 {
		t.Fatalf("retrospect_promoted = (%d,%d), want (1,1)(retrospect origin 중 active 행)", num, den)
	}
}
