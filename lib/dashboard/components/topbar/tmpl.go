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
<div class="popover-head">
{{if .EngineOK}}<span class="ph-title" data-i18n="nav.db.ok">flint DB · 정상</span>{{else}}<span class="ph-title" data-i18n="nav.db.check">flint DB · 확인 필요</span>{{end}}
<span class="spacer"></span>
<span class="ph-meta">v19 · <span data-i18n="nav.db.version_note">기준 정합</span></span>
</div>
<div class="pr-row"><span class="pr-dot" aria-hidden="true"></span><span class="pr-label" data-i18n="nav.pop.size">크기</span><span class="spacer"></span><span class="pr-val">47.2MB</span></div>
<div class="pr-row"><span class="pr-dot" aria-hidden="true"></span><span class="pr-label" data-i18n="nav.pop.rows">행</span><span class="spacer"></span><span class="pr-val">1,204</span></div>
<div class="pr-row"><span class="pr-dot" aria-hidden="true"></span><span class="pr-label" data-i18n="nav.pop.tables">테이블</span><span class="spacer"></span><span class="pr-val">17 + <span data-i18n="nav.pop.views_unit">뷰</span> 5</span></div>
<div class="pr-row"><span class="pr-dot" aria-hidden="true"></span><span class="pr-label" data-i18n="nav.pop.backup">백업</span><span class="spacer"></span><span class="pr-val">9<span data-i18n="nav.pop.hours_ago">시간 전</span></span></div>
<div class="popover-div" aria-hidden="true"></div>
<div class="popover-foot">
<span class="pf-status" data-i18n="nav.pop.doctor_ok">doctor: 정상 — 5체크 통과</span>
<span class="spacer"></span>
<label for="flint-tab-ops" class="pf-link" data-i18n="nav.pop.view_tables">테이블 보기 →</label>
</div>
</div>
</details>
<span class="chip chip-asof"><span data-i18n="common.as_of">as of</span> <time class="mono">{{.GeneratedAt}}</time></span>
{{if .PollOn}}<span class="chip chip-poll"><span data-i18n="nav.auto_refresh_on">auto</span> <span class="mono poll-secs">{{.Poll}}s</span></span>{{end}}
<button type="button" class="btn btn--icon btn-refresh" id="refresh" aria-label="새로고침" data-i18n-aria-label="common.refresh"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/></svg></button>
<button type="button" class="btn btn--icon" id="gear-btn" aria-label="Settings" data-i18n-aria-label="nav.settings">&#9881;&#65038;</button>
</header>{{end}}{{end}}`

func init() {
	dashboard.RegisterServeSlot(topbarTmpl)
}
