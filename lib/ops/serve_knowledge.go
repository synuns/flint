package ops

import (
	"context"

	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/wire"
)

var knowledgeQueryFn = wire.QueryOnce

type KnowledgeCard struct {
	ID             int
	Topic          string
	Claim          string
	Origin         string
	Confidence     float64
	Tags           string
	RecallScore    float64
	ReadCount      int
	LastRecalledAt string
}

type KnowledgeListData struct {
	Items     []KnowledgeCard
	Total     int
	Truncated bool
}

type KnowledgeLink struct {
	Rel   string
	ID    int
	Topic string
}

type KnowledgeDetailData struct {
	Card         KnowledgeCard
	Content      string
	Links        []KnowledgeLink
	SupersededBy int
}

const knowledgeListSQL = `
	SELECT ak.id, ak.topic, k.claim, ak.origin, ak.confidence, ak.tags,
	       COALESCE(re.cnt, 0), ak.read_count, COALESCE(to_char(re.last_at, 'MM-DD'), '')
	FROM active_knowledge ak
	JOIN knowledge k ON k.id = ak.id
	LEFT JOIN (` + knowledge.RecallAggregateSQL + `) re ON re.knowledge_id = ak.id
	ORDER BY COALESCE(re.cnt, 0) DESC, ak.id DESC
	LIMIT $1`

const knowledgeCountSQL = `SELECT count(*) FROM active_knowledge`

const knowledgeDetailSQL = `
	SELECT ak.id, ak.topic, k.claim, ak.origin, ak.confidence, ak.tags,
	       COALESCE(re.cnt, 0), ak.read_count, COALESCE(to_char(re.last_at, 'MM-DD'), ''),
	       ak.summary, k.superseded_by
	FROM active_knowledge ak
	JOIN knowledge k ON k.id = ak.id
	LEFT JOIN (` + knowledge.RecallAggregateSQL + `) re ON re.knowledge_id = ak.id
	WHERE ak.id = $1`

const knowledgeLinksSQL = `
	SELECT kl.relation, kl.to_id, COALESCE(lk.topic, '')
	FROM knowledge_links kl
	LEFT JOIN active_knowledge lk ON lk.id = kl.to_id
	WHERE kl.from_id = $1
	ORDER BY kl.to_id`

func knowledgeCellString(v any) string {
	s, _ := v.(string)
	return s
}

func knowledgeCardFromRow(r []any) (KnowledgeCard, bool) {
	if len(r) < 9 {
		return KnowledgeCard{}, false
	}
	id, ok := render.CellToInt(r[0])
	if !ok {
		return KnowledgeCard{}, false
	}
	readCount, _ := render.CellToInt(r[7])
	recallScore, _ := render.CellToInt(r[6])
	return KnowledgeCard{
		ID:             id,
		Topic:          render.Masked(knowledgeCellString(r[1])),
		Claim:          render.Masked(knowledgeCellString(r[2])),
		Origin:         render.Masked(knowledgeCellString(r[3])),
		Confidence:     cellFloat(r[4]),
		Tags:           render.Masked(knowledgeCellString(r[5])),
		RecallScore:    float64(recallScore),
		ReadCount:      readCount,
		LastRecalledAt: render.Masked(knowledgeCellString(r[8])),
	}, true
}

func BuildKnowledgeList(ctx context.Context, st wire.Store, limit int) (KnowledgeListData, error) {
	if limit < 0 {
		limit = 0
	}
	rows, err := knowledgeQueryFn(ctx, st, knowledgeListSQL, []any{limit})
	if err != nil {
		return KnowledgeListData{}, err
	}
	items := make([]KnowledgeCard, 0, len(rows))
	for _, r := range rows {
		card, ok := knowledgeCardFromRow(r)
		if ok {
			items = append(items, card)
		}
	}
	countRows, err := knowledgeQueryFn(ctx, st, knowledgeCountSQL, nil)
	if err != nil {
		return KnowledgeListData{}, err
	}
	total := 0
	if len(countRows) > 0 && len(countRows[0]) > 0 {
		if v, ok := render.CellToInt(countRows[0][0]); ok {
			total = v
		}
	}
	return KnowledgeListData{Items: items, Total: total, Truncated: total > limit}, nil
}

func BuildKnowledgeDetail(ctx context.Context, st wire.Store, id int) (KnowledgeDetailData, bool) {
	rows, err := knowledgeQueryFn(ctx, st, knowledgeDetailSQL, []any{id})
	if err != nil || len(rows) == 0 {
		return KnowledgeDetailData{}, false
	}
	card, ok := knowledgeCardFromRow(rows[0])
	if !ok {
		return KnowledgeDetailData{}, false
	}
	supersededBy := 0
	if len(rows[0]) >= 11 {
		if v, ok := render.CellToInt(rows[0][10]); ok {
			supersededBy = v
		}
	}
	content := ""
	if len(rows[0]) >= 10 {
		content = render.Masked(knowledgeCellString(rows[0][9]))
	}
	return KnowledgeDetailData{
		Card:         card,
		Content:      content,
		Links:        knowledgeLinks(ctx, st, id),
		SupersededBy: supersededBy,
	}, true
}

func knowledgeLinks(ctx context.Context, st wire.Store, id int) []KnowledgeLink {
	rows, err := knowledgeQueryFn(ctx, st, knowledgeLinksSQL, []any{id})
	if err != nil {
		return nil
	}
	out := make([]KnowledgeLink, 0, len(rows))
	for _, r := range rows {
		if len(r) < 3 {
			continue
		}
		linkID, ok := render.CellToInt(r[1])
		if !ok {
			continue
		}
		out = append(out, KnowledgeLink{
			Rel:   render.Masked(knowledgeCellString(r[0])),
			ID:    linkID,
			Topic: render.Masked(knowledgeCellString(r[2])),
		})
	}
	return out
}
