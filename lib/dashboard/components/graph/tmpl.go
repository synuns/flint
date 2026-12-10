package graph

import "html/template"

var graphPageTmpl = template.Must(template.New("graph_page").Parse(`<!doctype html>
<html lang="ko">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>flint</title>
<link rel="icon" type="image/png" sizes="32x32" href="/assets/favicon.png">
<link rel="apple-touch-icon" sizes="180x180" href="/assets/apple-touch-icon.png">
<link rel="stylesheet" href="/assets/tokens.css">
<link rel="stylesheet" href="/assets/base.css">
<link rel="stylesheet" href="/assets/components/graph.css">
</head>
<body data-poll="{{.Poll}}">
<div class="graph-shell">
<header class="graph-topbar">
<a class="graph-brand" href="/">
<span class="graph-mark" aria-hidden="true">f</span>
<span class="graph-brand-name">flint</span>
</a>
<span class="graph-brand-tag" data-i18n="nav.brand_sub">장기기억 계기판</span>
<span class="graph-sp"></span>
<a class="graph-pill" href="/" id="graph-db-chip"><span data-i18n="nav.db.ok">flint DB · 정상</span> <span aria-hidden="true">&#9662;</span></a>
<a class="graph-pill graph-pill--on" href="/"><span data-i18n="nav.graph">지식 그래프</span></a>
<span class="graph-asof" id="graph-asof"></span>
{{if .Poll}}<span class="graph-poll"><span data-i18n="nav.auto_refresh_on">auto</span> <span class="mono">{{.Poll}}s</span></span>{{end}}
<button type="button" class="graph-iconbtn" id="graph-refresh" aria-label="새로고침" data-i18n-aria-label="common.refresh"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/></svg></button>
</header>
<main class="graph-main">
<section class="graph-head">
<h1 class="graph-title" data-i18n="graph.title">지식 그래프</h1>
<button type="button" class="graph-help" id="graph-help" title="지식 그래프 — 노드는 active·pending 지식, 엣지는 관계(refines·supports·contradicts·duplicates·lineage). 노드 색은 최근 회상 시점: 7일 내 hot, 30일 내 warm, 그 외 cold, 무독 별도" data-i18n-title="graph.help" aria-label="그래프 안내" data-i18n-aria-label="graph.help">?</button>
<p class="graph-meta">
<span data-i18n="hero.stat.active">활성 지식</span> <span class="mono" id="graph-n-active">0</span><span aria-hidden="true"> · </span>
<span data-i18n="graph.filter.relations">관계</span> <span class="mono" id="graph-n-edges">0</span><span aria-hidden="true"> · </span>
<span data-i18n="graph.lineage">계보</span> <span class="mono" id="graph-n-lineage">0</span><span aria-hidden="true"> · </span>
<span data-i18n="graph.isolated">고립 지식</span> <span class="mono" id="graph-n-isolated">0</span>
</p>
<span class="graph-sp"></span>
<div class="graph-filters" id="graph-filters">
{{range .Relations}}<button type="button" class="graph-chip graph-chip--on" data-rel="{{.}}" aria-pressed="true"><span class="graph-dot graph-dot--{{.}}" aria-hidden="true"></span><span>{{.}}</span></button>
{{end}}<button type="button" class="graph-chip graph-chip--sq" id="graph-axis" title="계보 층위 ↓ · 관계 군집 →" data-i18n-title="graph.axis.lineage"><span data-i18n="graph.axis.lineage">축 · 계보 층위 ↓ · 관계 군집 →</span></button>
<button type="button" class="graph-chip graph-chip--sq" id="graph-view-toggle"><span data-i18n="graph.view">보기</span><span aria-hidden="true"> · </span><span id="graph-view-mode" data-i18n="graph.view.all">전체</span><span aria-hidden="true"> &#9662;</span></button>
</div>
</section>
<section class="graph-card">
<div class="graph-canvas" id="graph-canvas">
<svg id="graph-svg" viewBox="0 0 960 640" preserveAspectRatio="xMidYMid meet" role="img" aria-label="knowledge graph"></svg>
<div class="graph-empty" id="graph-empty" hidden><p data-i18n="graph.empty">표시할 지식이 없습니다</p></div>
<div class="graph-list" id="graph-list" hidden></div>
<div class="graph-legend" id="graph-legend">
<div class="graph-legend-row"><span class="graph-line graph-line--refines" aria-hidden="true"></span><span>refines — <span data-i18n="graph.relation.refines">정련</span></span></div>
<div class="graph-legend-row"><span class="graph-line graph-line--supports" aria-hidden="true"></span><span>supports — <span data-i18n="graph.relation.supports">지지</span></span></div>
<div class="graph-legend-row"><span class="graph-line graph-line--contradicts" aria-hidden="true"></span><span>contradicts — <span data-i18n="graph.relation.contradicts">모순</span></span></div>
<div class="graph-legend-row"><span class="graph-line graph-line--duplicates" aria-hidden="true"></span><span>duplicates — <span data-i18n="graph.relation.duplicates">중복</span></span></div>
<div class="graph-legend-row"><span class="graph-line graph-line--lineage" aria-hidden="true"></span><span data-i18n="graph.lineage">대체 계보(구→신)</span></div>
</div>
<div class="graph-isolated" id="graph-isolated" hidden>
<span class="graph-isolated-t"><span data-i18n="graph.isolated">고립 지식</span><span aria-hidden="true"> · 링크 0 — </span><span class="mono" id="graph-isolated-n">0</span></span>
<div class="graph-isolated-dots" id="graph-isolated-dots"></div>
</div>
<div class="graph-zoom" id="graph-zoom">
<button type="button" class="graph-zoom-btn" id="graph-zoom-out"><span aria-hidden="true">&minus;</span><span class="graph-sr" data-i18n="graph.zoom_out">축소</span></button>
<span class="graph-zoom-num mono" id="graph-zoom-level">100%</span>
<button type="button" class="graph-zoom-btn" id="graph-zoom-in"><span aria-hidden="true">+</span><span class="graph-sr" data-i18n="graph.zoom_in">확대</span></button>
</div>
<div class="graph-fold" id="graph-fold" hidden><span data-i18n="graph.fold_notice">노드가 많아 일부를 접었습니다</span></div>
<div class="graph-tip" id="graph-tip" hidden></div>
</div>
<aside class="graph-rail" id="graph-rail">
<div class="graph-rail-head">
<span class="graph-rail-label" data-i18n="graph.node_detail">노드 상세</span>
<span class="graph-sp"></span>
<button type="button" class="graph-rail-close" id="graph-rail-close" aria-label="닫기">&times;</button>
</div>
<div class="graph-rail-body" id="graph-detail"></div>
</aside>
</section>
<p class="graph-footer" data-i18n="graph.footer">flint report --serve · localhost 전용 · 예시 수치는 전부 합성</p>
</main>
</div>
<script src="/assets/app.js"></script>
<script src="/assets/graph.svg.js"></script>
</body>
</html>
`))
