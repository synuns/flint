package knowledge

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

type ShadowPromoteReport struct {
	WouldPromote, Expire, Merge, Hold, ExcludedPreference int
	IDs                                                   []int
}

func ShadowPromote(ctx context.Context, st wire.Store, th store.Thresholds, now time.Time) (ShadowPromoteReport, error) {
	rows, err := wire.QueryOnce(ctx, st, `
		SELECT id, topic, summary, origin, valid_at, COALESCE(domain, '')
		FROM knowledge WHERE status = 'pending' AND invalid_at IS NULL
		ORDER BY valid_at, id`, nil)
	if err != nil {
		return ShadowPromoteReport{}, err
	}
	idx := buildTopicPrefixIndex(fetchActiveTopicRows(ctx, st))
	rep := ShadowPromoteReport{}
	for _, r := range rows {
		if len(r) < 5 {
			continue
		}
		it := pendingItem{
			Topic:   render.Text(fmt.Sprint(r[1])),
			Summary: render.Text(fmt.Sprint(r[2])),
			Origin:  render.Text(fmt.Sprint(r[3])),
		}
		fmt.Sscan(fmt.Sprint(r[0]), &it.ID)
		if ts, ok := cellToTime(r[4]); ok {
			it.ValidAt = ts.UTC()
		}
		v := verdictFor(it, th, now, idx)
		if it.ValidAt.IsZero() {
			v = pendingVerdict{"hold", "valid_at unparsable — data check required"}
		}
		domain := ""
		if len(r) > 5 {
			domain = strings.ToLower(strings.TrimSpace(fmt.Sprint(r[5])))
		}
		switch v.Kind {
		case "promote":
			if domain == "preference" {
				rep.ExcludedPreference++
				continue
			}
			rep.WouldPromote++
			rep.IDs = append(rep.IDs, it.ID)
		case "expire":
			rep.Expire++
		case "merge":
			rep.Merge++
		default:
			rep.Hold++
		}
	}
	return rep, nil
}

func shadowReportIDs(ids []int) string {
	parts := make([]string, len(ids))
	for i, v := range ids {
		parts[i] = fmt.Sprint(v)
	}
	return strings.Join(parts, ",")
}
