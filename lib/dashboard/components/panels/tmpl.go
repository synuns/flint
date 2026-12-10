package panels

import "github.com/synuns/flint/lib/dashboard"

const panelsTmpl = `
{{define "panels_row"}}
<div class="panel-grid" data-panels-row>
<section class="card panel" data-area="recall-quality">
<header class="panel-head">
<h2 class="panel-title" data-i18n="panel.recall_quality">회상 품질</h2>
<span class="panel-help" aria-hidden="true" title="일별 검색 적중률 = (회상 reads − 빈 검색) ÷ 전체 reads. 빈 검색은 모르는 주제·못 찾음으로 분해. 완전 일치 = 회상 중 저장 지식 반환 비율, 1위 적중 = 적중 중 첫 순위 비율, MRR = 적중 순위 역수(1/순위)의 평균, 근접률 = 근접 히트의 reads 비율, 폴백률 = 폴백 검색 비율, 24시간 재사용 = 회상 지식의 24시간 내 재사용 비율, 주입→회상 연쇄 = 핫 주입이 회상으로 이어진 비율" data-i18n-title="panel.help.recall_quality">?</span>
<span class="panel-spacer"></span>
<span class="panel-metab mono">{{.Days}}<span data-i18n="panel.days_unit">일</span></span>
</header>
{{if .PanelLines.Hit}}<div class="line-chart">
<svg class="line-grid" viewBox="0 0 420 110" preserveAspectRatio="none" aria-hidden="true"><path d="M0 29.5h420v1h-420zM0 59.5h420v1h-420zM0 89.5h420v1h-420z"/></svg>
<svg class="line-zero" viewBox="0 0 420 110" preserveAspectRatio="none" aria-hidden="true"><path d="{{.PanelLines.Zero}}" fill="none" stroke="var(--chart-red)" stroke-width="1.2"/></svg>
<svg class="line-hit" viewBox="0 0 420 110" preserveAspectRatio="none" aria-hidden="true"><path d="{{.PanelLines.Hit}}" fill="none" stroke="var(--chart-green)" stroke-width="1.2"/></svg>
<svg class="line-hover" viewBox="0 0 420 110" preserveAspectRatio="none" aria-hidden="true">{{range .PanelLineDays}}<rect x="{{.X}}" y="0" width="{{.W}}" height="110" data-tip-title="{{.Date}}" data-tip-meta="적중 {{.Hit}} · 빈 검색 {{.Zero}}"/>{{end}}</svg>
</div>
<div class="xaxis">{{range .PanelAxis}}<span class="mono x">{{.}}</span>{{end}}</div>
<div class="legend">
<span class="lg"><span class="legend-dot" data-tone="hit"></span><span class="lt" data-i18n="panel.legend.hit_rate">검색 적중률</span></span>
<span class="lg"><span class="legend-dot" data-tone="zero"></span><span class="lt" data-i18n="panel.legend.zero_search">빈 검색</span></span>
</div>{{end}}
<div class="panel-divider"></div>
<div class="cause-title"><span data-i18n="panel.cause.title">빈 검색 원인 분해</span> · {{.PanelCause.Total}}<span data-i18n="panel.count_unit">건</span></div>
<div class="cause-stack">
<span class="cause-seg cause-seg--owned" style="width:{{.PanelCause.OwnedPct}}" data-tip-title="갖고 있지만 못 찾음" data-tip-meta="{{.PanelCause.OwnedN}}건 · {{.PanelCause.OwnedPct}}"></span>
<span class="cause-seg cause-seg--unowned" style="width:{{.PanelCause.UnownedPct}}" data-tip-title="모르는 주제" data-tip-meta="{{.PanelCause.UnownedN}}건 · {{.PanelCause.UnownedPct}}"></span>
</div>
<div class="cause-labels">
<span class="cl" data-tip-title="갖고 있지만 못 찾음" data-tip-meta="{{.PanelCause.OwnedN}}건 · {{.PanelCause.OwnedPct}}"><span class="legend-dot" data-tone="owned"></span><span data-i18n="panel.cause.owned">갖고 있지만 못 찾음</span> {{.PanelCause.OwnedN}}<span data-i18n="panel.count_unit">건</span> · {{.PanelCause.OwnedPct}}</span>
<span class="cl" data-tip-title="모르는 주제" data-tip-meta="{{.PanelCause.UnownedN}}건 · {{.PanelCause.UnownedPct}}"><span class="legend-dot" data-tone="unowned"></span><span data-i18n="panel.metric.zero_hit_unowned_pct">모르는 주제</span> {{.PanelCause.UnownedN}}<span data-i18n="panel.count_unit">건</span> · {{.PanelCause.UnownedPct}}</span>
</div>
<div class="mini-stats">
<div class="ms" data-tip-title="완전 일치" data-tip-meta="회상 중 저장 지식 반환 비율 (exact_pct)"><span class="ms-v num">{{.PanelSpecs.ExactPct}}</span><span class="ms-t" data-i18n="panel.specs.exact">완전 일치</span></div>
<div class="ms" data-tip-title="1위 적중" data-tip-meta="적중 중 첫 순위 비율 (top1_pct)"><span class="ms-v num">{{.PanelSpecs.Top1Pct}}</span><span class="ms-t" data-i18n="panel.specs.top1">1위 적중</span></div>
<div class="ms" data-tip-title="평균 순위 점수" data-tip-meta="적중 순위 역수(1/순위)의 평균 (mrr)"><span class="ms-v num">{{.PanelSpecs.MRR}}</span><span class="ms-t" data-i18n="panel.specs.mrr">평균 순위 점수</span></div>
</div>
<div class="mini-stats">
<div class="ms" data-tip-title="근접률" data-tip-meta="전체 회상 reads 중 근접 히트 비율 (near_pct)"><span class="ms-v num">{{.PanelSpecs.NearPct}}</span><span class="ms-t" data-i18n="panel.metric.near_pct">근접률</span></div>
<div class="ms" data-tip-title="폴백률" data-tip-meta="검색 중 폴백으로 처리된 비율 (fallback_pct)"><span class="ms-v num">{{.PanelSpecs.FallbackPct}}</span><span class="ms-t" data-i18n="panel.metric.fallback_pct">폴백률</span></div>
<div class="ms" data-tip-title="24시간 재사용" data-tip-meta="회상한 지식이 24시간 내 재사용으로 이어진 비율 (chain_pct)"><span class="ms-v num">{{.PanelSpecs.ChainPct}}</span><span class="ms-t" data-i18n="panel.metric.chain_pct">24시간 재사용</span></div>
</div>
<div class="panel-foot">
<span data-tip-title="주입→회상 연쇄" data-tip-meta="주입된 핫 헤드라인이 회상으로 이어진 비율 (hot_read_chain_pct)"><span data-i18n="panel.metric.hot_read_chain_pct">주입→회상 연쇄</span> {{.PanelSpecs.HotReadChainPct}}</span>
<span data-tip-title="검색 수" data-tip-meta="리포트 기간 회상 read 이벤트 수 (read_events_n)"><span data-i18n="panel.metric.read_events_n">검색 수</span> {{.PanelSpecs.ReadEventsN}}</span>
</div>
</section>
<section class="card panel" data-area="token-economy">
<header class="panel-head">
<h2 class="panel-title" data-i18n="panel.token_economy">토큰 경제</h2>
<span class="panel-help" aria-hidden="true" title="표면별 일일 주입 바이트 — 조회 주입(호출 시)·시작 요약(상시)·프로젝트 요약. 절약 하한 = 중복 차단 수 × 요약 평균 바이트, p95 = 최근 주입 크기의 상위 5%(표본 5건 미만이면 미표시)" data-i18n-title="panel.help.token_economy">?</span>
<span class="panel-spacer"></span>
<span class="panel-metab mono">{{.Days}}<span data-i18n="panel.days_unit">일</span> · <span data-i18n="panel.tok_note">런→토큰 ±30%</span></span>
</header>
{{if .PanelBars}}<div class="bar-chart">
{{range .PanelBars}}<div class="bar" data-tip-title="{{.Date}}" data-tip-meta="조회 {{.ReadS}} · 시작 {{.HotS}} · 요약 {{.BriefS}}"><span class="seg seg--read" style="height:{{.Read}}px"></span><span class="seg seg--hot" style="height:{{.Hot}}px"></span><span class="seg seg--brief" style="height:{{.Brief}}px"></span></div>{{end}}
</div>
<div class="xaxis">{{range .PanelAxis}}<span class="mono x">{{.}}</span>{{end}}</div>
<div class="legend">
<span class="lg"><span class="legend-dot" data-tone="read"></span><span class="lt" data-i18n="panel.legend.read_inject">조회 주입 (호출 시)</span></span>
<span class="lg"><span class="legend-dot" data-tone="hot"></span><span class="lt" data-i18n="panel.legend.hot_brief">시작 요약 (상시)</span></span>
<span class="lg"><span class="legend-dot" data-tone="brief"></span><span class="lt" data-i18n="panel.legend.project_brief">프로젝트 요약</span></span>
</div>{{end}}
<div class="panel-divider"></div>
<div class="budget-title" data-i18n="panel.budget.hot">시작 요약 예산</div>
<div class="budget-row">
<span class="budget-track" data-tip-title="시작 요약 예산" data-tip-meta="{{.PanelBudgets.Hot.Cur}} / {{.PanelBudgets.Hot.Max}} 런 · {{.PanelBudgets.Hot.Pct}}% — 세션 시작 핫 주입 상한"><span class="budget-fill" style="width:{{.PanelBudgets.Hot.Pct}}%"></span></span>
<span class="budget-gv num">{{.PanelBudgets.Hot.Cur}} / {{.PanelBudgets.Hot.Max}} <span data-i18n="panel.run_unit">런</span> · {{.PanelBudgets.Hot.Pct}}%</span>
</div>
<div class="budget-title" data-i18n="panel.budget.brief">프로젝트 요약 예산</div>
<div class="budget-row">
<span class="budget-track" data-tip-title="프로젝트 요약 예산" data-tip-meta="{{.PanelBudgets.Brief.Cur}} / {{.PanelBudgets.Brief.Max}} 런 · {{.PanelBudgets.Brief.Pct}}% — 프로젝트 요약 주입 상한"><span class="budget-fill" style="width:{{.PanelBudgets.Brief.Pct}}%"></span></span>
<span class="budget-gv num">{{.PanelBudgets.Brief.Cur}} / {{.PanelBudgets.Brief.Max}} <span data-i18n="panel.run_unit">런</span> · {{.PanelBudgets.Brief.Pct}}%</span>
</div>
<div class="cost-stats">
<div class="cs" data-tip-title="절약된 출력량" data-tip-meta="중복 차단 수 × 요약 평균 바이트 하한 (savings_lower_bound_bytes)"><span class="cs-v num">{{.PanelSpecs.Savings}}</span><span class="cs-t"><span data-i18n="panel.savings">절약된 출력량</span> <span class="cs-n">· <span data-i18n="panel.savings_sub">중복 차단 하한</span></span></span></div>
<div class="cs" data-tip-title="회상 주입 비용" data-tip-meta="적중 지식 주입 총량 (hit_injection_cost_bytes)"><span class="cs-v num">{{.PanelSpecs.InjectionCost}}</span><span class="cs-t"><span data-i18n="panel.inject_cost">회상 주입 비용</span> <span class="cs-n">· <span data-i18n="panel.inject_cost_sub">적중 지식 총량</span></span></span></div>
</div>
<div class="panel-divider"></div>
<div class="budget-title" data-i18n="panel.budget.p95">표면별 최대 주입 (p95)</div>
<div class="p95-row">
<div class="p95{{if not .PanelP95.ReadOK}} p95--empty{{end}}" data-tip-title="조회 p95" data-tip-meta="조회 주입 크기의 상위 5% (read.p95_bytes)">
<div class="p95-r"><span class="p95-v num"{{if not .PanelP95.ReadOK}} data-i18n="panel.p95.read_empty"{{end}}>{{.PanelP95.Read}}</span><span class="p95-spacer"></span>{{if .PanelP95.ReadOK}}<span class="p95-badge" data-i18n="panel.p95.enough">표본 충분</span>{{else}}<span class="p95-badge" data-i18n="panel.p95.insufficient">표본 부족</span>{{end}}</div>
{{if .PanelP95.ReadOK}}<span class="p95-l" data-i18n="panel.p95.read_desc">조회 주입의 상위 5% 크기</span>{{else}}<span class="p95-l" data-i18n="panel.p95.need_samples">최근 표본 5건 미만 — 수집되면 표시</span>{{end}}
</div>
<div class="p95{{if not .PanelP95.BriefOK}} p95--empty{{end}}" data-tip-title="프로젝트 요약 p95" data-tip-meta="프로젝트 요약 크기의 상위 5% (brief.p95_bytes)">
<div class="p95-r"><span class="p95-v num"{{if not .PanelP95.BriefOK}} data-i18n="panel.p95.brief_empty"{{end}}>{{.PanelP95.Brief}}</span><span class="p95-spacer"></span>{{if .PanelP95.BriefOK}}<span class="p95-badge" data-i18n="panel.p95.enough">표본 충분</span>{{else}}<span class="p95-badge" data-i18n="panel.p95.insufficient">표본 부족</span>{{end}}</div>
{{if .PanelP95.BriefOK}}<span class="p95-l" data-i18n="panel.p95.brief_desc">프로젝트 요약의 상위 5% 크기</span>{{else}}<span class="p95-l" data-i18n="panel.p95.need_samples">최근 표본 5건 미만 — 수집되면 표시</span>{{end}}
</div>
</div>
</section>
<section class="card panel" data-area="approval">
<header class="panel-head">
<h2 class="panel-title" data-i18n="panel.pending_queue">승인 대기</h2>
<span class="panel-help" aria-hidden="true" title="pending 큐 선두 6건 — 각 항목은 승급·병합·만료 판정 대기 중이며 만료 임박 항목은 경고 표시" data-i18n-title="panel.help.pending_queue">?</span>
<span class="panel-spacer"></span>
<span class="panel-metab mono">{{.Report.Counts.Pending}}<span data-i18n="panel.count_unit">건</span></span>
</header>
{{range $i, $it := .Tabs.Pending.Items}}{{if lt $i $.PendingPreviewLimit}}{{template "pending_row_item" $it}}{{end}}{{end}}
<div class="pfoot">
<span class="panel-spacer"></span>
<label for="flint-tab-pending" class="pfoot-more"><span data-i18n="panel.pending.view_all">전체</span> {{.Report.Counts.Pending}}<span data-i18n="panel.count_unit">건</span> <span data-i18n="panel.pending.view_link">보기 →</span></label>
<span class="pfoot-cnt"><span data-i18n="panel.pending.today_approved">오늘 승인</span> {{.Report.Curation.ApproveDone}} · <span data-i18n="panel.pending.expired">만료</span> {{.Report.Curation.MaintainExpire}}</span>
</div>
</section>
</div>
{{if .Tabs.Pending.Items}}<section class="pending-wide" data-area="approval-wide" hidden>
<header class="panel-head">
<h2 class="panel-title" data-i18n="panel.pending_queue">승인 대기</h2>
<span class="panel-spacer"></span>
<span class="panel-metab mono">{{.Report.Counts.Pending}}<span data-i18n="panel.count_unit">건</span></span>
</header>
{{if .PendingMore}}<p class="pending-wide-hint text-muted"><span class="num">+{{.PendingMore}}</span><span data-i18n="tab.pending">승인 대기</span></p>{{end}}
{{range $i, $it := .Tabs.Pending.Items}}{{if lt $i $.PendingPreviewLimit}}{{template "pending_row_item" $it}}{{end}}{{end}}
</section>{{end}}
{{end}}
{{define "pending_row_item"}}<div class="pending-card" data-id="{{.ID}}">
<div class="prow prow--head">
<span class="pending-row-id mono" id="id-{{.ID}}">#{{.ID}}</span>
<span class="pending-row-topic">{{.Topic}}</span>
<span class="panel-spacer"></span>
{{if eq .Verdict "expire"}}<span class="badge badge--alert" data-i18n="tab.pending.verdict.expire">만료</span>
{{else if .ExpiringSoon}}<span class="badge badge--warn" data-i18n="tab.pending.expiring_soon">만료 임박</span>
{{else if eq .Verdict "promote"}}<span class="badge badge--process" data-i18n="tab.pending.verdict.promote">승급 후보</span>
{{else if eq .Verdict "merge"}}<span class="badge badge--process" data-i18n="tab.pending.verdict.merge">병합 후보</span>
{{else}}<span class="badge badge--muted" data-i18n="tab.pending.verdict.hold">보류</span>{{end}}
</div>
<div class="prow prow--meta">
<span class="pending-row-meta"><span data-i18n="panel.pending.age_prefix">대기</span> +{{.AgeDays}}d · {{.Origin}}</span>
<span class="panel-spacer"></span>
{{if .ClaimSet}}<span class="claim-chip mono" data-tip-title="claim" data-tip-meta="{{.Claim}} — 승급 주장 유형">{{.Claim}}</span>
{{else}}<select class="claim-select" data-claim-select aria-label="claim" data-i18n-aria-label="tab.pending.claim_select">
<option value="" selected>claim?</option>
<option value="decision">decision</option>
<option value="procedure">procedure</option>
<option value="lesson">lesson</option>
<option value="event">event</option>
</select>{{end}}
<button type="button" class="pbtn pbtn--approve" data-action="approve" data-i18n="panel.pending.approve">승인</button>
<button type="button" class="pbtn pbtn--hold" data-action="hold" data-i18n="panel.pending.hold">보류</button>
</div>
</div>{{end}}
`

func init() {
	dashboard.RegisterServeSlot(panelsTmpl)
}
