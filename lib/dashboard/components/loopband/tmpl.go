package loopband

const loopBandTmpl = `
{{define "loop_band"}}
<section class="loop-band" data-loop-band>
<header class="loop-head">
<h2 data-i18n="loop.title">기억 루프</h2>
<span class="loop-help" title="저장된 지식이 주입→회상→확장→증류·승인→재주입 순환으로 이어지는 정도" data-i18n-title="loop.help_tip">?</span>
<span class="loop-meta">
<span class="num">{{.LoopBand.Days}}</span><span data-i18n="loop.window_days_unit">일 창</span>
<span aria-hidden="true">&middot;</span>
<span data-i18n="loop.sessions">세션</span> <span class="num">{{.LoopBand.SessionsN}}</span><span data-i18n="loop.count_unit">개</span>
</span>
<span class="loop-hint" data-i18n="loop.detail_hint">단계를 클릭하면 지표 상세</span>
{{if not .LoopBand.HasData}}<span class="loop-badge" data-i18n="loop.fresh_store">신규 저장소</span>{{end}}
</header>
{{if .LoopBand.MeteringWarn}}<div class="loop-warn" role="alert" data-i18n="loop.metering_silent">계측 침묵 — metering이 관측되지 않습니다</div>{{end}}
<ol class="loop-pipeline">
{{range $s := .LoopBand.Stages}}
<li class="loop-stage">
<button type="button" class="loop-stage-btn" data-metric="{{$s.Metric}}" data-loop-toggle="{{$s.Metric}}" aria-expanded="false">
<span class="loop-stage-head">
<span class="loop-dot loop-dot--{{$s.Dot}}" aria-hidden="true"></span>
<span class="loop-stage-name" data-i18n="{{$s.NameKey}}">{{$s.Name}}</span>
</span>
<span class="loop-stage-subline">
<span class="loop-stage-sub" data-i18n="{{$s.SubKey}}">{{$s.Sub}}</span>
<span class="num loop-stage-calls">{{$s.Calls}}</span>
</span>
</button>
<div class="loop-detail" hidden data-loop-detail="{{$s.Metric}}" data-i18n="{{$s.DetailKey}}">{{$s.Detail}}</div>
</li>
{{if $s.Out}}
<li class="loop-trans" aria-label="{{$s.Out.Label}}">
<button type="button" class="loop-trans-btn" data-metric="{{$s.Out.Metric}}" data-loop-toggle="{{$s.Out.Metric}}" aria-expanded="false">
{{if $s.Out.NA}}<span class="loop-na" data-i18n="loop.na">해당 없음</span>{{else}}<span class="num loop-trans-pct">{{$s.Out.Pct}}%</span>{{end}}
<span class="loop-rate-label" data-i18n="{{$s.Out.RateKey}}">{{$s.Out.Label}}</span>
</button>
<div class="loop-detail" hidden data-loop-detail="{{$s.Out.Metric}}" data-i18n="{{$s.Out.DetailKey}}">{{$s.Out.Detail}}</div>
</li>
{{end}}
{{end}}
</ol>
<p class="loop-reinject"><span class="loop-return text-accent">&#8635;
{{if .LoopBand.ReinjectNA}}<span class="loop-na" data-i18n="loop.na">해당 없음</span>{{else}}<span class="num">{{.LoopBand.ReinjectPct}}%</span>{{end}}</span>
<span data-i18n="loop.reinject">재주입 항목</span>
<span class="loop-reinject-tail" data-i18n="loop.reinject_tail">→ 다음 세션 시작 주입으로 이어져 루프 유지</span></p>
<script>
(function () {
  document.addEventListener('click', function (ev) {
    var b = ev.target.closest('[data-loop-toggle]');
    if (!b) { return; }
    var d = document.querySelector('[data-loop-detail="' + b.getAttribute('data-loop-toggle') + '"]');
    if (!d) { return; }
    var open = d.hasAttribute('hidden');
    if (open) { d.removeAttribute('hidden'); } else { d.setAttribute('hidden', ''); }
    b.setAttribute('aria-expanded', open ? 'true' : 'false');
  });
})();
</script>
</section>
{{end}}
`
