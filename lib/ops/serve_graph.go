package ops

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/wire"
)

var graphNowFn = time.Now

const (
	graphNodeCap       = 300
	graphFoldDomainMin = 30
	graphMarginX       = 60.0
	graphMarginY       = 60.0
	graphCellW         = 140.0
	graphLayerH        = 120.0
	graphGapX          = 120.0
	graphStaggerY      = 20.0
	graphIsoGapY       = 120.0
	graphIsoCols       = 8
	graphIsoCellW      = 90.0
	graphIsoCellH      = 70.0
)

type graphNode struct {
	ID           int     `json:"id"`
	Topic        string  `json:"topic"`
	Domain       string  `json:"domain"`
	ReadCount    int     `json:"read_count"`
	Confidence   float64 `json:"confidence"`
	Temp         string  `json:"temp"`
	Pending      bool    `json:"pending,omitempty"`
	Folded       bool    `json:"folded,omitempty"`
	Members      int     `json:"members,omitempty"`
	Contradicted bool    `json:"contradicted,omitempty"`
	Isolated     bool    `json:"isolated"`
	Depth        int     `json:"depth"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
}

type graphEdge struct {
	From  int    `json:"from"`
	To    int    `json:"to"`
	Kind  string `json:"kind"`
	Count int    `json:"count,omitempty"`
}

type graphMeta struct {
	Active       int  `json:"active"`
	Pending      int  `json:"pending"`
	Edges        int  `json:"edges"`
	Isolated     int  `json:"isolated"`
	Contradicted int  `json:"contradicted"`
	Folded       bool `json:"folded"`
	FoldedCount  int  `json:"folded_count"`
}

type graphPayload struct {
	Nodes []graphNode `json:"nodes"`
	Edges []graphEdge `json:"edges"`
	Meta  graphMeta   `json:"meta"`
}

type graphRawNode struct {
	node         graphNode
	status       string
	supersededBy int
	lastRead     time.Time
	hasRead      bool
}

var graphRelations = map[string]bool{
	"refines":     true,
	"supports":    true,
	"contradicts": true,
	"duplicates":  true,
}

func graphCellFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case int32:
		return float64(n)
	case string:
		f, err := strconv.ParseFloat(n, 64)
		if err != nil {
			return 0
		}
		return f
	}
	return 0
}

func graphCellString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func graphTempBand(readCount int, hasRead bool, lastRead, now time.Time) string {
	if readCount <= 0 {
		return "never"
	}
	if !hasRead {
		return "cold"
	}
	age := now.Sub(lastRead)
	if age <= 7*24*time.Hour {
		return "hot"
	}
	if age <= 30*24*time.Hour {
		return "warm"
	}
	return "cold"
}

var graphTempRank = map[string]int{"never": 0, "cold": 1, "warm": 2, "hot": 3}

func collectGraph(ctx context.Context, st wire.Store, now time.Time) (graphPayload, error) {
	rows, err := wire.QueryOnce(ctx, st,
		"SELECT id, topic, domain, read_count, status, last_read_at, superseded_by, confidence"+
			" FROM knowledge WHERE status IN ('active','pending') ORDER BY id", nil)
	if err != nil {
		return graphPayload{}, fmt.Errorf("graph: knowledge: %w", err)
	}
	linkRows, err := wire.QueryOnce(ctx, st,
		"SELECT from_id, to_id, relation FROM knowledge_links ORDER BY id", nil)
	if err != nil {
		return graphPayload{}, fmt.Errorf("graph: links: %w", err)
	}

	raws := make([]*graphRawNode, 0, len(rows))
	byID := make(map[int]*graphRawNode, len(rows))
	pendingCount := 0
	for _, row := range rows {
		id, ok := render.CellToInt(row[0])
		if !ok {
			continue
		}
		readCount, _ := render.CellToInt(row[3])
		r := &graphRawNode{
			node: graphNode{
				ID:        id,
				Topic:     graphCellString(row[1]),
				Domain:    graphCellString(row[2]),
				ReadCount: readCount,
			},
			status: graphCellString(row[4]),
		}
		if len(row) > 7 {
			r.node.Confidence = graphCellFloat(row[7])
		}
		if t, ok := wire.CellToTime(row[5]); ok {
			r.lastRead = t
			r.hasRead = true
		}
		if sup, ok := render.CellToInt(row[6]); ok {
			r.supersededBy = sup
		}
		r.node.Temp = graphTempBand(readCount, r.hasRead, r.lastRead, now)
		r.node.Pending = r.status == "pending"
		if r.node.Pending {
			pendingCount++
		}
		raws = append(raws, r)
		byID[id] = r
	}

	graphLineageDepths(raws, byID)

	edges := make([]graphEdge, 0, len(linkRows)+len(raws))
	for _, row := range linkRows {
		from, ok1 := render.CellToInt(row[0])
		to, ok2 := render.CellToInt(row[1])
		rel := graphCellString(row[2])
		if !ok1 || !ok2 || !graphRelations[rel] {
			continue
		}
		if _, ok := byID[from]; !ok {
			continue
		}
		if _, ok := byID[to]; !ok {
			continue
		}
		edges = append(edges, graphEdge{From: from, To: to, Kind: rel})
		if rel == "contradicts" {
			byID[from].node.Contradicted = true
			byID[to].node.Contradicted = true
		}
	}
	for _, r := range raws {
		if r.supersededBy != 0 {
			if _, ok := byID[r.supersededBy]; ok {
				edges = append(edges, graphEdge{From: r.node.ID, To: r.supersededBy, Kind: "lineage"})
			}
		}
	}

	p := graphPayload{}
	p.Meta.Active = len(raws) - pendingCount
	p.Meta.Pending = pendingCount

	nodes := make([]graphNode, 0, len(raws))
	for _, r := range raws {
		nodes = append(nodes, r.node)
	}

	if len(nodes) > graphNodeCap {
		nodes, edges = graphFoldDomains(nodes, edges)
		p.Meta.Folded = true
		for _, n := range nodes {
			if n.Folded {
				p.Meta.FoldedCount += n.Members
			}
		}
	}

	p.Nodes = nodes
	p.Edges = graphDedupeEdges(edges)
	p.Meta.Edges = len(p.Edges)
	graphLayout(&p)
	return p, nil
}

func graphLineageDepths(raws []*graphRawNode, byID map[int]*graphRawNode) {
	preds := map[int][]int{}
	for _, r := range raws {
		if r.supersededBy != 0 {
			if _, ok := byID[r.supersededBy]; ok {
				preds[r.supersededBy] = append(preds[r.supersededBy], r.node.ID)
			}
		}
	}
	memo := map[int]int{}
	var depth func(id int, guard map[int]bool) int
	depth = func(id int, guard map[int]bool) int {
		if d, ok := memo[id]; ok {
			return d
		}
		if guard[id] {
			return 0
		}
		guard[id] = true
		best := 0
		for _, p := range preds[id] {
			if d := depth(p, guard) + 1; d > best {
				best = d
			}
		}
		delete(guard, id)
		memo[id] = best
		return best
	}
	for _, r := range raws {
		r.node.Depth = depth(r.node.ID, map[int]bool{})
	}
}

func graphFoldDomains(nodes []graphNode, edges []graphEdge) ([]graphNode, []graphEdge) {
	groups := map[string][]graphNode{}
	for _, n := range nodes {
		groups[n.Domain] = append(groups[n.Domain], n)
	}
	domains := make([]string, 0, len(groups))
	for d := range groups {
		domains = append(domains, d)
	}
	sort.Strings(domains)

	resolve := map[int]int{}
	metaID := 0
	out := make([]graphNode, 0, len(nodes))
	for _, d := range domains {
		g := groups[d]
		if len(g) <= graphFoldDomainMin {
			out = append(out, g...)
			continue
		}
		metaID--
		meta := graphNode{
			ID:      metaID,
			Topic:   d,
			Domain:  d,
			Folded:  true,
			Members: len(g),
		}
		maxDepth := 0
		for _, n := range g {
			resolve[n.ID] = metaID
			meta.ReadCount += n.ReadCount
			meta.Pending = meta.Pending || n.Pending
			meta.Contradicted = meta.Contradicted || n.Contradicted
			if graphTempRank[n.Temp] > graphTempRank[meta.Temp] {
				meta.Temp = n.Temp
			}
			if n.Depth > maxDepth {
				maxDepth = n.Depth
			}
		}
		meta.Depth = maxDepth
		out = append(out, meta)
	}
	foldedEdges := make([]graphEdge, 0, len(edges))
	for _, e := range edges {
		if f, ok := resolve[e.From]; ok {
			e.From = f
		}
		if t, ok := resolve[e.To]; ok {
			e.To = t
		}
		if e.From == e.To {
			continue
		}
		foldedEdges = append(foldedEdges, e)
	}
	return out, foldedEdges
}

func graphDedupeEdges(edges []graphEdge) []graphEdge {
	type key struct {
		from, to int
		kind     string
	}
	counts := map[key]int{}
	order := make([]key, 0, len(edges))
	for _, e := range edges {
		k := key{e.From, e.To, e.Kind}
		if _, seen := counts[k]; !seen {
			order = append(order, k)
		}
		counts[k]++
	}
	out := make([]graphEdge, 0, len(order))
	for _, k := range order {
		out = append(out, graphEdge{From: k.from, To: k.to, Kind: k.kind, Count: counts[k]})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		if out[i].From != out[j].From {
			return out[i].From < out[j].From
		}
		return out[i].To < out[j].To
	})
	return out
}

func graphLayout(p *graphPayload) {
	adj := map[int]map[int]bool{}
	nodeSet := map[int]bool{}
	for i := range p.Nodes {
		nodeSet[p.Nodes[i].ID] = true
		adj[p.Nodes[i].ID] = map[int]bool{}
	}
	for _, e := range p.Edges {
		if nodeSet[e.From] && nodeSet[e.To] {
			adj[e.From][e.To] = true
			adj[e.To][e.From] = true
		}
	}

	byID := make(map[int]*graphNode, len(p.Nodes))
	ids := make([]int, 0, len(p.Nodes))
	for i := range p.Nodes {
		byID[p.Nodes[i].ID] = &p.Nodes[i]
		ids = append(ids, p.Nodes[i].ID)
	}
	sort.Ints(ids)

	seen := map[int]bool{}
	var comps [][]int
	for _, start := range ids {
		if seen[start] {
			continue
		}
		stack := []int{start}
		seen[start] = true
		comp := []int{}
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			comp = append(comp, cur)
			neighbors := make([]int, 0, len(adj[cur]))
			for n := range adj[cur] {
				neighbors = append(neighbors, n)
			}
			sort.Ints(neighbors)
			for _, n := range neighbors {
				if !seen[n] {
					seen[n] = true
					stack = append(stack, n)
				}
			}
		}
		sort.Ints(comp)
		comps = append(comps, comp)
	}

	cursorX := graphMarginX
	maxDepth := 0
	compIndex := 0
	isolatedIDs := make([]int, 0, len(p.Nodes))
	for _, comp := range comps {
		if len(comp) == 1 && len(adj[comp[0]]) == 0 {
			isolatedIDs = append(isolatedIDs, comp[0])
			continue
		}
		stagger := float64(compIndex%2) * graphStaggerY
		byDepth := map[int][]int{}
		for _, id := range comp {
			d := byID[id].Depth
			byDepth[d] = append(byDepth[d], id)
			if d > maxDepth {
				maxDepth = d
			}
		}
		cols := 0
		depths := make([]int, 0, len(byDepth))
		for d := range byDepth {
			depths = append(depths, d)
		}
		sort.Ints(depths)
		for _, d := range depths {
			if len(byDepth[d]) > cols {
				cols = len(byDepth[d])
			}
			for rank, id := range byDepth[d] {
				n := byID[id]
				n.X = cursorX + float64(rank)*graphCellW
				n.Y = graphMarginY + float64(d)*graphLayerH + stagger
				n.Isolated = false
			}
		}
		cursorX += float64(cols)*graphCellW + graphGapX
		compIndex++
	}

	isoY := graphMarginY + float64(maxDepth+1)*graphLayerH + graphIsoGapY
	for i, id := range isolatedIDs {
		n := byID[id]
		n.X = graphMarginX + float64(i%graphIsoCols)*graphIsoCellW
		n.Y = isoY + float64(i/graphIsoCols)*graphIsoCellH
		n.Isolated = true
		p.Meta.Isolated++
	}

	for i := range p.Nodes {
		if p.Nodes[i].Contradicted {
			p.Meta.Contradicted++
		}
	}
}

func (s *ServeServer) handleGraphJSON(w http.ResponseWriter, r *http.Request) {
	st, err := s.newStore(r.Context())
	if err != nil {
		writeServeJSON(w, r, http.StatusServiceUnavailable, map[string]any{"error": "graph unavailable"})
		return
	}
	defer st.Close()
	p, err := collectGraph(r.Context(), st, graphNowFn())
	if err != nil {
		writeServeJSON(w, r, http.StatusServiceUnavailable, map[string]any{"error": "graph unavailable"})
		return
	}
	writeServeJSON(w, r, http.StatusOK, p)
}

var graphPageTmpl = template.Must(template.New("graph_page").Parse(`<!doctype html>
<html lang="ko">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>flint</title>
<link rel="stylesheet" href="/assets/basecoat.css">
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

func serveGraphHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := graphPageData{Poll: servePollSeconds(r)}
	if err := graphPageTmpl.Execute(w, data); err != nil {
		return
	}
}

type graphPageData struct {
	Poll int
}
