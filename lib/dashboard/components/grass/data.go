package grass

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/wire"
)

var grassNowFn = func() time.Time { return time.Now().UTC() }

type grassMetricSpec struct {
	Key  string
	Days int
}

var grassMetricSpecs = []grassMetricSpec{
	{Key: "recall", Days: 90},
	{Key: "write", Days: 0},
	{Key: "pair", Days: 14},
}

type grassJSONDay struct {
	C int `json:"c"`
	L int `json:"l"`
}

type grassJSONMetric struct {
	Window int                     `json:"window"`
	Total  int                     `json:"total"`
	Days   map[string]grassJSONDay `json:"days"`
}

type grassCell struct {
	Date  string
	Count int
	Level int
	X     int
	Y     int
}

type grassMonth struct {
	X     int
	Key   string
	Label string
}

type GrassCardData struct {
	Empty  bool
	Total  int
	Cells  []grassCell
	Months []grassMonth
	JSON   string
}

func grassQuantiles(nonzero []int) [3]int {
	var th [3]int
	n := len(nonzero)
	if n == 0 {
		return th
	}
	for k := 1; k <= 3; k++ {
		idx := (n*k + 3) / 4
		if idx < 1 {
			idx = 1
		}
		if idx > n {
			idx = n
		}
		th[k-1] = nonzero[idx-1]
	}
	return th
}

func grassLevel(count int, th [3]int) int {
	if count <= 0 {
		return 0
	}
	switch {
	case count <= th[0]:
		return 1
	case count <= th[1]:
		return 2
	case count <= th[2]:
		return 3
	default:
		return 4
	}
}

func grassDaysWithLevels(counts map[string]int) map[string]grassJSONDay {
	nonzero := make([]int, 0, len(counts))
	for _, c := range counts {
		if c > 0 {
			nonzero = append(nonzero, c)
		}
	}
	grassSortInts(nonzero)
	th := grassQuantiles(nonzero)
	days := make(map[string]grassJSONDay, len(counts))
	for d, c := range counts {
		if c <= 0 {
			continue
		}
		days[d] = grassJSONDay{C: c, L: grassLevel(c, th)}
	}
	return days
}

func grassSortInts(s []int) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

func grassGridStart(now time.Time) time.Time {
	u := now.UTC()
	wd := (int(u.Weekday()) + 6) % 7
	monday := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -wd)
	return monday.AddDate(0, 0, -7*52)
}

func newGrassCardData(ctx context.Context, st wire.Store) *GrassCardData {
	now := grassNowFn()
	metrics := make(map[string]grassJSONMetric, len(grassMetricSpecs))
	anyTotal := 0
	for _, spec := range grassMetricSpecs {
		counts := map[string]int{}
		total := 0
		if rows, err := st.DailyRecallCounts(ctx, spec.Key, spec.Days); err == nil {
			for _, dc := range rows {
				counts[dc.Day.UTC().Format("2006-01-02")] += dc.Count
				total += dc.Count
			}
		}
		metrics[spec.Key] = grassJSONMetric{Window: spec.Days, Total: total, Days: grassDaysWithLevels(counts)}
		anyTotal += total
	}

	start := grassGridStart(now)
	def := metrics["recall"]
	cells := make([]grassCell, 0, 53*7)
	for i := 0; i < 53*7; i++ {
		day := start.AddDate(0, 0, i)
		date := day.Format("2006-01-02")
		c := grassCell{
			Date: date,
			X:    30 + (i/7)*14,
			Y:    24 + (i%7)*14,
		}
		if d, ok := def.Days[date]; ok {
			c.Count, c.Level = d.C, d.L
		}
		cells = append(cells, c)
	}

	months := make([]grassMonth, 0, 13)
	lastMonth := -1
	for col := 0; col < 53; col++ {
		monday := start.AddDate(0, 0, col*7)
		m := int(monday.Month())
		if col == 0 || m != lastMonth {
			months = append(months, grassMonth{X: 30 + col*14, Key: "grass.month." + strconv.Itoa(m), Label: strconv.Itoa(m) + "월"})
			lastMonth = m
		}
	}

	raw, err := json.Marshal(metrics)
	if err != nil {
		raw = []byte("{}")
	}
	return &GrassCardData{
		Empty:  anyTotal == 0,
		Total:  def.Total,
		Cells:  cells,
		Months: months,
		JSON:   string(raw),
	}
}

func init() {
	ops.RegisterServeSlot(grassCardTmpl)
}
