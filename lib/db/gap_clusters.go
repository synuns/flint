package db

import (
	"context"
	"fmt"
	"strings"
)

type GapCluster struct {
	Anchor   string
	Queries  []string
	Count    int
	Evidence []int
}

const GapCandidateTopicPrefix = "격차 후보: "

func (r *Repo) GapQueryClusters(ctx context.Context, minGroup int) ([]GapCluster, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT k.id, k.topic
		 FROM knowledge k
		 WHERE k.status = 'pending' AND k.invalid_at IS NULL
		   AND strpos(k.tags, ':gap-candidate:') > 0
		 ORDER BY k.id ASC`)
	if err != nil {
		return nil, fmt.Errorf("gap query clusters: %w", err)
	}
	defer rows.Close()

	var entries []anchorEntry
	for rows.Next() {
		var id int
		var topic string
		if err := rows.Scan(&id, &topic); err != nil {
			return nil, fmt.Errorf("gap query clusters: %w", err)
		}
		entries = append(entries, anchorEntry{
			text: strings.TrimPrefix(topic, GapCandidateTopicPrefix), id: id})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gap query clusters: %w", err)
	}

	groups := anchorGroups(entries, minGroup)
	if len(groups) == 0 {
		return nil, nil
	}
	out := make([]GapCluster, 0, len(groups))
	for _, g := range groups {
		evidence := g.ids
		if len(evidence) > curationEvidenceMax {
			evidence = evidence[:curationEvidenceMax]
		}
		out = append(out, GapCluster{
			Anchor: g.word, Queries: g.texts, Count: len(g.texts), Evidence: evidence,
		})
	}
	return out, nil
}
