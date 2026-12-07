package db

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

func (r *Repo) BumpReads(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := r.pool.Exec(ctx,
		`UPDATE knowledge SET read_count = read_count + 1, last_read_at = now()
		 WHERE id = ANY($1)`, ids); err != nil {
		return fmt.Errorf("bump reads: %w", err)
	}
	return nil
}

func (r *Repo) RecordKnowledgeReads(ctx context.Context, ids []int, session, kind string) error {
	if len(ids) == 0 {
		return nil
	}
	switch kind {
	case "read", "hot", "used":
	default:
		return fmt.Errorf("record knowledge reads: invalid kind %q", kind)
	}
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO knowledge_reads (knowledge_id, session, kind)
		 SELECT u, $2, $3 FROM unnest($1::int[]) AS u`, ids, session, kind); err != nil {
		return fmt.Errorf("record knowledge reads: %w", err)
	}
	return nil
}

func (r *Repo) BumpRecallScores(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO recall_events (knowledge_id)
		 SELECT DISTINCT u FROM unnest($1::int[]) AS u`, ids); err != nil {
		return fmt.Errorf("bump recall scores: %w", err)
	}
	return nil
}

func (r *Repo) PruneRecallEvents(ctx context.Context, before time.Time) (int64, error) {
	n, err := transitionExecFn(ctx, r,
		`DELETE FROM recall_events WHERE recalled_at < $1`, before)
	if err != nil {
		return 0, fmt.Errorf("prune_recall_events: %w", err)
	}
	return n, nil
}

type RecallReplay struct {
	ID           int
	Score        int
	LastRecalled time.Time
}

func (r *Repo) ReplayRecallEvents(ctx context.Context, items []RecallReplay) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int, 0, len(items))
	scores := make([]int, 0, len(items))
	lasts := make([]*time.Time, 0, len(items))
	for _, it := range items {
		if it.ID <= 0 || it.Score <= 0 {
			continue
		}
		ids = append(ids, it.ID)
		scores = append(scores, it.Score)
		var last *time.Time
		if !it.LastRecalled.IsZero() {
			t := it.LastRecalled.UTC()
			last = &t
		}
		lasts = append(lasts, last)
	}
	if len(ids) == 0 {
		return nil
	}

	if _, err := r.pool.Exec(ctx,
		`INSERT INTO recall_events (knowledge_id, recalled_at)
		 SELECT u.id, COALESCE(u.last, now())
		 FROM unnest($1::int[], $2::int[], $3::timestamptz[]) AS u(id, score, last),
		      generate_series(1, u.score) g
		 WHERE u.score > 0`, ids, scores, lasts); err != nil {
		return fmt.Errorf("replay recall events: %w", err)
	}
	return nil
}

func (r *Repo) DailyRecallCounts(ctx context.Context, kind string, days int) ([]wire.DayCount, error) {
	switch kind {
	case "recall", "write", "pair":
	default:
		return nil, fmt.Errorf("daily recall counts: invalid kind %q", kind)
	}
	var sql string
	args := []any{}
	if days > 0 {
		args = append(args, DaysCutoff(days, time.Now().UTC()))
	}
	switch kind {
	case "recall":
		sql = `SELECT (recalled_at AT TIME ZONE 'UTC')::date, count(*)
			 FROM recall_events`
		if days > 0 {
			sql += ` WHERE recalled_at >= $1`
		}
		sql += ` GROUP BY 1 ORDER BY 1`
	case "write":
		sql = `SELECT (ingested_at AT TIME ZONE 'UTC')::date, count(*)
			 FROM knowledge`
		if days > 0 {
			sql += ` WHERE ingested_at >= $1`
		}
		sql += ` GROUP BY 1 ORDER BY 1`
	case "pair":
		mins := r.pairWindowMinutes(ctx)
		args = []any{}
		if days > 0 {
			args = append(args, DaysCutoff(days, time.Now().UTC()))
		}
		sql = `SELECT (e.ts AT TIME ZONE 'UTC')::date, count(*)
			 FROM read_events e
			 WHERE e.ts >= $1
			   AND EXISTS (SELECT 1 FROM knowledge k
			               WHERE k.ingested_at >= e.ts
			                 AND k.ingested_at <= e.ts + interval '` + strconv.Itoa(mins) + ` minutes')
			 GROUP BY 1 ORDER BY 1`
		if days <= 0 {
			sql = `SELECT (e.ts AT TIME ZONE 'UTC')::date, count(*)
			 FROM read_events e
			 WHERE EXISTS (SELECT 1 FROM knowledge k
			               WHERE k.ingested_at >= e.ts
			                 AND k.ingested_at <= e.ts + interval '` + strconv.Itoa(mins) + ` minutes')
			 GROUP BY 1 ORDER BY 1`
		}
	}
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("daily recall counts(%s): %w", kind, err)
	}
	defer rows.Close()
	out := []wire.DayCount{}
	for rows.Next() {
		var dc wire.DayCount
		if err := rows.Scan(&dc.Day, &dc.Count); err != nil {
			return nil, fmt.Errorf("daily recall counts(%s): scan: %w", kind, err)
		}
		dc.Day = dc.Day.UTC()
		out = append(out, dc)
	}
	return out, rows.Err()
}

func (r *Repo) pairWindowMinutes(ctx context.Context) int {
	def := store.DefaultThresholds().PairWindowMin
	var v string
	if err := r.pool.QueryRow(ctx,
		`SELECT value FROM meta WHERE key = 'pair_window_minutes'`).Scan(&v); err != nil {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n <= 0 {
		return def
	}
	return n
}
