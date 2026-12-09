package topbar

import "github.com/synuns/flint/lib/dashboard"

const topbarTmpl = `{{define "topbar"}}{{with .Topbar}}<header id="topbar" class="topbar">
<div class="brand" id="brand">
<span class="brand-mark" aria-hidden="true"><img src="/assets/mark.svg" alt="" width="16" height="16"></span>
<div class="brand-tx">
<span class="brand-name">flint</span>
<span class="brand-sub" data-i18n="nav.brand_sub">장기기억 계기판</span>
</div>
</div>
<span class="spacer"></span>
<details id="db-popover" class="db-popover">
<summary class="chip db-pill" id="db-chip"><span class="db-dot" aria-hidden="true"></span><span class="db-pill-t">{{if .EngineOK}}{{.EngineKind}} {{.EngineVersion}}{{else}}db{{end}}</span><span class="caret" aria-hidden="true">&#9662;</span></summary>
<div class="popover-body">
<p class="mono popover-engine">{{if .EngineOK}}{{.EngineKind}} {{.EngineVersion}}{{else}}db{{end}} &middot; {{.Days}}d &middot; poll {{.Poll}}s</p>
{{if .DBs}}<ul class="db-list">
{{range .DBs}}<li class="db-row{{if .Current}} is-current{{end}}"><span class="mono db-name">{{.Name}}</span></li>{{end}}
</ul>{{end}}
</div>
</details>
<span class="chip chip-asof"><span data-i18n="common.as_of">as of</span> <time class="mono">{{.GeneratedAt}}</time></span>
{{if .PollOn}}<span class="chip chip-poll"><span data-i18n="nav.auto_refresh_on">auto</span> <span class="mono poll-secs">{{.Poll}}s</span></span>{{end}}
<button type="button" class="switch" id="help-toggle" role="switch" aria-checked="true" data-i18n-aria-label="nav.show_help"><span class="switch-pill" aria-hidden="true"><span class="switch-knob"></span></span><span class="switch-label" data-i18n="nav.show_help">설명 보기</span></button>
<button type="button" class="btn btn-refresh" id="refresh" data-i18n="common.refresh">새로고침</button>
<button type="button" class="btn btn--icon" id="gear-btn" aria-label="Settings" data-i18n-aria-label="nav.settings">&#9881;&#65038;</button>
</header>{{end}}{{end}}`

func init() {
	dashboard.RegisterServeSlot(topbarTmpl)
}
