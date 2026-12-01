package graph

import "html/template"

var graphPageTmpl = template.Must(template.New("graph_page").Parse(`<!doctype html>
<html lang="ko">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>flint</title>
<link rel="stylesheet" href="/assets/tokens.css">
<link rel="stylesheet" href="/assets/base.css">
<link rel="stylesheet" href="/assets/components/topbar.css">
<link rel="stylesheet" href="/assets/components/hero.css">
<link rel="stylesheet" href="/assets/components/loop-band.css">
<link rel="stylesheet" href="/assets/components/grass.css">
<link rel="stylesheet" href="/assets/components/panels.css">
<link rel="stylesheet" href="/assets/components/tabs.css">
<link rel="stylesheet" href="/assets/components/graph.css">
<link rel="stylesheet" href="/assets/components/settings.css">
<style>
:root { --graph-pill: #22302A; --graph-pill-ink: #C7D2CC; --graph-panel: #161D19; --graph-line: #2E3833; --graph-mono-muted: #9AA9A3; }
.graph-main { max-width: 1440px; margin: 0 auto; padding: 28px; display: flex; flex-direction: column; gap: 14px; }
.graph-head-row { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; width: 100%; }
.graph-head-row h1 { margin: 0; font-size: 14px; font-weight: 600; color: var(--ink); }
.graph-help { border: 0; background: transparent; padding: 0; color: var(--ink-3); font-size: 11px; font-family: var(--font-label); line-height: 1; cursor: help; }
.graph-meta { font-family: var(--font-mono); font-size: 10px; color: var(--ink-2); display: flex; gap: 6px; flex-wrap: wrap; margin: 0; align-items: baseline; white-space: nowrap; }
.graph-filters { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin: 0 0 0 auto; }
.graph-filters .chip { display: inline-flex; align-items: center; gap: 6px; background: var(--graph-pill); color: var(--graph-pill-ink); border: 0; border-radius: 999px; padding: 5px 11px; font-family: var(--font-label); font-size: 11px; cursor: pointer; }
.graph-filters .chip--radius8 { border-radius: 8px; }
.graph-filters .chip:not(.chip--on) { opacity: 0.45; }
.graph-filters .chip .num { font-family: var(--font-mono); font-size: 11px; }
.dot { width: 8px; height: 8px; border-radius: 50%; display: inline-block; flex: none; }
.dot--refines { background: var(--accent); }
.dot--supports { background: var(--chart-blue); }
.dot--contradicts { background: var(--danger); }
.dot--duplicates { background: var(--chart-amber); }
.dot--lineage { background: var(--chart-gray); }
.graph-body { display: grid; grid-template-columns: 1fr 358px; gap: 18px; padding: 0 16px 16px 0; height: 700px; }
.graph-canvas-card { padding: 0; overflow: hidden; position: relative; border-radius: 12px; outline: 1px solid var(--graph-line); outline-offset: -1px; border: 0; box-shadow: none; }
.graph-canvas { position: relative; height: 640px; background: var(--card); }
.graph-canvas svg { width: 100%; height: 100%; display: block; }
.graph-empty, .graph-list { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; flex-direction: column; gap: 8px; color: var(--ink-2); }
.graph-list { align-items: flex-start; padding: 24px; overflow: auto; }
.graph-list ul { margin: 0; padding: 0 0 0 18px; }
.graph-list li { font-size: 13px; margin: 2px 0; }
.graph-legend { position: absolute; top: 16px; right: 16px; z-index: 4; background: var(--graph-panel); outline: 1px solid var(--graph-line); outline-offset: -1px; color: var(--graph-pill-ink); border-radius: 8px; padding: 10px 14px; display: flex; flex-direction: column; gap: 7px; width: 236px; }
.legend-row { display: flex; align-items: center; gap: 8px; font-size: 11px; }
.legend-kind { flex: none; }
.legend-sample { width: 18px; height: 0; box-sizing: content-box; flex: none; }
.legend-sample--refines { border-top: 2px solid var(--accent); }
.legend-sample--supports { border-top: 2px solid var(--chart-blue); }
.legend-sample--contradicts { border-top: 2px dashed var(--danger); }
.legend-sample--duplicates { border-top: 2px solid var(--chart-amber); }
.legend-sample--lineage { border-top: 2px solid var(--chart-gray); }
.graph-zoom { position: absolute; right: 12px; bottom: 12px; display: flex; align-items: center; background: var(--graph-panel); outline: 1px solid var(--graph-line); outline-offset: -1px; border-radius: 8px; height: 28px; }
.graph-zoom .btn { background: transparent; color: var(--graph-pill-ink); font-family: var(--font-mono); font-size: 11px; line-height: 1; padding: 0 8px; height: 28px; border: 0; }
.graph-zoom .num { color: var(--graph-pill-ink); font-size: 11px; min-width: 36px; text-align: center; }
.graph-fold-notice { position: absolute; left: 12px; bottom: 12px; font-size: 12px; color: var(--process); background: var(--process-bg); border-radius: 999px; padding: 2px 10px; }
.graph-tooltip { position: absolute; pointer-events: none; z-index: 5; width: 200px; max-width: 200px; border-radius: 8px; padding: 8px 10px; display: flex; flex-direction: column; gap: 3px; }
.graph-tooltip .tip-title { font-size: 12px; font-weight: 600; color: #F2F5F3; }
.graph-tooltip .tip-meta { font-family: var(--font-mono); font-size: 9px; color: var(--graph-mono-muted); }
.sr-only { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }
.iso-zone rect { fill: none; stroke: var(--graph-line); stroke-dasharray: 5 4; stroke-width: 1; }
.iso-zone text { font-family: var(--font-label); font-size: 10px; fill: var(--graph-mono-muted); }
.edge { fill: none; stroke-width: 1.5; }
.edge--refines { stroke: var(--accent); }
.edge--supports { stroke: var(--chart-blue); }
.edge--contradicts { stroke: var(--danger); stroke-dasharray: 5 4; }
.edge--duplicates { stroke: var(--chart-amber); }
.edge--lineage { stroke: var(--chart-gray); stroke-dasharray: 4 4; marker-end: url(#graph-arrow); }
.edge--dim { opacity: 0.12; }
.gnode circle { fill: var(--graph-pill); stroke-width: 2; cursor: pointer; }
.gnode--hot circle, .gnode--warm circle { stroke: var(--accent); }
.gnode--cold circle { fill: var(--graph-panel); stroke: var(--chart-gray); }
.gnode--never circle { fill: transparent; stroke: var(--graph-mono-muted); stroke-width: 1.5; }
.gnode--pending circle { fill: transparent; stroke: var(--graph-mono-muted); stroke-width: 1.5; }
.gnode--folded circle { stroke: var(--chart-gray); stroke-dasharray: 6 4; }
.gnode .ring { fill: none; stroke: var(--danger); stroke-width: 1.5; }
.gnode .halo { fill: none; stroke: var(--accent); stroke-width: 2; }
.gnode--selected circle { stroke: var(--accent); stroke-width: 3; }
.gnode text { fill: var(--graph-pill-ink); font-size: 11px; font-weight: 600; font-family: var(--font-label); text-anchor: middle; pointer-events: none; }
.gnode text.gid { font-family: var(--font-mono); fill: var(--graph-mono-muted); font-size: 9px; font-weight: 400; }
.gnode--dim { opacity: 0.25; }
.graph-rail { background: var(--graph-panel); outline: 1px solid var(--graph-line); outline-offset: -1px; border-radius: 10px; color: var(--graph-pill-ink); padding: 16px; display: flex; flex-direction: column; gap: 10px; min-width: 0; }
.graph-rail h2 { margin: 0; font-size: 11px; font-weight: 600; color: var(--graph-mono-muted); display: flex; align-items: center; }
.graph-rail-close { background: transparent; border: 0; color: var(--graph-mono-muted); font-size: 14px; line-height: 1; cursor: pointer; margin-left: auto; padding: 0; }
.graph-rail h3 { margin: 0; font-size: 15px; font-weight: 600; color: #F2F5F3; }
.graph-rail h4 { margin: 4px 0 0; font-size: 11px; font-weight: 600; color: var(--graph-mono-muted); font-family: var(--font-label); }
.graph-rail dl { margin: 0; display: grid; grid-template-columns: auto 1fr; gap: 6px 12px; font-size: 13px; }
.graph-rail dt { color: var(--graph-mono-muted); }
.graph-rail dd { margin: 0; font-family: var(--font-mono); }
.graph-rail .hint { color: var(--graph-mono-muted); font-size: 11px; line-height: 18px; margin: 0; }
.graph-rail-chips { display: flex; gap: 6px; flex-wrap: wrap; }
.graph-rail-chip { background: var(--graph-pill); color: var(--graph-pill-ink); font-family: var(--font-mono); font-size: 10px; border-radius: 999px; padding: 3px 9px; }
.graph-rail ul { margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 6px; }
.graph-rail li { background: var(--graph-pill); border-radius: 8px; padding: 6px 10px; display: flex; gap: 8px; align-items: center; }
.graph-rail li .dot { width: 7px; height: 7px; flex: none; }
.graph-rail .rel { font-size: 10px; color: var(--graph-mono-muted); width: 72px; flex: none; }
.graph-rail .target { font-size: 11px; color: var(--graph-pill-ink); }
.graph-lineage { margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 4px; }
.graph-lineage li { background: var(--graph-pill); border-radius: 6px; padding: 5px 10px; font-family: var(--font-mono); font-size: 10px; color: var(--graph-pill-ink); display: flex; gap: 6px; }
.graph-lineage li.graph-lineage--current { background: var(--accent-bg); color: var(--accent); font-weight: 600; }
.graph-lineage li .mark { color: var(--graph-mono-muted); flex: none; }
.graph-lineage li.graph-lineage--current .mark { color: var(--accent); }
.graph-cta { display: block; margin-top: auto; }
.graph-cta a { display: block; text-align: center; background: var(--accent); color: #FFFFFF; border-radius: 8px; padding: 9px 14px; font-size: 12px; font-weight: 600; text-decoration: none; }
.graph-badge--danger { background: var(--danger); color: #fff; border-radius: 999px; font-size: 11px; padding: 1px 8px; }
[data-theme="dark"] .graph-badge--danger { color: #101311; }
.graph-footer { margin: 0; font-size: 11px; color: var(--ink-3); }
@media (max-width: 1024px) { .graph-body { grid-template-columns: 1fr; height: auto; padding: 16px; gap: 16px; } .graph-canvas { height: 640px; } }
</style>
</head>
<body data-poll="{{.Poll}}">
<header class="topbar">
  <span class="brand">flint</span>
  <span class="meta" id="graph-asof"></span>
  <span class="spacer"></span>
  <a class="btn" href="/" data-i18n="nav.dashboard">대시보드</a>
  <button class="btn" id="graph-refresh" data-i18n="common.refresh">새로고침</button>
</header>
<main class="graph-main">
  <section class="graph-head">
    <div class="graph-head-row">
      <h1 data-i18n="graph.title">지식 그래프</h1>
      <button class="graph-help" id="graph-help" type="button" title="그래프 안내" data-i18n-title="graph.help" aria-label="그래프 안내" data-i18n-aria-label="graph.help">?</button>
      <p class="graph-meta">
        <span data-i18n="hero.stat.active">활성 지식</span>
        <span class="num" id="graph-n-active"></span>
        <span aria-hidden="true">·</span>
        <span data-i18n="graph.filter.relations">관계</span>
        <span class="num" id="graph-n-edges"></span>
        <span aria-hidden="true">·</span>
        <span data-i18n="graph.lineage">계보</span>
        <span class="num" id="graph-n-lineage"></span>
        <span aria-hidden="true">·</span>
        <span data-i18n="graph.isolated">고립 지식</span>
        <span class="num" id="graph-n-isolated"></span>
      </p>
      <div class="graph-filters" id="graph-filters">
        <button class="chip chip--on" data-rel="refines"><span class="dot dot--refines"></span><span data-i18n="graph.relation.refines">정련</span></button>
        <button class="chip chip--on" data-rel="supports"><span class="dot dot--supports"></span><span data-i18n="graph.relation.supports">지지</span></button>
        <button class="chip chip--on" data-rel="contradicts"><span class="dot dot--contradicts"></span><span data-i18n="graph.relation.contradicts">모순</span></button>
        <button class="chip chip--on" data-rel="duplicates"><span class="dot dot--duplicates"></span><span data-i18n="graph.relation.duplicates">중복</span></button>
        <span class="chip chip--radius8 graph-axis-chip" data-i18n="graph.axis.lineage">축 · 계보 층위 ▾</span>
        <button class="chip chip--radius8 graph-view-chip" id="graph-view-toggle" type="button">
          <span data-i18n="graph.view">보기</span>
          <span>·</span>
          <span class="num" id="graph-view-mode" data-i18n="graph.view.all">전체</span>
          <span aria-hidden="true">▾</span>
        </button>
      </div>
    </div>
  </section>
  <section class="card graph-canvas-card">
    <div class="graph-body">
      <div class="graph-canvas" id="graph-canvas">
        <svg id="graph-svg" role="img" aria-label="knowledge graph"></svg>
        <div class="graph-empty" id="graph-empty" hidden>
          <p data-i18n="graph.empty">표시할 지식이 없습니다</p>
        </div>
        <div class="graph-list" id="graph-list" hidden></div>
        <div class="graph-tooltip tooltip" id="graph-tooltip" hidden></div>
        <div class="graph-legend" id="graph-legend">
          <div class="legend-row"><span class="legend-sample legend-sample--refines"></span><span class="legend-kind">refines</span><span aria-hidden="true">—</span><span data-i18n="graph.relation.refines">정제(방향)</span></div>
          <div class="legend-row"><span class="legend-sample legend-sample--supports"></span><span class="legend-kind">supports</span><span aria-hidden="true">—</span><span data-i18n="graph.relation.supports">지지</span></div>
          <div class="legend-row"><span class="legend-sample legend-sample--contradicts"></span><span class="legend-kind">contradicts</span><span aria-hidden="true">—</span><span data-i18n="graph.relation.contradicts">모순</span></div>
          <div class="legend-row"><span class="legend-sample legend-sample--duplicates"></span><span class="legend-kind">duplicates</span><span aria-hidden="true">—</span><span data-i18n="graph.relation.duplicates">중복</span></div>
          <div class="legend-row"><span class="legend-sample legend-sample--lineage"></span><span data-i18n="graph.lineage">대체 계보(구→신)</span></div>
        </div>
        <div class="graph-zoom" id="graph-zoom">
          <button class="btn" id="graph-zoom-out" type="button"><span aria-hidden="true">−</span><span class="sr-only" data-i18n="graph.zoom_out">축소</span></button>
          <span class="num" id="graph-zoom-level">100%</span>
          <button class="btn" id="graph-zoom-in" type="button"><span aria-hidden="true">+</span><span class="sr-only" data-i18n="graph.zoom_in">확대</span></button>
        </div>
        <div class="graph-fold-notice" id="graph-fold-notice" hidden><span data-i18n="graph.fold_notice">노드가 많아 일부를 접었습니다</span></div>
      </div>
      <aside class="graph-rail">
        <h2><span data-i18n="graph.node_detail">노드 상세</span><button class="graph-rail-close" id="graph-rail-close" type="button" aria-label="닫기">×</button></h2>
        <div id="graph-detail"></div>
      </aside>
    </div>
  </section>
  <p class="graph-footer" data-i18n="graph.footer">flint report --serve · localhost 전용 · 예시 수치는 전부 합성</p>
</main>
<script src="/assets/app.js"></script>
<script src="/assets/graph.svg.js"></script>
</body>
</html>
`))
