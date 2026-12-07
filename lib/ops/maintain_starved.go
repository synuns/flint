package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

func maintainRunRecallStarved(ctx context.Context, r *maintainRequest, stdout io.Writer) int {
	return maintainRecallStarved(ctx, r.ms, stdout, r.days, r.limit)
}

type starvedItem struct {
	ID             int     `json:"id"`
	Topic          string  `json:"topic"`
	LastRecalledAt *string `json:"last_recalled_at"`
	AgeDays        int     `json:"age_days"`
	Suggest        string  `json:"suggest"`
}

const starvedListSQL = `
SELECT k.id, k.topic, re.last_at, COALESCE(re.last_at, k.ingested_at)
FROM knowledge k
LEFT JOIN (SELECT knowledge_id, max(recalled_at) AS last_at FROM recall_events GROUP BY knowledge_id) re
  ON re.knowledge_id = k.id
WHERE k.status = 'active' AND k.invalid_at IS NULL
  AND (re.last_at IS NULL OR re.last_at < $1)
ORDER BY COALESCE(re.last_at, k.ingested_at) ASC
LIMIT $2`

func maintainRecallStarved(ctx context.Context, ms wire.Store, stdout io.Writer, daysOverride, limit int) int {
	if limit <= 0 {
		limit = 20
	}
	th, err := wire.LoadThresholds(ctx, ms)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	days := th.StarvedDays
	if days <= 0 {
		days = store.DefaultThresholds().StarvedDays
	}
	if daysOverride > 0 {
		days = daysOverride
	}
	cutoff := db.DaysCutoff(days, time.Now())
	rows, err := wire.QueryOnce(ctx, ms, starvedListSQL, []any{cutoff, limit})
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	now := time.Now()
	items := []starvedItem{}
	for _, r := range rows {
		if len(r) < 4 {
			continue
		}
		id, ok := render.CellToInt(r[0])
		if !ok {
			continue
		}
		topic, _ := r[1].(string)
		last, lastOK := AnyToTime(r[2])
		if lastOK && !last.IsZero() && !last.Before(cutoff) {
			continue
		}
		ref, refOK := AnyToTime(r[3])
		if !refOK || ref.IsZero() {
			continue
		}
		ageDays := int(now.Sub(ref).Hours() / 24)
		suggest := "reaffirm"
		if !lastOK || last.IsZero() {
			if ageDays > days {
				suggest = "invalidate"
			}
		}
		var lastStr *string
		if lastOK && !last.IsZero() {
			s := last.UTC().Format(time.RFC3339)
			lastStr = &s
		}
		items = append(items, starvedItem{
			ID:             id,
			Topic:          clampAgeTopic(render.Text(topic)),
			LastRecalledAt: lastStr,
			AgeDays:        ageDays,
			Suggest:        suggest,
		})
	}
	out, mErr := json.Marshal(struct {
		Status  string        `json:"status"`
		Days    int           `json:"days"`
		Count   int           `json:"count"`
		Items   []starvedItem `json:"items"`
		Summary string        `json:"summary"`
	}{Status: "recall-starved", Days: days, Count: len(items), Items: items,
		Summary: fmt.Sprintf("%d starved row(s) (over %dd) — dispose via maintain --reaffirm/--invalidate (approval required)",
			len(items), days)})
	if mErr != nil {
		fmt.Fprintln(stdout, wire.ErrLine(mErr))
		return 1
	}
	fmt.Fprintln(stdout, string(out))
	return 0
}
