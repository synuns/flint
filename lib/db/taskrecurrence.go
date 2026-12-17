package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type ProcMatch struct {
	ID    int
	Topic string
}

func (r *Repo) TaskInstanceCount(ctx context.Context, stateHash string) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM work_state WHERE state_hash = $1`, stateHash).Scan(&n); err != nil {
		return 0, fmt.Errorf("task instance count: %w", err)
	}
	return n, nil
}

func (r *Repo) ProceduresForTask(ctx context.Context, stateHash string, limit int) ([]ProcMatch, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT k.id, k.topic FROM knowledge k
		 WHERE k.invalid_at IS NULL AND k.status = 'active' AND k.claim = 'procedure'
		   AND k.payload->>'task_hash' = $1
		   AND COALESCE(k.payload->>'stub','') <> 'true'
		 ORDER BY (SELECT count(*) FROM recall_events re WHERE re.knowledge_id = k.id) DESC, k.id DESC
		 LIMIT $2`, stateHash, limit)
	if err != nil {
		return nil, fmt.Errorf("procedures for task: %w", err)
	}
	defer rows.Close()
	out := []ProcMatch{}
	for rows.Next() {
		var m ProcMatch
		if err := rows.Scan(&m.ID, &m.Topic); err != nil {
			return nil, fmt.Errorf("procedures for task: %w", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("procedures for task: %w", err)
	}
	return out, nil
}

func (r *Repo) MarkProceduresRecalled(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO recall_events (knowledge_id)
		 SELECT u FROM unnest($1::int[]) AS u
		 JOIN knowledge k ON k.id = u AND k.invalid_at IS NULL AND k.status = 'active'
		 WHERE NOT EXISTS (
		     SELECT 1 FROM recall_events re
		     WHERE re.knowledge_id = u AND re.recalled_at >= now() - interval '24 hours')`,
		ids); err != nil {
		return fmt.Errorf("mark procedures recalled: %w", err)
	}
	return nil
}

func (r *Repo) LatestOpenTaskHash(ctx context.Context, session string) (string, error) {
	sql := `SELECT state_hash FROM work_state WHERE status = 'open'`
	args := []any{}
	if session != "" {
		args = append(args, session)
		sql += ` AND session_label = $1`
	}
	sql += ` ORDER BY updated_at DESC, id DESC LIMIT 1`
	var hash string
	err := r.pool.QueryRow(ctx, sql, args...).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("latest open task hash: %w", err)
	}
	return hash, nil
}
