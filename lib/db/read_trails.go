package db

import (
	"context"
	"fmt"
)

type ReadTrail struct {
	A        int
	B        int
	TopicA   string
	TopicB   string
	Sessions int
}

const readTrailPairMax = 3

func (r *Repo) ReadTrailPairs(ctx context.Context, minSessions int) ([]ReadTrail, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT r1.knowledge_id, r2.knowledge_id, ka.topic, kb.topic,
		       count(DISTINCT r1.session) AS sessions
		 FROM knowledge_reads r1
		 JOIN knowledge_reads r2
		   ON r2.session = r1.session AND r2.knowledge_id > r1.knowledge_id AND r2.kind = 'read'
		 JOIN knowledge ka ON ka.id = r1.knowledge_id AND ka.invalid_at IS NULL
		 JOIN knowledge kb ON kb.id = r2.knowledge_id AND kb.invalid_at IS NULL
		 WHERE r1.kind = 'read'
		 GROUP BY r1.knowledge_id, r2.knowledge_id, ka.topic, kb.topic
		 HAVING count(DISTINCT r1.session) >= $1
		 ORDER BY sessions DESC, r1.knowledge_id ASC, r2.knowledge_id ASC
		 LIMIT $2`, minSessions, readTrailPairMax)
	if err != nil {
		return nil, fmt.Errorf("read trail pairs: %w", err)
	}
	defer rows.Close()
	out := []ReadTrail{}
	for rows.Next() {
		var t ReadTrail
		if err := rows.Scan(&t.A, &t.B, &t.TopicA, &t.TopicB, &t.Sessions); err != nil {
			return nil, fmt.Errorf("read trail pairs: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read trail pairs: %w", err)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}
