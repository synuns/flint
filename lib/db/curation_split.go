package db

import (
	"context"
	"fmt"
	"sort"
)

type Subgroup struct {
	Pattern string
	Topics  []string
	Count   int
}

const curationSubgroupMax = 3

func (r *Repo) ClusterSubgroups(ctx context.Context, source, claim string, minBad, minGroup int) ([]Subgroup, error) {
	if minBad <= 0 {
		minBad = 1
	}
	rows, err := r.pool.Query(ctx,
		`SELECT k.topic, COALESCE(k.tags, '')
		 FROM knowledge k
		 WHERE k.status = 'active' AND k.invalid_at IS NULL AND k.claim = $2
		   AND (SELECT count(*) FROM recall_events rk WHERE rk.knowledge_id = k.id) = 0
		   AND `+curationBadSiblingSQL+` >= $1
		 ORDER BY k.id ASC`, minBad, claim)
	if err != nil {
		return nil, fmt.Errorf("cluster subgroups: %w", err)
	}
	defer rows.Close()

	seen := map[string]bool{}
	var topics []string
	for rows.Next() {
		var topic, tags string
		if err := rows.Scan(&topic, &tags); err != nil {
			return nil, fmt.Errorf("cluster subgroups: %w", err)
		}
		if curationSourceFromTags(tags) != source || seen[topic] {
			continue
		}
		seen[topic] = true
		topics = append(topics, topic)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cluster subgroups: %w", err)
	}
	if len(topics) == 0 {
		return nil, nil
	}

	wordTopics := map[string]map[string]bool{}
	for _, topic := range topics {
		for w := range wordSet(NormalizeWorkTask(topic)) {
			if wordTopics[w] == nil {
				wordTopics[w] = map[string]bool{}
			}
			wordTopics[w][topic] = true
		}
	}

	type anchor struct {
		word   string
		topics []string
	}
	var anchors []anchor
	for w, set := range wordTopics {
		if len(set)*2 > len(topics) {
			continue
		}
		if len(set) < minGroup {
			continue
		}
		list := make([]string, 0, len(set))
		for _, topic := range topics {
			if set[topic] {
				list = append(list, topic)
			}
		}
		anchors = append(anchors, anchor{word: w, topics: list})
	}
	if len(anchors) < 2 {
		return nil, nil
	}
	sort.Slice(anchors, func(i, j int) bool {
		if len(anchors[i].topics) != len(anchors[j].topics) {
			return len(anchors[i].topics) > len(anchors[j].topics)
		}
		return anchors[i].word < anchors[j].word
	})
	if len(anchors) > curationSubgroupMax {
		anchors = anchors[:curationSubgroupMax]
	}
	out := make([]Subgroup, 0, len(anchors))
	for _, a := range anchors {
		out = append(out, Subgroup{Pattern: a.word, Topics: a.topics, Count: len(a.topics)})
	}
	return out, nil
}
