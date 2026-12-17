package db

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

type CurationCluster struct {
	Source         string
	Claim          string
	Count          int
	BadRecall      int
	Evidence       []int
	EvidenceTopics []string
}

const curationEvidenceMax = 5

var curationSourceTagMap = []struct{ Tag, Source string }{
	{"hook", "hook"},
	{"manual", "manual"},
	{"mcp", "mcp"},
	{"correction", "correction"},
	{"gap-candidate", "gap"},
	{"vault_digest", "vault_digest"},
	{"pattern", "pattern"},
	{"curation", "curation"},
}

func curationSourceFromTags(tags string) string {
	for _, m := range curationSourceTagMap {
		if strings.Contains(tags, ":"+m.Tag+":") {
			return m.Source
		}
	}
	return "manual"
}

const curationBadSiblingSQL = `(SELECT count(*) FROM knowledge b
			 WHERE b.topic = k.topic AND b.id <> k.id
			   AND (b.invalid_at IS NOT NULL OR b.superseded_by IS NOT NULL)
			   AND EXISTS (SELECT 1 FROM recall_events rb WHERE rb.knowledge_id = b.id))`

func (r *Repo) CurationClusters(ctx context.Context, minCount, minBad int) ([]CurationCluster, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT k.id, k.claim, COALESCE(k.tags, ''), k.topic, `+curationBadSiblingSQL+` AS bad_recall
		 FROM knowledge k
		 WHERE k.status = 'active' AND k.invalid_at IS NULL
		   AND (SELECT count(*) FROM recall_events rk WHERE rk.knowledge_id = k.id) = 0
		   AND `+curationBadSiblingSQL+` >= $1
		 ORDER BY k.id ASC
		 LIMIT 20`, minBad)
	if err != nil {
		return nil, fmt.Errorf("curation clusters: %w", err)
	}
	defer rows.Close()

	type key struct{ source, claim string }
	type acc struct {
		count, bad int
		evidence   []int
		topics     []string
	}
	byKey := map[key]*acc{}
	for rows.Next() {
		var id int
		var claim, tags, topic string
		var bad int
		if err := rows.Scan(&id, &claim, &tags, &topic, &bad); err != nil {
			return nil, fmt.Errorf("curation clusters: %w", err)
		}
		k := key{curationSourceFromTags(tags), claim}
		a := byKey[k]
		if a == nil {
			a = &acc{}
			byKey[k] = a
		}
		a.count++
		a.bad += bad
		if len(a.evidence) < curationEvidenceMax {
			a.evidence = append(a.evidence, id)
			a.topics = append(a.topics, topic)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("curation clusters: %w", err)
	}

	out := make([]CurationCluster, 0, len(byKey))
	for k, a := range byKey {
		if minCount > 0 && a.count < minCount {
			continue
		}
		ev := a.evidence
		if ev == nil {
			ev = []int{}
		}
		tp := a.topics
		if tp == nil {
			tp = []string{}
		}
		out = append(out, CurationCluster{
			Source: k.source, Claim: k.claim, Count: a.count,
			BadRecall: a.bad, Evidence: ev, EvidenceTopics: tp,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		if out[i].Source != out[j].Source {
			return out[i].Source < out[j].Source
		}
		return out[i].Claim < out[j].Claim
	})
	return out, nil
}
