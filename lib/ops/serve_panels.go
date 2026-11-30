package ops

import (
	"errors"
	"math"
	"strconv"

	"github.com/synuns/flint/lib/knowledge"
)

const servePanelsTmpl = `
{{define "panels_row"}}
<div class="panel-grid" data-panels-row>
<section class="card panel" data-area="recall-quality">
<header class="panel-head">
<h2 class="panel-title" data-i18n="panel.recall_quality">회상 품질</h2>
<span class="panel-help" aria-hidden="true">?</span>
<span class="panel-spacer"></span>
<span class="panel-metab mono">{{.Days}}일</span>
</header>
{{if .PanelLines.Hit}}<div class="line-chart">
<svg class="line-grid" viewBox="0 0 420 110" preserveAspectRatio="none" aria-hidden="true"><path d="M0 29.5h420v1h-420zM0 59.5h420v1h-420zM0 89.5h420v1h-420z"/></svg>
<svg class="line-zero" viewBox="0 0 420 110" preserveAspectRatio="none" aria-hidden="true"><path d="{{.PanelLines.Zero}}" fill="none" stroke="var(--chart-red)" stroke-width="1.2"/></svg>
<svg class="line-hit" viewBox="0 0 420 110" preserveAspectRatio="none" aria-hidden="true"><path d="{{.PanelLines.Hit}}" fill="none" stroke="var(--chart-green)" stroke-width="1.2"/></svg>
</div>
<div class="xaxis">{{range .PanelAxis}}<span class="mono x">{{.}}</span>{{end}}</div>
<div class="legend">
<span class="lg"><span class="legend-dot" data-tone="hit"></span><span class="lt">검색 적중률</span></span>
<span class="lg"><span class="legend-dot" data-tone="zero"></span><span class="lt">빈 검색</span></span>
</div>{{end}}
<div class="panel-divider"></div>
<div class="cause-title">빈 검색 원인 분해 · {{.PanelCause.Total}}건</div>
<div class="cause-stack">
<span class="cause-seg cause-seg--owned" style="width:{{.PanelCause.OwnedPct}}"></span>
<span class="cause-seg cause-seg--unowned" style="width:{{.PanelCause.UnownedPct}}"></span>
</div>
<div class="cause-labels">
<span class="cl"><span class="legend-dot" data-tone="owned"></span>갖고 있지만 못 찾음 {{.PanelCause.OwnedN}}건 · {{.PanelCause.OwnedPct}}</span>
<span class="cl"><span class="legend-dot" data-tone="unowned"></span><span data-i18n="panel.metric.zero_hit_unowned_pct">모르는 주제</span> {{.PanelCause.UnownedN}}건 · {{.PanelCause.UnownedPct}}</span>
</div>
<div class="mini-stats">
<div class="ms"><span class="ms-v num">{{.PanelSpecs.ExactPct}}</span><span class="ms-t">완전 일치</span></div>
<div class="ms"><span class="ms-v num">{{.PanelSpecs.Top1Pct}}</span><span class="ms-t">1위 적중</span></div>
<div class="ms"><span class="ms-v num">{{.PanelSpecs.MRR}}</span><span class="ms-t">평균 순위 점수</span></div>
</div>
</section>
<section class="card panel" data-area="token-economy">
<header class="panel-head">
<h2 class="panel-title" data-i18n="panel.token_economy">토큰 경제</h2>
<span class="panel-help" aria-hidden="true">?</span>
<span class="panel-spacer"></span>
<span class="panel-metab mono">{{.Days}}일 · 런→토큰 ±30%</span>
</header>
{{if .PanelBars}}<div class="bar-chart">
{{range .PanelBars}}<div class="bar"><span class="seg seg--read" style="height:{{.Read}}px"></span><span class="seg seg--hot" style="height:{{.Hot}}px"></span><span class="seg seg--brief" style="height:{{.Brief}}px"></span></div>{{end}}
</div>
<div class="xaxis">{{range .PanelAxis}}<span class="mono x">{{.}}</span>{{end}}</div>
<div class="legend">
<span class="lg"><span class="legend-dot" data-tone="read"></span><span class="lt">조회 주입 (호출 시)</span></span>
<span class="lg"><span class="legend-dot" data-tone="hot"></span><span class="lt">시작 요약 (상시)</span></span>
<span class="lg"><span class="legend-dot" data-tone="brief"></span><span class="lt">프로젝트 요약</span></span>
</div>{{end}}
<div class="panel-divider"></div>
<div class="budget-title">시작 요약 예산</div>
<div class="budget-row">
<span class="budget-track"><span class="budget-fill" style="width:{{.PanelBudgets.Hot.Pct}}%"></span></span>
<span class="budget-gv num">{{.PanelBudgets.Hot.Cur}} / {{.PanelBudgets.Hot.Max}} 런 · {{.PanelBudgets.Hot.Pct}}%</span>
</div>
<div class="budget-title">프로젝트 요약 예산</div>
<div class="budget-row">
<span class="budget-track"><span class="budget-fill" style="width:{{.PanelBudgets.Brief.Pct}}%"></span></span>
<span class="budget-gv num">{{.PanelBudgets.Brief.Cur}} / {{.PanelBudgets.Brief.Max}} 런 · {{.PanelBudgets.Brief.Pct}}%</span>
</div>
<div class="cost-stats">
<div class="cs"><span class="cs-v num">{{.PanelSpecs.Savings}}</span><span class="cs-t">절약된 출력량 <span class="cs-n">· 중복 차단 하한</span></span></div>
<div class="cs"><span class="cs-v num">{{.PanelSpecs.InjectionCost}}</span><span class="cs-t">회상 주입 비용 <span class="cs-n">· 적중 지식 총량</span></span></div>
</div>
<div class="panel-divider"></div>
<div class="budget-title">표면별 최대 주입 (p95)</div>
<div class="p95-row">
<div class="p95{{if not .PanelP95.ReadOK}} p95--empty{{end}}">
<div class="p95-r"><span class="p95-v num">{{.PanelP95.Read}}</span><span class="p95-spacer"></span><span class="p95-badge">{{if .PanelP95.ReadOK}}표본 충분{{else}}표본 부족{{end}}</span></div>
<span class="p95-l">{{if .PanelP95.ReadOK}}조회 주입의 상위 5% 크기{{else}}최근 표본 5건 미만 — 수집되면 표시{{end}}</span>
</div>
<div class="p95{{if not .PanelP95.BriefOK}} p95--empty{{end}}">
<div class="p95-r"><span class="p95-v num">{{.PanelP95.Brief}}</span><span class="p95-spacer"></span><span class="p95-badge">{{if .PanelP95.BriefOK}}표본 충분{{else}}표본 부족{{end}}</span></div>
<span class="p95-l">{{if .PanelP95.BriefOK}}프로젝트 요약의 상위 5% 크기{{else}}최근 표본 5건 미만 — 수집되면 표시{{end}}</span>
</div>
</div>
</section>
<section class="card panel" data-area="approval">
<header class="panel-head">
<h2 class="panel-title" data-i18n="panel.pending_queue">승인 대기</h2>
<span class="panel-help" aria-hidden="true">?</span>
<span class="panel-spacer"></span>
<span class="panel-metab mono">{{.Report.Counts.Pending}}건</span>
</header>
{{range $i, $it := .Tabs.Pending.Items}}{{if lt $i 3}}{{template "pending_row_item" $it}}{{end}}{{end}}
<div class="pfoot">
<span class="panel-spacer"></span>
<span class="pfoot-more">전체 {{.Report.Counts.Pending}}건 보기 →</span>
<span class="pfoot-cnt">오늘 승인 {{.Report.Curation.ApproveDone}} · 만료 {{.Report.Curation.MaintainExpire}}</span>
</div>
</section>
</div>
{{if .Tabs.Pending.Items}}<section class="pending-wide" data-area="approval-wide" hidden>
<header class="panel-head">
<h2 class="panel-title" data-i18n="panel.pending_queue">승인 대기</h2>
<span class="panel-spacer"></span>
<span class="panel-metab mono">{{.Report.Counts.Pending}}건</span>
</header>
{{if .PendingMore}}<p class="pending-wide-hint text-muted"><span class="num">+{{.PendingMore}}</span><span data-i18n="tab.pending">승인 대기</span></p>{{end}}
{{range $i, $it := .Tabs.Pending.Items}}{{if lt $i 3}}{{template "pending_row_item" $it}}{{end}}{{end}}
</section>{{end}}
{{end}}
{{define "pending_row_item"}}<div class="pending-card">
<div class="prow prow--head">
<span class="pending-row-id mono" id="id-{{.ID}}">#{{.ID}}</span>
<span class="pending-row-topic">{{.Topic}}</span>
<span class="panel-spacer"></span>
{{if eq .Verdict "expire"}}<span class="vb vb--alert" data-i18n="tab.pending.verdict.expire">만료</span>
{{else if .ExpiringSoon}}<span class="vb vb--warn" data-i18n="tab.pending.expiring_soon">만료 임박</span>
{{else if eq .Verdict "promote"}}<span class="vb vb--process" data-i18n="tab.pending.verdict.promote">승급 후보</span>
{{else if eq .Verdict "merge"}}<span class="vb vb--process" data-i18n="tab.pending.verdict.merge">병합 후보</span>
{{else}}<span class="vb vb--muted" data-i18n="tab.pending.verdict.hold">보류</span>{{end}}
</div>
<div class="prow prow--meta">
<span class="pending-row-meta">대기 +{{.AgeDays}}d · {{.Origin}}</span>
<span class="panel-spacer"></span>
<button type="button" class="pbtn pbtn--approve">승인</button>
<button type="button" class="pbtn pbtn--hold">보류</button>
</div>
</div>{{end}}
`

const panelsPendingPreviewLimit = 3

const panelsChartHeight = 75

type panelSpecs struct {
	ExactPct      string
	Top1Pct       string
	MRR           string
	Savings       string
	InjectionCost string
}

type panelBar struct{ Read, Hot, Brief int }

type panelLines struct{ Hit, Zero string }

type panelCause struct {
	Total      int
	OwnedPct   string
	UnownedPct string
	OwnedN     int
	UnownedN   int
}

type panelBudget struct{ Cur, Max, Pct int }

type panelBudgets struct{ Hot, Brief panelBudget }

type panelP95 struct {
	Read    string
	Brief   string
	ReadOK  bool
	BriefOK bool
}

func panelsHumanBytes(n int) string {
	switch {
	case n < 1024:
		return strconv.Itoa(n) + "B"
	case n < 1024*1024:
		kb := float64(n) / 1024
		if kb == math.Trunc(kb) {
			return strconv.Itoa(int(kb)) + "KB"
		}
		return strconv.FormatFloat(kb, 'f', 1, 64) + "KB"
	default:
		mb := float64(n) / 1024 / 1024
		if mb == math.Trunc(mb) {
			return strconv.Itoa(int(mb)) + "MB"
		}
		return strconv.FormatFloat(mb, 'f', 1, 64) + "MB"
	}
}

func panelsPctStr(f float64) string {
	return strconv.FormatFloat(f, 'f', 1, 64) + "%"
}

func panelsShortDate(s string) string {
	if len(s) >= 6 {
		return s[5:]
	}
	return s
}

var panelsBudgetKVErr = errors.New("panels: budget override needs page-build store access")

func panelsBudgetKV(string, string) (string, error) { return "", panelsBudgetKVErr }

func (d servePageData) PanelSpecs() panelSpecs {
	e := d.Report.Effect
	return panelSpecs{
		ExactPct:      strconv.Itoa(e.ExactPct) + "%",
		Top1Pct:       strconv.Itoa(e.Top1Pct) + "%",
		MRR:           strconv.FormatFloat(e.MRR, 'f', 3, 64),
		Savings:       panelsHumanBytes(e.Cost.SavingsLowerBoundBytes),
		InjectionCost: panelsHumanBytes(e.Cost.HitInjectionCostBytes),
	}
}

func (d servePageData) PanelAxis() []string {
	days := d.Report.Days
	if len(days) == 0 {
		return nil
	}
	mid := days[len(days)/2]
	return []string{
		panelsShortDate(days[0].Date),
		panelsShortDate(mid.Date),
		panelsShortDate(days[len(days)-1].Date),
	}
}

func panelsLinePath(vals []int) string {
	if len(vals) < 2 {
		return ""
	}
	maxV := 1
	for _, v := range vals {
		if v > maxV {
			maxV = v
		}
	}
	path := ""
	step := 400.0 / float64(len(vals)-1)
	for i, v := range vals {
		x := 10.0 + float64(i)*step
		y := 100.0 - float64(v)/float64(maxV)*85.0
		if i == 0 {
			path = "M" + strconv.FormatFloat(x, 'f', 1, 64) + " " + strconv.FormatFloat(y, 'f', 1, 64)
		} else {
			path += " L" + strconv.FormatFloat(x, 'f', 1, 64) + " " + strconv.FormatFloat(y, 'f', 1, 64)
		}
	}
	return path
}

func (d servePageData) PanelLines() panelLines {
	var hit, zero []int
	for _, day := range d.Report.Days {
		hit = append(hit, day.Read-day.ReadZero)
		zero = append(zero, day.ReadZero)
	}
	return panelLines{Hit: panelsLinePath(hit), Zero: panelsLinePath(zero)}
}

func (d servePageData) PanelBars() []panelBar {
	if len(d.Report.Days) == 0 {
		return nil
	}
	maxTotal := 0
	for _, day := range d.Report.Days {
		total := day.ReadBytes + day.HotBytes + day.BriefBytes
		if total > maxTotal {
			maxTotal = total
		}
	}
	if maxTotal == 0 {
		return nil
	}
	bars := make([]panelBar, 0, len(d.Report.Days))
	for _, day := range d.Report.Days {
		bars = append(bars, panelBar{
			Read:  day.ReadBytes * panelsChartHeight / maxTotal,
			Hot:   day.HotBytes * panelsChartHeight / maxTotal,
			Brief: day.BriefBytes * panelsChartHeight / maxTotal,
		})
	}
	return bars
}

func (d servePageData) PanelCause() panelCause {
	unowned := d.Report.Effect.ZeroHitUnownedPct
	owned := 100 - unowned
	total := 0
	for _, day := range d.Report.Days {
		total += day.ReadZero
	}
	ownedN := int(float64(total) * owned / 100)
	return panelCause{
		Total:      total,
		OwnedPct:   panelsPctStr(owned),
		UnownedPct: panelsPctStr(unowned),
		OwnedN:     ownedN,
		UnownedN:   total - ownedN,
	}
}

func (d servePageData) PanelBudgets() panelBudgets {
	curHot, curBrief := 0, 0
	for _, day := range d.Report.Days {
		curHot += day.Hot
		curBrief += day.Brief
	}
	hotMax := knowledge.HotBudget(panelsBudgetKV)
	briefMax := knowledge.BriefBudget(panelsBudgetKV)
	pct := func(cur, max int) int {
		if max <= 0 {
			return 0
		}
		if cur >= max {
			return 100
		}
		return cur * 100 / max
	}
	return panelBudgets{
		Hot:   panelBudget{Cur: curHot, Max: hotMax, Pct: pct(curHot, hotMax)},
		Brief: panelBudget{Cur: curBrief, Max: briefMax, Pct: pct(curBrief, briefMax)},
	}
}

func (d servePageData) PanelP95() panelP95 {
	e := d.Report.Effect
	readOK := e.Cost.Read.P95Bytes > 0
	briefOK := e.Cost.Brief.P95Bytes > 0
	read := "조회 —"
	if readOK {
		read = panelsHumanBytes(e.Cost.Read.P95Bytes)
	}
	brief := "프로젝트 요약 —"
	if briefOK {
		brief = panelsHumanBytes(e.Cost.Brief.P95Bytes)
	}
	return panelP95{Read: read, Brief: brief, ReadOK: readOK, BriefOK: briefOK}
}

func (d servePageData) PendingMore() int {
	n := len(d.Tabs.Pending.Items) - panelsPendingPreviewLimit
	if n < 0 {
		return 0
	}
	return n
}

func init() {
	RegisterServeSlot(servePanelsTmpl)
}
