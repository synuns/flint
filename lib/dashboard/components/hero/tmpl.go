package hero

import "github.com/synuns/flint/lib/dashboard"

const heroTmpl = `{{define "hero"}}<section class="hero" data-hero="hero">
{{if .Banner.Title}}
<div class="hero-banner is-alert" role="status">
<span class="banner-dot" aria-hidden="true"></span>
<div class="banner-dt">
<span class="banner-title">{{.Banner.Title}}</span>
<span class="banner-sub">{{.Banner.Sub}}</span>
</div>
<a class="banner-link" href="#flint-tab-health">{{.Banner.Link}}</a>
</div>
{{end}}
<div class="hero-stats">
{{range .Stats}}<div class="hero-stat{{if .Alert}} is-alert{{end}}">
<div class="stat-lr"><span class="stat-label" data-i18n="{{.Key}}">{{.Def}}</span><span class="help-btn" title="{{.Def}}">?</span></div>
<div class="stat-vr"><span class="stat-v"><span class="stat-value">{{.Value}}</span><span class="stat-unit">{{.Unit}}</span></span>{{if .Spark}}<svg class="spark" viewBox="0 0 20 36" preserveAspectRatio="none" aria-hidden="true"><path class="spark-fill" d="{{.SparkFill}}"/><path class="spark-line" d="{{.Spark}}"/></svg>{{end}}</div>
<div class="stat-sr">{{if .Delta}}<span class="delta-chip delta-chip--{{.DeltaTone}}">{{.Delta}}</span>{{end}}<span class="stat-note">{{.Note}}</span></div>
</div>
{{end}}</div>
<div class="hero-headline">
<span class="tag-chip" data-i18n="hero.headline_tag">세션 시작 요약</span>
<code class="mono" id="injection-preview">{{.Headline}}</code>
<span class="help-btn" title="{{.Headline}}">?</span>
</div>
</section>{{end}}`

func init() {
	dashboard.RegisterServeSlot(heroTmpl)
}
