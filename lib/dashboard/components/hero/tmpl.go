package hero

import "github.com/synuns/flint/lib/dashboard"

const heroTmpl = `{{define "hero"}}<section class="hero" data-hero="hero">
{{if .Banner.N}}
<div class="hero-banner is-alert" role="status">
<span class="banner-dot" aria-hidden="true"></span>
<div class="banner-dt">
<span class="banner-title" data-i18n-fmt="hero.banner.title" data-i18n-args="{{.Banner.N}}">건강 신호 {{.Banner.N}}건 — 확인 필요</span>
<span class="banner-sub">{{.Banner.SubParts}} <span data-i18n="hero.banner.sub_suffix">— 각 신호의 권고 조치는 행 클릭</span></span>
</div>
<label for="flint-tab-health" class="banner-link" data-i18n-fmt="hero.banner.link" data-i18n-args="{{.Banner.N}}">{{.Banner.N}}건 처리하기 →</label>
</div>
{{end}}
<div class="hero-stats">
{{range .Stats}}<div class="hero-stat{{if .Alert}} is-alert{{end}}">
<div class="stat-lr"><span class="stat-label" data-i18n="{{.Key}}">{{.Def}}</span><span class="help-btn" title="{{.Help}}" data-i18n-title="{{.HelpKey}}">?</span></div>
<div class="stat-vr"><span class="stat-v"><span class="stat-value">{{.Value}}</span>{{if eq .Key "hero.stat.hit_pct"}}<span class="stat-unit" data-i18n-fmt="hero.unit.pct_days" data-i18n-args="{{.Days}}">% · {{.Days}}일</span>{{else if eq .Key "hero.stat.dup_prevented"}}<span class="stat-unit" data-i18n-fmt="hero.unit.calls_days" data-i18n-args="{{.Days}}">회 · {{.Days}}일</span>{{else}}<span class="stat-unit" data-i18n="hero.unit.count">건</span>{{end}}</span>{{if .Spark}}<svg class="spark" viewBox="0 0 20 36" preserveAspectRatio="none" aria-hidden="true"><path class="spark-fill" d="{{.SparkFill}}"/><path class="spark-line" d="{{.Spark}}"/></svg>{{end}}</div>
<div class="stat-sr">{{if eq .Key "hero.stat.pending"}}<span class="delta-chip delta-chip--{{.DeltaTone}}" data-i18n-fmt="hero.delta.oldest" data-i18n-args="{{.MaxAge}}">최고령 +{{.MaxAge}}d</span>{{end}}{{if eq .Key "hero.stat.active"}}<span class="stat-note" data-i18n-fmt="hero.note.stale" data-i18n-args="{{.Days90}},{{.NeverRead}}">90일 미접근 {{.Days90}}건 · 무독 {{.NeverRead}}건</span>{{else if eq .Key "hero.stat.hit_pct"}}<span class="stat-note" data-i18n-fmt="hero.note.zero" data-i18n-args="{{.ZeroPct}}">빈 검색 {{.ZeroPct}}%</span>{{else if eq .Key "hero.stat.dup_prevented"}}{{if .Savings}}<span class="stat-note" data-i18n-fmt="hero.note.savings" data-i18n-args="{{.Savings}}">절약 ≈ {{.Savings}}</span>{{else}}<span class="stat-note">—</span>{{end}}{{else if eq .Key "hero.stat.pending"}}<span class="stat-note" data-i18n-fmt="hero.note.expiring" data-i18n-args="{{.ExpiringSoon}}">만료 임박 {{.ExpiringSoon}}건</span>{{end}}</div>
</div>
{{end}}</div>
<div class="hero-headline">
<span class="tag-chip" data-i18n="hero.headline_tag">세션 시작 요약</span>
<code class="mono" id="injection-preview" data-i18n-fmt="hero.headline_fmt" data-i18n-args="{{.Active}},{{.Pending}},{{.Decisions}}">[flint] 활성 {{.Active}} · 대기 {{.Pending}} · 최근 결정 {{.Decisions}} — 자세히: flint hot --full</code>
<span class="help-btn" title="세션 시작 시 주입되는 [flint] 헤드라인" data-i18n-title="hero.headline_hint">?</span>
</div>
</section>{{end}}`

func init() {
	dashboard.RegisterServeSlot(heroTmpl)
}
