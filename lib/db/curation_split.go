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

type anchorEntry struct {
	text string
	id   int
}

type anchorGroup struct {
	word  string
	texts []string
	ids   []int
}

func anchorGroups(entries []anchorEntry, minGroup int) []anchorGroup {
	if len(entries) == 0 {
		return nil
	}
	wordTexts := map[string]map[string]bool{}
	for _, e := range entries {
		for w := range wordSet(NormalizeWorkTask(e.text)) {
			if wordTexts[w] == nil {
				wordTexts[w] = map[string]bool{}
			}
			wordTexts[w][e.text] = true
		}
	}
	var groups []anchorGroup
	for w, set := range wordTexts {
		if len(set)*2 > len(entries) {
			continue
		}
		if len(set) < minGroup {
			continue
		}
		texts := make([]string, 0, len(set))
		ids := make([]int, 0, len(set))
		idSeen := map[int]bool{}
		for _, e := range entries {
			if !set[e.text] || idSeen[e.id] {
				continue
			}
			idSeen[e.id] = true
			texts = append(texts, e.text)
			ids = append(ids, e.id)
		}
		groups = append(groups, anchorGroup{word: w, texts: texts, ids: ids})
	}
	if len(groups) == 0 {
		return nil
	}
	sort.Slice(groups, func(i, j int) bool {
		if len(groups[i].texts) != len(groups[j].texts) {
			return len(groups[i].texts) > len(groups[j].texts)
		}
		return groups[i].word < groups[j].word
	})
	if len(groups) > curationSubgroupMax {
		groups = groups[:curationSubgroupMax]
	}
	return groups
}

func (r *Repo) ClusterSubgroups(ctx context.Context, source, claim string, minBad, minGroup int) ([]Subgroup, error) {
	if minBad <= 0 {
		minBad = 1
	}
	rows, err := r.pool.Query(ctx,
		`SELECT k.id, k.topic, COALESCE(k.tags, '')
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
	var entries []anchorEntry
	for rows.Next() {
		var id int
		var topic, tags string
		if err := rows.Scan(&id, &topic, &tags); err != nil {
			return nil, fmt.Errorf("cluster subgroups: %w", err)
		}
		if curationSourceFromTags(tags) != source || seen[topic] {
			continue
		}
		seen[topic] = true
		entries = append(entries, anchorEntry{text: topic, id: id})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cluster subgroups: %w", err)
	}

	groups := anchorGroups(entries, minGroup)
	if len(groups) < 2 {
		return nil, nil
	}
	out := make([]Subgroup, 0, len(groups))
	for _, g := range groups {
		out = append(out, Subgroup{Pattern: g.word, Topics: g.texts, Count: len(g.texts)})
	}
	return out, nil
}
