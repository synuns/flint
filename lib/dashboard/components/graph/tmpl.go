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
<link rel="stylesheet" href="/assets/components/graph.css">
</head>
<body data-poll="{{.Poll}}">
<main class="graph-main">
<div class="graph-filters" id="graph-filters">
{{range .Relations}}<button type="button" class="graph-chip" data-rel="{{.}}">{{.}}</button>
{{end}}</div>
<section class="graph-canvas" id="graph-canvas">
<svg id="graph-svg" viewBox="0 0 960 640" role="img" aria-label="knowledge graph"></svg>
</section>
</main>
<script src="/assets/app.js"></script>
<script src="/assets/graph.svg.js"></script>
</body>
</html>
`))
