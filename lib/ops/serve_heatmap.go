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
			X:    30 + (i/7)*14,
			Y:    24 + (i%7)*14,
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
			months = append(months, HeatMonth{X: 30 + col*14, Key: "grass.month." + strconv.Itoa(m), Label: strconv.Itoa(m) + "월"})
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

const heatBandTmpl = `{{define "heat_band"}}{{with .Heat}}<section class="card heat-card" data-heat-band data-metric="recall" data-metrics="{{.JSON}}">
<style>
.heat-card{display:flex;flex-direction:column;gap:12px;position:relative}
.heat-head{display:flex;justify-content:space-between;align-items:center;gap:10px;flex-wrap:wrap}
.heat-head h2{margin:0}
.heat-help{width:14px;height:14px;background:var(--heat-help,var(--fill-muted));border-radius:7px;position:relative;flex-shrink:0}
.heat-help-q{position:absolute;left:4.5px;top:1px;font-size:9px;font-weight:600;color:var(--ink-2)}
.heat-controls{display:inline-flex;gap:2px;background:var(--bg);border-radius:9px;padding:3px;box-shadow:inset 0 0 0 1px var(--line)}
.heat-controls button{border:0;background:transparent;border-radius:7px;padding:5px 14px;font:inherit;cursor:pointer;display:flex;flex-direction:column;gap:1px;align-items:flex-start;color:var(--ink-2)}
.heat-controls button .heat-name{font-size:11px;font-weight:500}
.heat-controls button .heat-win{font-size:8px;color:var(--ink-3)}
.heat-controls button.active{background:var(--heat-seg,var(--card));box-shadow:inset 0 0 0 1px var(--line);color:var(--ink)}
.heat-controls button.active .heat-name{font-weight:600}
.heat-controls button.active .heat-win{color:var(--accent)}
.heat-grid{width:100%;height:auto;display:block}
.heat-grid text{font-size:9px;fill:var(--ink-3)}
.heat-c{cursor:pointer}
.heat-l0{fill:var(--heat-0,#232824)}.heat-l1{fill:var(--heat-1,#274A3B)}.heat-l2{fill:var(--heat-2,#35684F)}.heat-l3{fill:var(--heat-3,var(--chart-green))}.heat-l4{fill:var(--heat-4,#7FD6A8)}
.heat-c:hover,.heat-c.heat-sel{stroke:var(--heat-ring,var(--chart-green));stroke-width:1.5px}
.heat-sw{width:12px;height:12px;border-radius:3px;display:inline-block}
.heat-sw.heat-l0{background:var(--heat-0,#232824)}.heat-sw.heat-l1{background:var(--heat-1,#274A3B)}.heat-sw.heat-l2{background:var(--heat-2,#35684F)}.heat-sw.heat-l3{background:var(--heat-3,var(--chart-green))}.heat-sw.heat-l4{background:var(--heat-4,#7FD6A8)}
.heat-foot{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
.heat-total{font-family:var(--font-mono);font-size:11px;font-weight:600;color:var(--ink)}
.heat-spacer{flex:1 1 0}
.heat-legend{display:inline-flex;align-items:center;gap:4px;font-size:10px;color:var(--ink-3)}
.heat-empty{margin:0;color:var(--ink-3);font-size:13px;display:flex;gap:8px;align-items:baseline}
.heat-utc{background:var(--fill-muted);border-radius:5px;padding:2px 8px;font-size:9px;font-weight:600;color:var(--ink-3);white-space:nowrap}
.heat-tip{position:absolute;left:0;top:0;background:#26251F;border-radius:8px;box-shadow:0 4px 12px rgba(0,0,0,.33);padding:7px 10px;display:flex;flex-direction:column;gap:2px;white-space:nowrap;pointer-events:none;opacity:0;transition:opacity .12s;z-index:5}
.heat-tip.on{opacity:1}
.heat-tip-main{font-size:11px;font-weight:600;color:#D8E4DE}
.heat-tip-sub{font-size:9px;color:#9AA9A3}
</style>
<header class="heat-head">
<h2 data-i18n="grass.title">활동 잔디</h2>
<span class="heat-help" aria-hidden="true"><span class="heat-help-q">?</span></span>
<span class="heat-spacer"></span>
<div class="heat-controls" role="group" aria-label="지표 전환" data-i18n-aria-label="grass.metric_group">
<button type="button" data-heat-metric="recall" class="active" aria-pressed="true"><span class="heat-name" data-i18n="grass.metric.recall">회상</span><span class="heat-win" data-i18n="grass.range.recall">최근 90일</span></button>
<button type="button" data-heat-metric="write" aria-pressed="false"><span class="heat-name" data-i18n="grass.metric.write">쓰기</span><span class="heat-win" data-i18n="grass.range.write">전체 기간</span></button>
<button type="button" data-heat-metric="pair" aria-pressed="false"><span class="heat-name" data-i18n="grass.metric.combined">결합</span><span class="heat-win" data-i18n="grass.range.combined">최근 14일</span></button>
</div>
</header>
{{if .Empty}}<p class="heat-empty"><strong data-i18n="grass.empty.title">전 구간 0</strong><span data-i18n="grass.empty.body">첫 활동이 기록되면 잔디가 채워집니다</span></p>{{end}}
<svg class="heat-grid" viewBox="0 0 769 125" role="img" aria-label="활동 잔디 — 최근 53주 일별 활동" data-i18n-aria-label="grass.aria" preserveAspectRatio="xMidYMid meet">
{{range .Months}}<text x="{{.X}}" y="12" data-i18n="{{.Key}}">{{.Label}}</text>{{end}}<text x="0" y="47" data-i18n="grass.wd.mon">월</text><text x="0" y="75" data-i18n="grass.wd.wed">수</text><text x="0" y="103" data-i18n="grass.wd.fri">금</text>
{{range .Cells}}<rect class="heat-c heat-l{{.Level}}" data-date="{{.Date}}" x="{{.X}}" y="{{.Y}}" width="11" height="11" rx="3" aria-label="{{.Date}} · {{.Count}}"></rect>
{{end}}</svg>
<footer class="heat-foot">
<span class="heat-total"><span data-heat-foot-range data-i18n="grass.range.recall">최근 90일</span> <span data-i18n="grass.total">총</span> <span data-heat-foot-name data-i18n="grass.metric.recall">회상</span> <strong class="num" data-heat-total>{{.Total}}</strong>회</span>
<span class="heat-spacer"></span>
<span class="heat-legend"><span data-i18n="grass.legend.less">적음</span><span class="heat-sw heat-l0"></span><span class="heat-sw heat-l1"></span><span class="heat-sw heat-l2"></span><span class="heat-sw heat-l3"></span><span class="heat-sw heat-l4"></span><span data-i18n="grass.legend.more">많음</span></span>
<span class="heat-utc">UTC 기준</span>
</footer>
<div class="tooltip heat-tip" data-heat-tip hidden aria-hidden="true"><span class="heat-tip-main" data-heat-tip-main></span><span class="heat-tip-sub" data-heat-tip-sub></span></div>
<script>
(function () {
  function metrics(band) {
    try { return JSON.parse(band.dataset.metrics || '{}'); } catch (e) { return null; }
  }
  var SOURCES = { recall: 'recall_events', write: 'knowledge', pair: 'read_events' };
  var WD = ['일', '월', '화', '수', '목', '금', '토'];
  function tipDate(date) {
    var p = date.split('-');
    var d = new Date(date + 'T00:00:00Z');
    return parseInt(p[1], 10) + '월 ' + parseInt(p[2], 10) + '일 (' + WD[d.getUTCDay()] + ')';
  }
  function syncMeta(band, button) {
    var win = button.querySelector('.heat-win');
    var name = button.querySelector('.heat-name');
    var fw = band.querySelector('[data-heat-foot-range]');
    var fn = band.querySelector('[data-heat-foot-name]');
    if (win && fw) { fw.setAttribute('data-i18n', win.getAttribute('data-i18n')); fw.textContent = win.textContent; }
    if (name && fn) { fn.setAttribute('data-i18n', name.getAttribute('data-i18n')); fn.textContent = name.textContent; }
  }
  function apply(band, key) {
    var data = metrics(band);
    if (!data) return;
    var m = data[key];
    if (!m) return;
    band.setAttribute('data-metric', key);
    var buttons = band.querySelectorAll('[data-heat-metric]');
    var total = band.querySelector('[data-heat-total]');
    band.querySelectorAll('.heat-c').forEach(function (c) {
      var d = m.days[c.getAttribute('data-date')];
      c.setAttribute('class', 'heat-c heat-l' + (d ? d.l : 0));
      c.setAttribute('aria-label', c.getAttribute('data-date') + ' · ' + (d ? d.c : 0));
    });
    if (total) { total.textContent = m.total.toLocaleString(); }
    buttons.forEach(function (b) {
      var on = b.getAttribute('data-heat-metric') === key;
      b.setAttribute('aria-pressed', on ? 'true' : 'false');
      b.classList.toggle('active', on);
      if (on) syncMeta(band, b);
    });
  }
  function showTip(band, cell) {
    var tip = band.querySelector('[data-heat-tip]');
    if (!tip) return;
    var data = metrics(band);
    if (!data) return;
    var key = band.getAttribute('data-metric') || 'recall';
    var m = data[key] || {};
    var d = m.days ? m.days[cell.getAttribute('data-date')] : null;
    var active = band.querySelector('.heat-controls button.active .heat-name');
    var name = active ? active.textContent : key;
    var main = tip.querySelector('[data-heat-tip-main]');
    var sub = tip.querySelector('[data-heat-tip-sub]');
    if (main) { main.textContent = tipDate(cell.getAttribute('data-date')) + ' · ' + name + ' ' + (d ? d.c : 0) + '회'; }
    if (sub) { sub.textContent = name + ' · ' + (SOURCES[key] || 'recall_events'); }
    tip.hidden = false;
    tip.setAttribute('aria-hidden', 'false');
    tip.classList.add('on');
    var br = band.getBoundingClientRect(), cr = cell.getBoundingClientRect();
    var left = cr.left - br.left + cr.width / 2 - tip.offsetWidth / 2;
    left = Math.max(4, Math.min(left, br.width - tip.offsetWidth - 4));
    var top = cr.top - br.top - tip.offsetHeight - 6;
    if (top < 2) top = cr.top - br.top + cr.height + 6;
    tip.style.left = left + 'px';
    tip.style.top = top + 'px';
  }
  function hideTip(band) {
    var tip = band.querySelector('[data-heat-tip]');
    if (!tip) return;
    tip.classList.remove('on');
    tip.hidden = true;
    tip.setAttribute('aria-hidden', 'true');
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
  document.addEventListener('mouseover', function (ev) {
    if (!ev.target || !ev.target.closest) return;
    var cell = ev.target.closest('.heat-c');
    if (!cell) return;
    var band = cell.closest('[data-heat-band]');
    if (band) showTip(band, cell);
  });
  document.addEventListener('mouseout', function (ev) {
    if (!ev.target || !ev.target.closest) return;
    var cell = ev.target.closest('.heat-c');
    if (!cell) return;
    var to = ev.relatedTarget;
    if (to && to.closest && to.closest('.heat-c') === cell) return;
    var band = cell.closest('[data-heat-band]');
    if (band) hideTip(band);
  });
})();
</script>
</section>{{end}}{{end}}`

func init() {
	RegisterServeSlot(heatBandTmpl)
}
