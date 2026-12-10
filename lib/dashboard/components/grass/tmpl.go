package grass

const grassCardTmpl = `{{define "heat_band"}}{{with .Heat}}<section class="card heat-card" data-heat-band data-metric="recall" data-metrics="{{.JSON}}">
<style>
.heat-card{display:flex;flex-direction:column;gap:12px;position:relative}
.heat-grid{width:100%;height:auto;display:block}
.heat-grid text{font-size:9px;fill:var(--text-muted)}
.heat-c{cursor:pointer}
.heat-l0{fill:var(--heat-0,var(--grass-l0))}.heat-l1{fill:var(--heat-1,var(--grass-l1))}.heat-l2{fill:var(--heat-2,var(--grass-l2))}.heat-l3{fill:var(--heat-3,var(--grass-l3))}.heat-l4{fill:var(--heat-4,var(--grass-l4))}
.heat-c:hover,.heat-c.heat-sel{stroke:var(--heat-ring,var(--chart-green));stroke-width:1.5px}
.heat-sw{width:12px;height:12px;border-radius:3px;display:inline-block}
.heat-sw.heat-l0{background:var(--heat-0,var(--grass-l0))}.heat-sw.heat-l1{background:var(--heat-1,var(--grass-l1))}.heat-sw.heat-l2{background:var(--heat-2,var(--grass-l2))}.heat-sw.heat-l3{background:var(--heat-3,var(--grass-l3))}.heat-sw.heat-l4{background:var(--heat-4,var(--grass-l4))}
.heat-foot{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
.heat-total{font-family:var(--font-mono);font-size:11px;font-weight:600;color:var(--text-primary)}
.heat-spacer{flex:1 1 0}
.heat-legend{display:inline-flex;align-items:center;gap:4px;font-size:10px;color:var(--text-muted)}
.heat-empty{margin:0;color:var(--text-muted);font-size:13px;display:flex;gap:8px;align-items:baseline}
.heat-utc{background:var(--fill-muted);border-radius:5px;padding:2px 8px;font-size:9px;font-weight:600;color:var(--text-muted);white-space:nowrap}
.heat-tip{position:absolute;left:0;top:0;background:var(--tooltip-bg);border-radius:8px;box-shadow:0 4px 12px rgba(0,0,0,.33);padding:7px 10px;display:flex;flex-direction:column;gap:2px;white-space:nowrap;pointer-events:none;opacity:0;transition:opacity .12s;z-index:5}
.heat-tip.on{opacity:1}
.heat-tip-main{font-size:11px;font-weight:600;color:var(--tooltip-ink)}
.heat-tip-sub{font-size:9px;color:var(--tooltip-sub)}
</style>
<header class="heat-head">
<h2 data-i18n="grass.title">활동 잔디</h2>
<span class="heat-help" aria-hidden="true" title="지표별 일별 활동량 — 회상(회상 이벤트·최근 90일), 쓰기(지식 적재·전체 기간), 결합(회상 후 일정 창, 기본 30분 내 이어진 쓰기·최근 14일). 농도 1~4는 활동 있는 날의 사분위수 기준, UTC 집계" data-i18n-title="grass.help"><span class="heat-help-q">?</span></span>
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
<span class="heat-total"><span data-heat-foot-range data-i18n="grass.range.recall">최근 90일</span> <span data-i18n="grass.total">총</span> <span data-heat-foot-name data-i18n="grass.metric.recall">회상</span> <strong class="num" data-heat-total>{{.Total}}</strong><span data-i18n="grass.count_unit">회</span></span>
<span class="heat-spacer"></span>
<span class="heat-legend"><span data-i18n="grass.legend.less">적음</span><span class="heat-sw heat-l0"></span><span class="heat-sw heat-l1"></span><span class="heat-sw heat-l2"></span><span class="heat-sw heat-l3"></span><span class="heat-sw heat-l4"></span><span data-i18n="grass.legend.more">많음</span></span>
<span class="heat-utc" data-i18n="grass.utc_note">UTC 기준</span>
</footer>
<div class="tooltip heat-tip" data-heat-tip hidden aria-hidden="true"><span class="heat-tip-main" data-heat-tip-main></span><span class="heat-tip-sub" data-heat-tip-sub></span></div>
<script>
(function () {
  function metrics(band) {
    try { return JSON.parse(band.dataset.metrics || '{}'); } catch (e) { return null; }
  }
  var SOURCES = { recall: 'recall_events', write: 'knowledge', pair: 'read_events' };
  var WD = ['일', '월', '화', '수', '목', '금', '토'];
  var WDK = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat'];
  function t(key, fallback) {
    if (window.flint && window.flint.t) return window.flint.t(key, fallback);
    return fallback;
  }
  function tipDate(date) {
    var p = date.split('-');
    var d = new Date(date + 'T00:00:00Z');
    var w = t('grass.wd.' + WDK[d.getUTCDay()], WD[d.getUTCDay()]);
    return t('grass.tooltip_date', '{m}월 {d}일 ({w})').replace('{m}', parseInt(p[1], 10)).replace('{d}', parseInt(p[2], 10)).replace('{w}', w);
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
    if (main) { main.textContent = tipDate(cell.getAttribute('data-date')) + ' · ' + name + ' ' + (d ? d.c : 0) + t('grass.count_unit', '회'); }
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
