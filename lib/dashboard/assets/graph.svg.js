(function () {
  'use strict';

  var VB = { w: 960, h: 640 };
  var state = null;

  function t(key, fallback) {
    if (window.flint && window.flint.t) return window.flint.t(key, fallback);
    return fallback;
  }

  function setAttrs(el, attrs) {
    for (var k in attrs) el.setAttribute(k, attrs[k]);
  }

  function svgEl(name, attrs, parent) {
    var el = document.createElementNS('http://www.w3.org/2000/svg', name);
    setAttrs(el, attrs);
    if (parent) parent.appendChild(el);
    return el;
  }

  function cssVar(name) {
    var v = getComputedStyle(document.documentElement).getPropertyValue(name);
    return v && v.trim() ? v.trim() : '';
  }

  function el(id) {
    return document.getElementById(id);
  }

  function init() {
    var svg = el('graph-svg');
    if (!svg || svg.getAttribute('data-graph-init') === '1') return;
    svg.setAttribute('data-graph-init', '1');
    state = {
      svg: svg,
      canvas: el('graph-canvas'),
      data: null,
      relOn: {},
      selected: null,
      zoom: 1,
      view: 'all',
      pos: {},
      nodesById: {},
      tipX: 0,
      tipY: 0,
      tipRaf: 0,
      tipRect: null
    };
    var chips = document.querySelectorAll('#graph-filters .graph-chip[data-rel]');
    for (var i = 0; i < chips.length; i++) {
      state.relOn[chips[i].getAttribute('data-rel')] = true;
      chips[i].addEventListener('click', onFilterToggle);
    }
    el('graph-zoom-in').addEventListener('click', function () { setZoom(state.zoom * 1.2); });
    el('graph-zoom-out').addEventListener('click', function () { setZoom(state.zoom / 1.2); });
    el('graph-view-toggle').addEventListener('click', toggleView);
    el('graph-rail-close').addEventListener('click', clearSelection);
    el('graph-refresh').addEventListener('click', function () { location.reload(); });
    state.canvas.addEventListener('mouseleave', hideTip);
    load();
  }

  function load() {
    fetch('/api/graph.json')
      .then(function (r) {
        if (!r.ok) throw new Error('graph.json ' + r.status);
        return r.json();
      })
      .then(function (d) {
        state.data = d;
        markDB(true);
        render();
      })
      .catch(function () {
        markDB(false);
        el('graph-empty').hidden = false;
      });
  }

  function markDB(ok) {
    var chip = el('graph-db-chip');
    if (!chip) return;
    var span = chip.querySelector('span');
    if (span) span.textContent = t(ok ? 'nav.db.ok' : 'nav.db.check', ok ? 'flint DB · 정상' : 'flint DB · 확인 필요');
  }

  function onFilterToggle(evt) {
    var btn = evt.currentTarget;
    var rel = btn.getAttribute('data-rel');
    state.relOn[rel] = !state.relOn[rel];
    btn.setAttribute('aria-pressed', state.relOn[rel] ? 'true' : 'false');
    btn.classList.toggle('graph-chip--on', state.relOn[rel]);
    if (state.view === 'all') renderGraph();
  }

  function setZoom(z) {
    if (z < 0.5) z = 0.5;
    if (z > 2) z = 2;
    state.zoom = z;
    el('graph-zoom-level').textContent = Math.round(z * 100) + '%';
    var g = state.svg.querySelector('.graph-zoom-layer');
    if (g) setAttrs(g, { transform: 'translate(' + VB.w / 2 + ' ' + VB.h / 2 + ') scale(' + z + ') translate(' + -VB.w / 2 + ' ' + -VB.h / 2 + ')' });
  }

  function toggleView() {
    state.view = state.view === 'all' ? 'list' : 'all';
    el('graph-view-mode').textContent = t(state.view === 'all' ? 'graph.view.all' : 'graph.view.list', state.view === 'all' ? '전체' : '목록');
    el('graph-list').hidden = state.view === 'all';
    state.svg.style.display = state.view === 'all' ? '' : 'none';
    render();
  }

  function render() {
    var d = state.data;
    if (!d) return;
    var nodes = d.nodes || [];
    var edges = d.edges || [];
    var meta = d.meta || {};
    var relEdges = 0;
    var linEdges = 0;
    for (var i = 0; i < edges.length; i++) {
      if (edges[i].kind === 'lineage') linEdges++;
      else relEdges++;
    }
    el('graph-n-active').textContent = meta.active != null ? meta.active : nodes.length;
    el('graph-n-edges').textContent = relEdges;
    el('graph-n-lineage').textContent = linEdges;
    el('graph-n-isolated').textContent = meta.isolated || 0;
    el('graph-asof').textContent = 'as of ' + new Date().toTimeString().slice(0, 5);
    el('graph-fold').hidden = !meta.folded;
    state.nodesById = {};
    for (var j = 0; j < nodes.length; j++) state.nodesById[nodes[j].id] = nodes[j];
    if (!nodes.length) {
      el('graph-empty').hidden = false;
      state.svg.innerHTML = '';
      renderRail();
      return;
    }
    el('graph-empty').hidden = true;
    if (state.view === 'list') renderList(nodes, edges);
    else renderGraph();
    renderRail();
  }

  function computePos(nodes) {
    var minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    for (var i = 0; i < nodes.length; i++) {
      var n = nodes[i];
      if (n.x < minX) minX = n.x;
      if (n.y < minY) minY = n.y;
      if (n.x > maxX) maxX = n.x;
      if (n.y > maxY) maxY = n.y;
    }
    var w = Math.max(maxX - minX, 1);
    var h = Math.max(maxY - minY, 1);
    var s = Math.min((VB.w - 120) / w, (VB.h - 140) / h);
    var offX = (VB.w - w * s) / 2;
    var offY = (VB.h - h * s) / 2;
    var pos = {};
    for (var k = 0; k < nodes.length; k++) {
      pos[nodes[k].id] = { x: (nodes[k].x - minX) * s + offX, y: (nodes[k].y - minY) * s + offY };
    }
    return pos;
  }

  function nodeRadius(n) {
    if (n.folded) return 20;
    if (n.read_count >= 10) return 32;
    if (n.read_count >= 1) return 22;
    return 15;
  }

  function visibleEdges() {
    var edges = state.data.edges || [];
    var out = [];
    for (var i = 0; i < edges.length; i++) {
      var e = edges[i];
      if (e.kind !== 'lineage' && !state.relOn[e.kind]) continue;
      out.push(e);
    }
    return out;
  }

  function renderGraph() {
    var nodes = state.data.nodes || [];
    state.pos = computePos(nodes);
    var svg = state.svg;
    svg.innerHTML = '';
    var root = svgEl('g', { class: 'graph-zoom-layer' }, svg);
    var edges = visibleEdges();
    drawIsoZone(root, nodes);
    var gEdges = svgEl('g', {}, root);
    for (var i = 0; i < edges.length; i++) drawEdge(gEdges, edges[i]);
    var gNodes = svgEl('g', {}, root);
    for (var j = 0; j < nodes.length; j++) drawNode(gNodes, nodes[j]);
    setZoom(state.zoom);
  }

  function drawEdge(parent, e) {
    var a = state.pos[e.from];
    var b = state.pos[e.to];
    if (!a || !b) return;
    var na = state.nodesById[e.from];
    var nb = state.nodesById[e.to];
    var dx = b.x - a.x;
    var dy = b.y - a.y;
    var len = Math.sqrt(dx * dx + dy * dy) || 1;
    var ux = dx / len;
    var uy = dy / len;
    var x1 = a.x + ux * nodeRadius(na);
    var y1 = a.y + uy * nodeRadius(na);
    var x2 = b.x - ux * (nodeRadius(nb) + (e.kind === 'refines' || e.kind === 'lineage' ? 8 : 2));
    var y2 = b.y - uy * (nodeRadius(nb) + (e.kind === 'refines' || e.kind === 'lineage' ? 8 : 2));
    var cls = 'edge edge--' + e.kind;
    if (e.kind === 'duplicates') {
      var px = -uy * 1.6;
      var py = ux * 1.6;
      svgEl('line', { class: cls, x1: x1 + px, y1: y1 + py, x2: x2 + px, y2: y2 + py }, parent);
      svgEl('line', { class: cls, x1: x1 - px, y1: y1 - py, x2: x2 - px, y2: y2 - py }, parent);
    } else {
      svgEl('line', { class: cls, x1: x1, y1: y1, x2: x2, y2: y2 }, parent);
    }
    if (e.kind === 'refines' || e.kind === 'lineage') drawArrow(parent, x2, y2, ux, uy, e.kind === 'refines' ? cssVar('--accent') : cssVar('--chart-gray'));
    var hit = svgEl('line', { class: 'edge-hit', x1: a.x, y1: a.y, x2: b.x, y2: b.y, 'stroke-width': 8, 'pointer-events': 'stroke' }, parent);
    hit.addEventListener('mouseenter', function (evt) { showEdgeTooltip(e, evt); });
    hit.addEventListener('mousemove', placeTip);
    hit.addEventListener('mouseleave', hideTip);
  }

  function drawArrow(parent, x, y, ux, uy, color) {
    var s = 7;
    var w = 3.5;
    var bx = x - ux * s;
    var by = y - uy * s;
    var px = -uy;
    var py = ux;
    svgEl('path', {
      d: 'M' + x + ' ' + y +
        ' L' + (bx + px * w) + ' ' + (by + py * w) +
        ' L' + (bx - px * w) + ' ' + (by - py * w) + ' Z',
      fill: color
    }, parent);
  }

  function drawNode(parent, n) {
    var p = state.pos[n.id];
    if (!p) return;
    var g = svgEl('g', { class: 'gnode gnode--' + (n.temp || 'never'), transform: 'translate(' + p.x + ' ' + p.y + ')' }, parent);
    if (n.folded) g.classList.add('gnode--folded');
    if (n.pending) g.classList.add('gnode--pending');
    if (state.selected === n.id) svgEl('circle', { class: 'halo', r: nodeRadius(n) + 12 }, g);
    svgEl('circle', { r: nodeRadius(n) }, g);
    if (n.contradicted) svgEl('circle', { class: 'ring', r: nodeRadius(n) + 4 }, g);
    svgEl('text', { y: nodeRadius(n) + 14 }, g).textContent = n.topic;
    var gid = svgEl('text', { class: 'gid', y: nodeRadius(n) + 25 }, g);
    gid.textContent = n.folded ? '#' + n.id + ' · x' + (n.members || 0) : '#' + n.id + ' · read ' + (n.read_count || 0);
    g.addEventListener('click', function () { selectNode(n.id); });
    g.addEventListener('mouseenter', function (evt) { showNodeTooltip(n, evt); });
    g.addEventListener('mousemove', placeTip);
    g.addEventListener('mouseleave', hideTip);
  }

  function drawIsoZone(root, nodes) {
    var iso = [];
    for (var i = 0; i < nodes.length; i++) if (nodes[i].isolated) iso.push(nodes[i]);
    var box = el('graph-isolated');
    var dots = el('graph-isolated-dots');
    if (!iso.length) {
      box.hidden = true;
      return;
    }
    box.hidden = false;
    el('graph-isolated-n').textContent = iso.length;
    dots.innerHTML = '';
    for (var j = 0; j < iso.length && j < 12; j++) {
      var dot = document.createElement('span');
      dot.className = 'graph-isolated-dot';
      dots.appendChild(dot);
    }
    var minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    for (var k = 0; k < iso.length; k++) {
      var p = state.pos[iso[k].id];
      if (p.x - 20 < minX) minX = p.x - 20;
      if (p.y - 20 < minY) minY = p.y - 20;
      if (p.x + 20 > maxX) maxX = p.x + 20;
      if (p.y + 26 > maxY) maxY = p.y + 26;
    }
    var g = svgEl('g', { class: 'iso-zone' }, root);
    svgEl('rect', { x: minX, y: minY, width: Math.max(maxX - minX, 40), height: Math.max(maxY - minY, 30), rx: 8 }, g);
    var label = svgEl('text', { x: minX + 4, y: minY - 6 }, g);
    label.textContent = t('graph.isolated', '고립 지식') + ' · 0 — ' + iso.length;
  }

  function renderList(nodes, edges) {
    var degree = {};
    for (var i = 0; i < edges.length; i++) {
      degree[edges[i].from] = (degree[edges[i].from] || 0) + 1;
      degree[edges[i].to] = (degree[edges[i].to] || 0) + 1;
    }
    var box = el('graph-list');
    box.innerHTML = '';
    for (var j = 0; j < nodes.length; j++) {
      var n = nodes[j];
      var item = document.createElement('button');
      item.type = 'button';
      item.className = 'graph-list-item';
      var name = document.createElement('span');
      name.className = 'graph-list-name';
      name.textContent = n.topic;
      var meta = document.createElement('span');
      meta.className = 'graph-list-meta';
      meta.textContent = '#' + n.id + ' · read ' + (n.read_count || 0) + ' · ' + (n.temp || '') +
        (n.pending ? ' · pending' : '') + ' · ' + (degree[n.id] || 0) + ' links';
      item.appendChild(name);
      item.appendChild(meta);
      item.addEventListener('click', (function (id) {
        return function () { selectNode(id); };
      })(n.id));
      box.appendChild(item);
    }
  }

  function selectNode(id) {
    state.selected = id;
    if (state.view === 'all') renderGraph();
    renderRail();
  }

  function clearSelection() {
    state.selected = null;
    if (state.view === 'all') renderGraph();
    renderRail();
  }

  function relName(kind) {
    if (kind === 'lineage') return t('graph.lineage', 'lineage');
    return t('graph.relation.' + kind, kind);
  }

  function railSection(text) {
    var h = document.createElement('p');
    h.className = 'graph-rail-h';
    h.textContent = text;
    return h;
  }

  function renderRail() {
    var box = el('graph-detail');
    if (!box || !state.data) return;
    box.innerHTML = '';
    var nodes = state.data.nodes || [];
    var edges = state.data.edges || [];
    if (state.selected == null || !state.nodesById[state.selected]) {
      renderRailSummary(box, nodes, edges);
      return;
    }
    var n = state.nodesById[state.selected];
    var title = document.createElement('h3');
    title.className = 'graph-rail-title';
    title.textContent = n.topic;
    box.appendChild(title);
    var chips = document.createElement('div');
    chips.className = 'graph-rail-chips';
    appendChip(chips, 'conf ' + (n.confidence != null ? n.confidence : '—'));
    appendChip(chips, 'read ' + (n.read_count || 0));
    appendChip(chips, 'temp ' + (n.temp || 'never'));
    if (n.domain) appendChip(chips, n.domain);
    if (n.folded) appendChip(chips, 'x' + (n.members || 0));
    box.appendChild(chips);
    var links = [];
    for (var i = 0; i < edges.length; i++) {
      var e = edges[i];
      if (e.kind === 'lineage') continue;
      if (e.from === n.id || e.to === n.id) links.push(e);
    }
    box.appendChild(railSection(t('graph.links', '링크') + ' · ' + links.length));
    var ul = document.createElement('div');
    ul.className = 'graph-rail-links';
    for (var j = 0; j < links.length; j++) {
      var edge = links[j];
      var other = state.nodesById[edge.from === n.id ? edge.to : edge.from];
      if (!other) continue;
      var row = document.createElement('button');
      row.type = 'button';
      row.className = 'graph-rail-link';
      var dot = document.createElement('span');
      dot.className = 'graph-dot graph-dot--' + edge.kind;
      dot.setAttribute('aria-hidden', 'true');
      var rel = document.createElement('span');
      rel.className = 'graph-rail-rel';
      rel.textContent = relName(edge.kind) + (edge.from === n.id ? ' →' : ' ←');
      var target = document.createElement('span');
      target.className = 'graph-rail-target';
      target.textContent = '#' + other.id + ' ' + other.topic;
      row.appendChild(dot);
      row.appendChild(rel);
      row.appendChild(target);
      row.addEventListener('click', (function (id) {
        return function () { selectNode(id); };
      })(other.id));
      ul.appendChild(row);
    }
    box.appendChild(ul);
    var chain = lineageChain(n.id, edges);
    if (chain.length > 1) {
      box.appendChild(railSection(t('graph.lineage_tree', '계보 승계')));
      var gen = document.createElement('ul');
      gen.className = 'graph-lineage';
      var minDepth = chain[0].depth || 0;
      for (var k = 0; k < chain.length; k++) {
        var cn = chain[k];
        var li = document.createElement('li');
        if (cn.id === n.id) li.className = 'graph-lineage--current';
        li.style.paddingLeft = 10 + Math.max((cn.depth || 0) - minDepth, 0) * 13 + 'px';
        li.textContent = (k === 0 ? '' : '↳ ') + '#' + cn.id +
          (cn.id === n.id ? ' · ' + t('graph.current', '현재') : '');
        gen.appendChild(li);
      }
      box.appendChild(gen);
    }
    var cta = document.createElement('div');
    cta.className = 'graph-cta';
    var a = document.createElement('a');
    a.href = '/';
    a.textContent = t('graph.cta.maintain', '유지보수에서 계보 처리 →');
    cta.appendChild(a);
    box.appendChild(cta);
  }

  function appendChip(parent, text) {
    var chip = document.createElement('span');
    chip.className = 'graph-rail-chip';
    chip.textContent = text;
    parent.appendChild(chip);
  }

  function renderRailSummary(box, nodes, edges) {
    var links = 0;
    var byKind = {};
    var degree = {};
    for (var i = 0; i < edges.length; i++) {
      var e = edges[i];
      if (e.kind === 'lineage') continue;
      links++;
      byKind[e.kind] = (byKind[e.kind] || 0) + 1;
      degree[e.from] = (degree[e.from] || 0) + 1;
      degree[e.to] = (degree[e.to] || 0) + 1;
    }
    var sum = document.createElement('p');
    sum.className = 'graph-rail-sum';
    sum.textContent = t('graph.select_node', '노드를 선택하세요') + ' — nodes ' + nodes.length + ' · edges ' + links;
    box.appendChild(sum);
    box.appendChild(railSection(t('graph.filter.relations', '관계')));
    var ul = document.createElement('div');
    ul.className = 'graph-rail-links';
    var kinds = Object.keys(byKind).sort();
    for (var j = 0; j < kinds.length; j++) {
      var row = document.createElement('div');
      row.className = 'graph-rail-link';
      var dot = document.createElement('span');
      dot.className = 'graph-dot graph-dot--' + kinds[j];
      dot.setAttribute('aria-hidden', 'true');
      var name = document.createElement('span');
      name.className = 'graph-rail-target';
      name.textContent = relName(kinds[j]);
      var count = document.createElement('span');
      count.className = 'graph-rail-hub-n';
      count.textContent = String(byKind[kinds[j]]);
      row.appendChild(dot);
      row.appendChild(name);
      row.appendChild(count);
      ul.appendChild(row);
    }
    box.appendChild(ul);
    var hubs = nodes.slice().sort(function (a, b) { return (degree[b.id] || 0) - (degree[a.id] || 0); }).slice(0, 5);
    box.appendChild(railSection('hub 5'));
    for (var k = 0; k < hubs.length; k++) {
      var hubRow = document.createElement('div');
      hubRow.className = 'graph-rail-hub';
      var hubName = document.createElement('span');
      hubName.className = 'graph-rail-hub-name';
      hubName.textContent = '#' + hubs[k].id + ' ' + hubs[k].topic;
      var hubN = document.createElement('span');
      hubN.className = 'graph-rail-hub-n';
      hubN.textContent = (degree[hubs[k].id] || 0) + ' links';
      hubRow.appendChild(hubName);
      hubRow.appendChild(hubN);
      box.appendChild(hubRow);
    }
  }

  function lineageChain(id, edges) {
    var succ = {};
    var pred = {};
    for (var i = 0; i < edges.length; i++) {
      if (edges[i].kind !== 'lineage') continue;
      succ[edges[i].from] = edges[i].to;
      pred[edges[i].to] = edges[i].from;
    }
    var root = id;
    var guard = {};
    while (pred[root] != null && !guard[root]) {
      guard[root] = true;
      root = pred[root];
    }
    var chain = [];
    guard = {};
    var cur = root;
    while (cur != null && !guard[cur]) {
      guard[cur] = true;
      if (state.nodesById[cur]) chain.push(state.nodesById[cur]);
      cur = succ[cur];
    }
    return chain;
  }

  function placeTip(evt) {
    state.tipX = evt.clientX;
    state.tipY = evt.clientY;
    if (state.tipRaf) return;
    state.tipRaf = requestAnimationFrame(function () {
      state.tipRaf = 0;
      positionTip();
    });
  }

  function positionTip() {
    var tip = el('graph-tip');
    if (!state.tipRect) state.tipRect = state.canvas.getBoundingClientRect();
    var rect = state.tipRect;
    var x = state.tipX - rect.left + 14;
    var y = state.tipY - rect.top + 14;
    if (x + 210 > rect.width) x = rect.width - 210;
    if (y + 60 > rect.height) y = rect.height - 60;
    tip.style.left = x + 'px';
    tip.style.top = y + 'px';
  }

  function showTip(title, meta) {
    var tip = el('graph-tip');
    var t1 = tip.children[0];
    var t2 = tip.children[1];
    if (!t1 || !t2) {
      tip.innerHTML = '';
      t1 = document.createElement('span');
      t1.className = 'graph-tip-title';
      t2 = document.createElement('span');
      t2.className = 'graph-tip-meta';
      tip.appendChild(t1);
      tip.appendChild(t2);
    }
    t1.textContent = title;
    t2.textContent = meta;
    tip.hidden = false;
  }

  function showNodeTooltip(n, evt) {
    var parts = ['read ' + (n.read_count || 0), 'temp ' + (n.temp || 'never')];
    if (n.confidence != null) parts.push('conf ' + n.confidence);
    if (n.pending) parts.push('pending');
    if (n.contradicted) parts.push('contradicted');
    showTip(n.topic, parts.join(' · '));
    placeTip(evt);
  }

  function showEdgeTooltip(e, evt) {
    var na = state.nodesById[e.from];
    var nb = state.nodesById[e.to];
    var title = relName(e.kind);
    var meta = '#' + e.from + (na ? ' ' + na.topic : '') + ' → #' + e.to + (nb ? ' ' + nb.topic : '');
    if (e.count && e.count > 1) meta += ' ×' + e.count;
    showTip(title, meta);
    placeTip(evt);
  }

  function hideTip() {
    if (state) {
      if (state.tipRaf) { cancelAnimationFrame(state.tipRaf); state.tipRaf = 0; }
      state.tipRect = null;
    }
    el('graph-tip').hidden = true;
  }

  function boot() {
    init();
    window.addEventListener('scroll', function () { if (state) state.tipRect = null; }, true);
    window.addEventListener('resize', function () { if (state) state.tipRect = null; });
    var obs = new MutationObserver(init);
    obs.observe(document.body, { childList: true });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', boot);
  } else {
    boot();
  }
})();
