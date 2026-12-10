package graph

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/store"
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

var graphRelations = relationSet()

func relationSet() map[string]bool {
	vocab := store.RelationVocabulary()
	m := make(map[string]bool, len(vocab))
	for _, r := range vocab {
		m[r] = true
	}
	return m
}

func graphRelationKnown(rel string) bool {
	return graphRelations[rel]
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

func ServeJSON(newStore func(context.Context) (wire.Store, error), w http.ResponseWriter, r *http.Request) {
	st, err := newStore(r.Context())
	if err != nil {
		writeGraphJSON(w, r, http.StatusServiceUnavailable, map[string]any{"error": "graph unavailable"})
		return
	}
	defer st.Close()
	p, err := collectGraph(r.Context(), st, graphNowFn())
	if err != nil {
		writeGraphJSON(w, r, http.StatusServiceUnavailable, map[string]any{"error": "graph unavailable"})
		return
	}
	writeGraphJSON(w, r, http.StatusOK, p)
}

func ServePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := graphPageData{Poll: graphPollSeconds(r), Relations: graphFilterOrder(store.RelationVocabulary())}
	if err := graphPageTmpl.Execute(w, data); err != nil {
		return
	}
}

var graphFilterRank = map[string]int{"refines": 0, "supports": 1, "contradicts": 2, "duplicates": 3}

func graphFilterOrder(rels []string) []string {
	out := make([]string, 0, len(rels))
	out = append(out, rels...)
	sort.SliceStable(out, func(i, j int) bool {
		ri, oki := graphFilterRank[out[i]]
		rj, okj := graphFilterRank[out[j]]
		if oki && okj {
			return ri < rj
		}
		if oki != okj {
			return oki
		}
		return out[i] < out[j]
	})
	return out
}

type graphPageData struct {
	Poll      int
	Relations []string
}

func graphPollSeconds(r *http.Request) int {
	raw := r.URL.Query().Get("poll")
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0
	}
	if n > 3600 {
		return 3600
	}
	return n
}

func writeGraphJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(body)))
	if graphIfNoneMatchHit(r.Header.Get("If-None-Match"), w.Header().Get("ETag")) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

func graphIfNoneMatchHit(header, etag string) bool {
	if header == "" {
		return false
	}
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimPrefix(strings.TrimSpace(part), "W/")
		if part == etag || part == "*" {
			return true
		}
	}
	return false
}
