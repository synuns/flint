package db

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/synuns/flint/lib/store"
)

const rollupGateKey = "last_rollup_at"

var rollupGateCheckedAt atomic.Int64

const rollupGateCacheTTL = time.Hour

func rollupGateDue(last string, now time.Time) bool {
	if last == "" {
		return true
	}
	t, err := time.Parse(time.RFC3339, last)
	if err != nil {
		return true
	}
	return gateStampDue(t, now)
}

func rollupGateProbe(now time.Time) bool {
	if last := rollupGateCheckedAt.Load(); last != 0 &&
		now.Sub(time.Unix(last, 0)) < rollupGateCacheTTL {
		return false
	}
	rollupGateCheckedAt.Store(now.Unix())
	return true
}

func lastWeekStart(now time.Time) time.Time {
	now = now.UTC()
	y, m, d := now.Date()
	monday := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	sinceMonday := (int(now.Weekday()) + 6) % 7
	return monday.Add(-time.Duration(sinceMonday+7) * 24 * time.Hour)
}

func (r *Repo) rollupLastWeek(ctx context.Context) error {
	ws := lastWeekStart(time.Now().UTC())
	we := ws.Add(7 * 24 * time.Hour)
	th, _ := r.thresholdsForPrune(ctx, thresholdKeyPairWindowMin)
	window := th.PairWindowMin
	if window <= 0 {
		window = store.DefaultThresholds().PairWindowMin
	}
	windowSecs := float64(window) * 60
	var den, zeroN, fallbackN, pairN int64

	err := r.pool.QueryRow(ctx, `
		SELECT count(*),
		       count(CASE WHEN zero THEN 1 END),
		       count(CASE WHEN fallback THEN 1 END),
		       count(CASE WHEN EXISTS (
		           SELECT 1 FROM knowledge k
		           WHERE k.ingested_at > read_events.ts
		             AND extract(epoch from (k.ingested_at - read_events.ts)) <= $3
		       ) THEN 1 END)
		FROM read_events
		WHERE ts >= $1 AND ts < $2`, ws, we, windowSecs).
		Scan(&den, &zeroN, &fallbackN, &pairN)
	if err != nil {
		return err
	}
	if den > 0 {
		for _, m := range []struct {
			name string
			num  int64
		}{
			{"zero_pct", zeroN},
			{"fallback_pct", fallbackN},
			{"pair_pct", pairN},
		} {
			if err := r.upsertWeeklyRollup(ctx, ws, m.name, m.num, den); err != nil {
				return err
			}
		}
	}
	if err := r.rollupMemoryMetrics(ctx, ws, we); err != nil {
		return err
	}
	return r.pruneWeeklyRollups(ctx)
}

func (r *Repo) upsertWeeklyRollup(ctx context.Context, ws time.Time, metric string, num, den int64) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO weekly_rollups (week_start, metric, num, den)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (week_start, metric)
		 DO UPDATE SET num = EXCLUDED.num, den = EXCLUDED.den`,
		ws, metric, num, den)
	return err
}

func (r *Repo) rollupMemoryMetrics(ctx context.Context, ws, we time.Time) error {
	var pendingIn int64
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM knowledge
		 WHERE status = 'pending' AND invalid_at IS NULL
		   AND ingested_at >= $1 AND ingested_at < $2`, ws, we).Scan(&pendingIn); err != nil {
		return err
	}
	if pendingIn > 0 {
		if err := r.upsertWeeklyRollup(ctx, ws, "pending_in", pendingIn, 1); err != nil {
			return err
		}
	}

	var approved int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(sum(value::bigint), 0) FROM meta
		 WHERE key >= $1 AND key < $2 AND value ~ '^[0-9]+$'`,
		"daily:approve_done:"+ws.Format("2006-01-02"),
		"daily:approve_done:"+we.Format("2006-01-02")).Scan(&approved); err != nil {
		return err
	}
	if approved > 0 {
		if err := r.upsertWeeklyRollup(ctx, ws, "approved", approved, 1); err != nil {
			return err
		}
	}

	var activeN int64
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM knowledge
		 WHERE status = 'active' AND invalid_at IS NULL`).Scan(&activeN); err != nil {
		return err
	}
	if activeN > 0 {
		var recalledActive int64
		if err := r.pool.QueryRow(ctx,
			`SELECT count(DISTINCT re.knowledge_id)
			 FROM recall_events re
			 JOIN knowledge k ON k.id = re.knowledge_id
			 WHERE re.recalled_at >= $1 AND re.recalled_at < $2
			   AND k.status = 'active' AND k.invalid_at IS NULL`, ws, we).Scan(&recalledActive); err != nil {
			return err
		}
		if err := r.upsertWeeklyRollup(ctx, ws, "coverage_pct", recalledActive, activeN); err != nil {
			return err
		}
	}

	var usedN, hotN int64
	if err := r.pool.QueryRow(ctx,
		`SELECT count(CASE WHEN kind = 'used' THEN 1 END),
		       count(CASE WHEN kind = 'hot' THEN 1 END)
		 FROM knowledge_reads
		 WHERE ts >= $1 AND ts < $2`, ws, we).Scan(&usedN, &hotN); err != nil {
		return err
	}
	if hotN > 0 {
		if err := r.upsertWeeklyRollup(ctx, ws, "used_pct", usedN, hotN); err != nil {
			return err
		}
	}

	var ageDays, hotReads int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(sum(round(extract(epoch from (kr.ts - k.ingested_at)) / 86400.0))::bigint, 0), count(*)
		 FROM knowledge_reads kr
		 JOIN knowledge k ON k.id = kr.knowledge_id
		 WHERE kr.kind = 'hot' AND kr.ts >= $1 AND kr.ts < $2`, ws, we).Scan(&ageDays, &hotReads); err != nil {
		return err
	}
	if hotReads > 0 {
		if err := r.upsertWeeklyRollup(ctx, ws, "hot_fresh_days", ageDays, hotReads); err != nil {
			return err
		}
	}

	var retroIn, retroPromoted int64
	if err := r.pool.QueryRow(ctx,
		`SELECT count(CASE WHEN status IN ('pending','active') THEN 1 END),
		       count(CASE WHEN status = 'active' THEN 1 END)
		 FROM knowledge
		 WHERE origin LIKE 'retrospect:%'`).Scan(&retroIn, &retroPromoted); err != nil {
		return err
	}
	if retroIn > 0 {
		if err := r.upsertWeeklyRollup(ctx, ws, "retrospect_in", retroIn, 1); err != nil {
			return err
		}
	}
	if retroPromoted > 0 {
		if err := r.upsertWeeklyRollup(ctx, ws, "retrospect_promoted", retroPromoted, 1); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) pruneWeeklyRollups(ctx context.Context) error {
	th, _ := r.thresholdsForPrune(ctx, thresholdKeyWeeklyRollupsRetD)
	cutoff := retentionCutoffDays(th.WeeklyRollupsRetentionD,
		store.DefaultThresholds().WeeklyRollupsRetentionD, time.Now().UTC())
	_, err := r.pool.Exec(ctx,
		`DELETE FROM weekly_rollups WHERE week_start < $1`, cutoff)
	return err
}

func (r *Repo) maybeRollupWeekly(ctx context.Context) {
	if !rollupGateProbe(time.Now().UTC()) {
		return
	}
	var last string
	_ = r.pool.QueryRow(ctx,
		`SELECT value FROM meta WHERE key = $1`, rollupGateKey).Scan(&last)
	if !rollupGateDue(last, time.Now().UTC()) {
		return
	}
	if err := r.rollupLastWeek(ctx); err != nil {
		return
	}
	_, _ = r.pool.Exec(ctx,
		`INSERT INTO meta (key, value) VALUES ($1, $2)
		 ON CONFLICT (key) DO UPDATE SET value = excluded.value`,
		rollupGateKey, time.Now().UTC().Format(time.RFC3339))
}
