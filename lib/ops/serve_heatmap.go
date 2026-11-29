package ops

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/synuns/flint/lib/wire"
)

var heatBandNowFn = func() time.Time { return time.Now().UTC() }

type heatMetricSpec struct {
	Key  string
	Days int
}

var heatMetricSpecs = []heatMetricSpec{
	{Key: "recall", Days: 90},
	{Key: "write", Days: 0},
	{Key: "pair", Days: 14},
}

type heatJSONDay struct {
	C int `json:"c"`
	L int `json:"l"`
}

type heatJSONMetric struct {
	Window int                    `json:"window"`
	Total  int                    `json:"total"`
	Days   map[string]heatJSONDay `json:"days"`
}

type HeatCell struct {
	Date  string
	Count int
	Level int
	X     int
	Y     int
}

type HeatMonth struct {
	X     int
	Key   string
	Label string
}

type HeatBandData struct {
	Empty  bool
	Total  int
	Cells  []HeatCell
	Months []HeatMonth
	JSON   string
}

func heatQuantiles(nonzero []int) [3]int {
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

func heatLevel(count int, th [3]int) int {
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

func heatDaysWithLevels(counts map[string]int) map[string]heatJSONDay {
	nonzero := make([]int, 0, len(counts))
	for _, c := range counts {
		if c > 0 {
			nonzero = append(nonzero, c)
		}
	}
	sortInts(nonzero)
	th := heatQuantiles(nonzero)
	days := make(map[string]heatJSONDay, len(counts))
	for d, c := range counts {
		if c <= 0 {
			continue
		}
		days[d] = heatJSONDay{C: c, L: heatLevel(c, th)}
	}
	return days
}

func sortInts(s []int) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

func heatGridStart(now time.Time) time.Time {
	u := now.UTC()
	wd := (int(u.Weekday()) + 6) % 7
	monday := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -wd)
	return monday.AddDate(0, 0, -7*52)
}

func buildHeatBand(ctx context.Context, st wire.Store) *HeatBandData {
	now := heatBandNowFn()
	metrics := make(map[string]heatJSONMetric, len(heatMetricSpecs))
	anyTotal := 0
	for _, spec := range heatMetricSpecs {
		counts := map[string]int{}
		total := 0
		if rows, err := st.DailyRecallCounts(ctx, spec.Key, spec.Days); err == nil {
			for _, dc := range rows {
				counts[dc.Day.UTC().Format("2006-01-02")] += dc.Count
				total += dc.Count
			}
		}
		metrics[spec.Key] = heatJSONMetric{Window: spec.Days, Total: total, Days: heatDaysWithLevels(counts)}
		anyTotal += total
	}

	start := heatGridStart(now)
	def := metrics["recall"]
	cells := make([]HeatCell, 0, 53*7)
	for i := 0; i < 53*7; i++ {
		day := start.AddDate(0, 0, i)
		date := day.Format("2006-01-02")
		c := HeatCell{
			Date: date,
			X:    26 + (i/7)*12,
			Y:    16 + (i%7)*12,
		}
		if d, ok := def.Days[date]; ok {
			c.Count, c.Level = d.C, d.L
		}
		cells = append(cells, c)
	}

	months := make([]HeatMonth, 0, 13)
	lastMonth := -1
	for col := 0; col < 53; col++ {
		monday := start.AddDate(0, 0, col*7)
		m := int(monday.Month())
		if col == 0 || m != lastMonth {
			months = append(months, HeatMonth{X: 26 + col*12, Key: "grass.month." + strconv.Itoa(m), Label: strconv.Itoa(m) + "월"})
			lastMonth = m
		}
	}

	raw, err := json.Marshal(metrics)
	if err != nil {
		raw = []byte("{}")
	}
	return &HeatBandData{
		Empty:  anyTotal == 0,
		Total:  def.Total,
		Cells:  cells,
		Months: months,
		JSON:   string(raw),
	}
}

const heatBandTmpl = `{{define "heat_band"}}{{with .Heat}}<section class="card heat-card" data-heat-band data-metrics="{{.JSON}}">
<style>
.heat-card{display:flex;flex-direction:column;gap:10px}
.heat-head{display:flex;justify-content:space-between;align-items:flex-start;gap:12px;flex-wrap:wrap}
.heat-controls{display:inline-flex;gap:4px;border:1px solid var(--heat-border,#d1d5db);border-radius:8px;padding:2px}
.heat-controls button{border:0;background:transparent;border-radius:6px;padding:4px 10px;font:inherit;cursor:pointer;display:inline-flex;gap:6px;align-items:baseline}
.heat-controls button.active{background:var(--heat-active,#e5e7eb)}
.heat-win{font-size:11px;opacity:.7}
.heat-grid{width:100%;height:auto;display:block}
.heat-grid text{font-size:9px;fill:var(--heat-ink,#6b7280)}
.heat-c{cursor:pointer}
.heat-l0{fill:var(--heat-0,#e5e7eb)}.heat-l1{fill:var(--heat-1,#dbeafe)}.heat-l2{fill:var(--heat-2,#93c5fd)}.heat-l3{fill:var(--heat-3,#60a5fa)}.heat-l4{fill:var(--heat-4,#2563eb)}
.heat-c.heat-sel{stroke:var(--heat-sel,#111827);stroke-width:1.5px}
.heat-sw{width:10px;height:10px;border-radius:2px;display:inline-block}
.heat-sw.heat-l0{background:var(--heat-0,#e5e7eb)}.heat-sw.heat-l1{background:var(--heat-1,#dbeafe)}.heat-sw.heat-l2{background:var(--heat-2,#93c5fd)}.heat-sw.heat-l3{background:var(--heat-3,#60a5fa)}.heat-sw.heat-l4{background:var(--heat-4,#2563eb)}
.heat-foot{display:flex;justify-content:space-between;align-items:center;gap:12px;flex-wrap:wrap}
.heat-legend{display:inline-flex;align-items:center;gap:4px;font-size:12px;color:var(--heat-ink,#6b7280)}
.heat-empty{margin:0;color:var(--heat-ink,#6b7280);font-size:13px;display:flex;gap:8px;align-items:baseline}
</style>
<header class="heat-head">
<div>
<h2 data-i18n="grass.title">활동 잔디</h2>
<p class="muted"><span data-i18n="grass.span">최근 53주</span> · <span data-i18n="grass.subtitle_hint">지표별 일별 활동량</span></p>
</div>
<div class="heat-controls" role="group" aria-label="지표 전환" data-i18n-aria-label="grass.metric_group">
<button type="button" data-heat-metric="recall" class="active" aria-pressed="true"><span data-i18n="grass.metric.recall">회상</span><span class="heat-win" data-i18n="grass.range.recall">최근 90일</span></button>
<button type="button" data-heat-metric="write" aria-pressed="false"><span data-i18n="grass.metric.write">쓰기</span><span class="heat-win" data-i18n="grass.range.write">전체 기간</span></button>
<button type="button" data-heat-metric="pair" aria-pressed="false"><span data-i18n="grass.metric.combined">결합</span><span class="heat-win" data-i18n="grass.range.combined">최근 14일</span></button>
</div>
</header>
{{if .Empty}}<p class="heat-empty"><strong data-i18n="grass.empty.title">전 구간 0</strong><span data-i18n="grass.empty.body">첫 활동이 기록되면 잔디가 채워집니다</span></p>{{end}}
<svg class="heat-grid" viewBox="0 0 662 100" role="img" aria-label="활동 잔디 — 최근 53주 일별 활동" data-i18n-aria-label="grass.aria" preserveAspectRatio="xMidYMid meet">
{{range .Months}}<text x="{{.X}}" y="10" data-i18n="{{.Key}}">{{.Label}}</text>{{end}}<text x="0" y="25" data-i18n="grass.wd.mon">월</text><text x="0" y="49" data-i18n="grass.wd.wed">수</text><text x="0" y="73" data-i18n="grass.wd.fri">금</text>
{{range .Cells}}<rect class="heat-c heat-l{{.Level}}" data-date="{{.Date}}" x="{{.X}}" y="{{.Y}}" width="10" height="10" rx="2"><title>{{.Date}} · {{.Count}}</title></rect>
{{end}}</svg>
<footer class="heat-foot">
<span><span data-i18n="grass.total">총</span> <strong data-heat-total>{{.Total}}</strong></span>
<span class="heat-legend"><span data-i18n="grass.legend.less">적음</span><span class="heat-sw heat-l0"></span><span class="heat-sw heat-l1"></span><span class="heat-sw heat-l2"></span><span class="heat-sw heat-l3"></span><span class="heat-sw heat-l4"></span><span data-i18n="grass.legend.more">많음</span></span>
</footer>
<script>
(function () {
  function apply(band, key) {
    var data = {};
    try { data = JSON.parse(band.dataset.metrics || '{}'); } catch (e) { return; }
    var m = data[key];
    if (!m) return;
    var buttons = band.querySelectorAll('[data-heat-metric]');
    var total = band.querySelector('[data-heat-total]');
    band.querySelectorAll('.heat-c').forEach(function (c) {
      var d = m.days[c.getAttribute('data-date')];
      c.setAttribute('class', 'heat-c heat-l' + (d ? d.l : 0));
      var t = c.firstChild;
      if (t && t.nodeName.toLowerCase() === 'title') {
        t.textContent = c.getAttribute('data-date') + ' · ' + (d ? d.c : 0);
      }
    });
    if (total) { total.textContent = m.total.toLocaleString(); }
    buttons.forEach(function (b) {
      var on = b.getAttribute('data-heat-metric') === key;
      b.setAttribute('aria-pressed', on ? 'true' : 'false');
      b.classList.toggle('active', on);
    });
  }
  document.addEventListener('click', function (ev) {
    if (!ev.target || !ev.target.closest) return;
    var band = ev.target.closest('[data-heat-band]');
    if (!band) return;
    var b = ev.target.closest('[data-heat-metric]');
    if (b) { apply(band, b.getAttribute('data-heat-metric')); return; }
    var c = ev.target.closest('.heat-c');
    if (c) {
      band.querySelectorAll('.heat-c.heat-sel').forEach(function (s) { s.classList.remove('heat-sel'); });
      c.classList.add('heat-sel');
    }
  });
})();
</script>
</section>{{end}}{{end}}`

func init() {
	RegisterServeSlot(heatBandTmpl)
}
