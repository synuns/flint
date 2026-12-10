(function () {
  'use strict';

  var ZOOM_MIN = 0.5;
  var ZOOM_MAX = 1.5;
  var ZOOM_STEP = 0.1;
  var TOGGLE_KINDS = (function () {
    var kinds = [];
    var chips = document.querySelectorAll('#graph-filters button.chip[data-rel]');
    for (var i = 0; i < chips.length; i++) kinds.push(chips[i].getAttribute('data-rel'));
    return kinds;
  })();
  var DOT_KINDS = TOGGLE_KINDS.concat(['lineage']);

  var state = {
    data: null,
    filters: (function () {
      var f = { lineage: true };
      for (var i = 0; i < TOGGLE_KINDS.length; i++) f[TOGGLE_KINDS[i]] = true;
      return f;
    })(),
    view: 'all',
    zoom: 1,
    selected: null
  };

  function $(id) { return document.getElementById(id); }

  function svgEl(name, attrs) {
    var el = document.createElementNS('http://www.w3.org/2000/svg', name);
    var keys = Object.keys(attrs || {});
    for (var i = 0; i < keys.length; i++) el.setAttribute(keys[i], attrs[keys[i]]);
    return el;
  }

  function trunc(s, n) {
    s = String(s == null ? '' : s);
    return s.length > n ? s.slice(0, n - 1) + '…' : s;
  }

  function nodesById(data) {
    var map = {};
    for (var i = 0; i < data.nodes.length; i++) map[data.nodes[i].id] = data.nodes[i];
    return map;
  }

  function label(el, key, fallback) {
    var span = document.createElement('span');
    span.setAttribute('data-i18n', key);
    span.textContent = fallback;
    el.appendChild(span);
    return span;
  }

  function updateCounts(data) {
    var lineage = 0;
    var edges = 0;
    for (var i = 0; i < data.edges.length; i++) {
      if (data.edges[i].kind === 'lineage') lineage++;
      else edges++;
    }
    $('graph-n-active').textContent = data.meta.active;
    $('graph-n-edges').textContent = edges;
    $('graph-n-lineage').textContent = lineage;
    $('graph-n-isolated').textContent = data.meta.isolated;
    $('graph-fold-notice').hidden = !data.meta.folded;
    $('graph-asof').textContent = new Date().toISOString().replace('T', ' ').slice(0, 16) + 'Z';
  }

  function railChip(text) {
    var span = document.createElement('span');
    span.className = 'graph-rail-chip mono';
    span.textContent = text;
    return span;
  }

  function renderSummary() {
    var detail = $('graph-detail');
    detail.textContent = '';
    var data = state.data;
    var dl = document.createElement('dl');
    var rows = [
      ['hero.stat.active', '활성 지식', data.meta.active],
      ['graph.filter.relations', '관계', data.meta.edges],
      ['graph.isolated', '고립 지식', data.meta.isolated],
      ['graph.relation.contradicts', '모순', data.meta.contradicted]
    ];
    for (var i = 0; i < rows.length; i++) {
      var dt = document.createElement('dt');
      label(dt, rows[i][0], rows[i][1]);
      var dd = document.createElement('dd');
      dd.textContent = rows[i][2];
      dl.appendChild(dt);
      dl.appendChild(dd);
    }
    detail.appendChild(dl);
    var hint = document.createElement('p');
    hint.className = 'hint';
    label(hint, 'graph.select_node', '노드를 선택하세요');
    detail.appendChild(hint);
    if (window.flint) window.flint.applyI18n(detail);
  }

  function lineageChain(node, data, byID) {
    var succ = {};
    for (var i = 0; i < data.edges.length; i++) {
      var e = data.edges[i];
      if (e.kind === 'lineage') succ[e.from] = e.to;
    }
    var root = node.id;
    var guard = {};
    guard[root] = true;
    while (succ[root] !== undefined && !guard[succ[root]] && byID[succ[root]]) {
      root = succ[root];
      guard[root] = true;
    }
    var chain = [];
    var cur = root;
    while (cur !== undefined && byID[cur] && chain.length < 32) {
      chain.push(cur);
      if (succ[cur] === undefined || chain.indexOf(succ[cur]) >= 0) break;
      cur = succ[cur];
    }
    return chain;
  }

  function renderNodeDetail(node, byID, data) {
    var detail = $('graph-detail');
    detail.textContent = '';
    var h3 = document.createElement('h3');
    h3.textContent = trunc(node.topic, 40);
    detail.appendChild(h3);

    var chips = document.createElement('div');
    chips.className = 'graph-rail-chips';
    chips.appendChild(railChip('#' + node.id));
    chips.appendChild(railChip(node.folded ? 'x' + node.members : 'read ' + node.read_count));
    chips.appendChild(railChip(node.temp));
    if (node.confidence) chips.appendChild(railChip('conf ' + node.confidence.toFixed(2)));
    if (node.contradicted) {
      var badge = document.createElement('span');
      badge.className = 'graph-badge--danger';
      label(badge, 'graph.relation.contradicts', '모순');
      chips.appendChild(badge);
    }
    detail.appendChild(chips);

    var relEdges = [];
    for (var e = 0; e < data.edges.length; e++) {
      if (data.edges[e].from === node.id || data.edges[e].to === node.id) relEdges.push(data.edges[e]);
    }
    if (relEdges.length) {
      var linksHead = document.createElement('h4');
      label(linksHead, 'graph.links', '링크');
      linksHead.appendChild(document.createTextNode(' · ' + relEdges.length));
      detail.appendChild(linksHead);
      var ul = document.createElement('ul');
      for (var r = 0; r < relEdges.length; r++) {
        var edge = relEdges[r];
        var other = edge.from === node.id ? byID[edge.to] : byID[edge.from];
        if (!other) continue;
        var li = document.createElement('li');
        var dotKind = DOT_KINDS.indexOf(edge.kind) >= 0 ? edge.kind : 'lineage';
        var dot = document.createElement('span');
        dot.className = 'dot dot--' + dotKind;
        li.appendChild(dot);
        var rel = document.createElement('span');
        rel.className = 'rel mono';
        rel.textContent = edge.kind + (edge.count > 1 ? ' x' + edge.count : '');
        li.appendChild(rel);
        var target = document.createElement('span');
        target.className = 'target mono';
        target.textContent = '#' + other.id + ' ' + trunc(other.topic, 20);
        li.appendChild(target);
        ul.appendChild(li);
      }
      detail.appendChild(ul);
    }

    var chain = lineageChain(node, data, byID);
    if (chain.length > 1) {
      var lineageHead = document.createElement('h4');
      label(lineageHead, 'graph.lineage_tree', '계보 승계');
      detail.appendChild(lineageHead);
      var ol = document.createElement('ol');
      ol.className = 'graph-lineage';
      for (var c = 0; c < chain.length; c++) {
        var member = byID[chain[c]];
        var li2 = document.createElement('li');
        li2.className = 'mono';
        if (chain[c] === node.id) li2.className += ' graph-lineage--current';
        var mark = document.createElement('span');
        mark.className = 'mark';
        mark.textContent = c === 0 ? '·' : '↓';
        li2.appendChild(mark);
        li2.appendChild(document.createTextNode('#' + member.id + ' ' + trunc(member.topic, 18)));
        if (chain[c] === node.id) {
          var cur = document.createElement('span');
          cur.setAttribute('data-i18n', 'graph.current');
          cur.textContent = ' · 현재';
          li2.appendChild(cur);
        }
        ol.appendChild(li2);
      }
      detail.appendChild(ol);

      var cta = document.createElement('div');
      cta.className = 'graph-cta';
      cta.id = 'graph-cta';
      var a = document.createElement('a');
      a.href = '/';
      label(a, 'graph.cta.maintain', '유지보수에서 계보 처리 →');
      cta.appendChild(a);
      detail.appendChild(cta);
    }
    if (window.flint) window.flint.applyI18n(detail);
  }

  function edgeVisible(edge) {
    return state.filters[edge.kind] !== false;
  }

  function nodeRadius(node) {
    if (node.folded) return 16 + Math.min(20, node.members / 25);
    if (node.read_count >= 10) return 32;
    if (node.read_count >= 5) return 22;
    return 15;
  }

  function edgeGeometry(edge, byID, offSign) {
    var a = byID[edge.from];
    var b = byID[edge.to];
    if (!a || !b) return null;
    var dx = b.x - a.x;
    var dy = b.y - a.y;
    var len = Math.sqrt(dx * dx + dy * dy) || 1;
    var off = edge.kind === 'duplicates' ? 2.5 * (offSign || 1) : 0;
    var nx = -dy / len * off;
    var ny = dx / len * off;
    return {
      x1: a.x + nx, y1: a.y + ny, x2: b.x + nx, y2: b.y + ny,
      mx: (a.x + b.x) / 2 + dx / len * 8, my: (a.y + b.y) / 2 + dy / len * 8
    };
  }

  function renderIsolatedZone(root, data, byID) {
    var isolated = [];
    for (var i = 0; i < data.nodes.length; i++) {
      if (data.nodes[i].isolated) isolated.push(data.nodes[i]);
    }
    if (!isolated.length) return;
    var minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    for (var n = 0; n < isolated.length; n++) {
      var node = isolated[n];
      var r = nodeRadius(node) + 14;
      minX = Math.min(minX, node.x - r);
      minY = Math.min(minY, node.y - r);
      maxX = Math.max(maxX, node.x + r);
      maxY = Math.max(maxY, node.y + r + 30);
    }
    var g = svgEl('g', { class: 'iso-zone' });
    g.appendChild(svgEl('rect', { x: minX, y: minY, width: maxX - minX, height: maxY - minY, rx: 8 }));
    var text = svgEl('text', { x: minX + 12, y: minY + 18 });
    text.textContent = '고립 · 링크 0 — ' + isolated.length + '건';
    g.appendChild(text);
    root.appendChild(g);
  }

  function renderSVG() {
    var svg = $('graph-svg');
    while (svg.firstChild) svg.removeChild(svg.firstChild);
    var data = state.data;
    var byID = nodesById(data);

    var minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    for (var i = 0; i < data.nodes.length; i++) {
      var n = data.nodes[i];
      var r = nodeRadius(n) + 20;
      minX = Math.min(minX, n.x - r);
      minY = Math.min(minY, n.y - r);
      maxX = Math.max(maxX, n.x + r);
      maxY = Math.max(maxY, n.y + r);
    }
    if (minX === Infinity) { minX = 0; minY = 0; maxX = 100; maxY = 100; }
    var pad = 20;
    var vb = {
      x: minX - pad, y: minY - pad,
      w: Math.max(50, maxX - minX + pad * 2),
      h: Math.max(50, maxY - minY + pad * 2)
    };
    svg.setAttribute('viewBox', vb.x + ' ' + vb.y + ' ' + vb.w + ' ' + vb.h);

    var defs = svgEl('defs', {});
    var marker = svgEl('marker', { id: 'graph-arrow', viewBox: '0 0 8 8', refX: 7, refY: 4,
      markerWidth: 7, markerHeight: 7, orient: 'auto-start-reverse' });
    marker.appendChild(svgEl('path', { d: 'M0,0 L8,4 L0,8 z', fill: 'var(--chart-gray)' }));
    defs.appendChild(marker);
    svg.appendChild(defs);

    var root = svgEl('g', { id: 'graph-root' });
    svg.appendChild(root);
    applyZoom(root, vb);

    renderIsolatedZone(root, data, byID);

    var connected = {};
    for (var e = 0; e < data.edges.length; e++) {
      if (!edgeVisible(data.edges[e])) continue;
      connected[data.edges[e].from] = true;
      connected[data.edges[e].to] = true;
    }

    for (var k = 0; k < data.edges.length; k++) {
      var edge = data.edges[k];
      var g = edgeGeometry(edge, byID);
      if (!g) continue;
      var group = svgEl('g', { class: 'edge edge--' + edge.kind + (edgeVisible(edge) ? '' : ' edge--dim') });
      if (state.selected !== null && edge.from !== state.selected && edge.to !== state.selected) {
        group.setAttribute('class', group.getAttribute('class') + ' edge--dim');
      }
      var hit;
      if (edge.kind === 'lineage') {
        var d = 'M' + g.x1 + ',' + g.y1 + ' Q' + g.mx + ',' + g.my + ' ' + g.x2 + ',' + g.y2;
        group.appendChild(svgEl('path', { d: d }));
        hit = svgEl('path', { d: d, fill: 'none', stroke: 'transparent', 'stroke-width': 8, 'pointer-events': 'stroke' });
      } else {
        group.appendChild(svgEl('line', { x1: g.x1, y1: g.y1, x2: g.x2, y2: g.y2 }));
        if (edge.kind === 'duplicates') {
          var g2 = edgeGeometry(edge, byID, -1);
          group.appendChild(svgEl('line', { x1: g2.x1, y1: g2.y1, x2: g2.x2, y2: g2.y2 }));
        }
        hit = svgEl('line', { x1: g.x1, y1: g.y1, x2: g.x2, y2: g.y2, stroke: 'transparent', 'stroke-width': 8, 'pointer-events': 'stroke' });
      }
      if (edge.count > 1) {
        var t = svgEl('text', { x: g.mx, y: g.my - 4, 'text-anchor': 'middle' });
        t.setAttribute('style', 'font-family:var(--font-mono);font-size:10px;fill:var(--text-muted)');
        t.textContent = 'x' + edge.count;
        group.appendChild(t);
      }
      group.appendChild(hit);
      group.addEventListener('mouseenter', function (e, b) {
        return function (ev) { showEdgeTooltip(ev, e, b); };
      }(edge, byID));
      group.addEventListener('mousemove', moveTooltip);
      group.addEventListener('mouseleave', hideTooltip);
      root.appendChild(group);
    }

    data.nodes.slice().sort(function (a, b) { return a.id - b.id; }).forEach(function (node) {
      var g = svgEl('g', {
        class: 'gnode gnode--' + node.temp + (node.pending ? ' gnode--pending' : '') +
          (node.folded ? ' gnode--folded' : '') +
          (state.selected === node.id ? ' gnode--selected' : '') +
          (!connected[node.id] && state.selected !== null && state.selected !== node.id ? ' gnode--dim' : '')
      });
      g.setAttribute('transform', 'translate(' + node.x + ',' + node.y + ')');
      var r = nodeRadius(node);
      if (state.selected === node.id) g.appendChild(svgEl('circle', { class: 'halo', r: r + 12 }));
      if (node.contradicted) g.appendChild(svgEl('circle', { class: 'ring', r: r + 4 }));
      g.appendChild(svgEl('circle', { r: r }));
      var name = svgEl('text', { y: r + 13 });
      name.textContent = node.folded ? trunc(node.domain, 12) + ' x' + node.members : trunc(node.topic, 14);
      g.appendChild(name);
      var idText = svgEl('text', { class: 'gid', y: r + 25 });
      idText.textContent = node.folded ? '#' + node.id : '#' + node.id + ' · read ' + node.read_count;
      g.appendChild(idText);

      g.addEventListener('mouseenter', function (n) {
        return function (ev) { showTooltip(ev, n); };
      }(node));
      g.addEventListener('mousemove', function (n) {
        return function (ev) { moveTooltip(ev); };
      }(node));
      g.addEventListener('mouseleave', hideTooltip);
      g.addEventListener('click', function (n) {
        return function (ev) {
          ev.stopPropagation();
          select(n.id);
        };
      }(node));
      root.appendChild(g);
    });
  }

  function applyZoom(root, vb) {
    var cx = vb.x + vb.w / 2;
    var cy = vb.y + vb.h / 2;
    root.setAttribute('transform',
      'translate(' + cx + ',' + cy + ') scale(' + state.zoom + ') translate(' + (-cx) + ',' + (-cy) + ')');
    $('graph-zoom-level').textContent = Math.round(state.zoom * 100) + '%';
  }

  function rezoom() {
    var root = document.querySelector('#graph-root');
    if (!root) return;
    var vb = $('graph-svg').getAttribute('viewBox').split(' ').map(Number);
    applyZoom(root, { x: vb[0], y: vb[1], w: vb[2], h: vb[3] });
  }

  function zoomBy(delta) {
    var next = Math.round((state.zoom + delta) * 10) / 10;
    if (next < ZOOM_MIN) next = ZOOM_MIN;
    if (next > ZOOM_MAX) next = ZOOM_MAX;
    if (next === state.zoom) return;
    state.zoom = next;
    rezoom();
  }

  function showTooltip(ev, node) {
    var tip = $('graph-tooltip');
    tip.textContent = '';
    var line = document.createElement('div');
    line.className = 'tip-title';
    line.textContent = (node.folded ? node.domain + ' x' + node.members : trunc(node.topic, 32));
    tip.appendChild(line);
    var parts = ['read ' + node.read_count, node.temp];
    if (node.confidence) parts.push('conf ' + node.confidence.toFixed(2));
    if (!node.folded && node.domain) parts.push(node.domain);
    if (node.pending) parts.push('pending');
    if (node.contradicted) parts.push('contradicted');
    if (state.data) {
      var links = 0;
      for (var i = 0; i < state.data.edges.length; i++) {
        if (state.data.edges[i].from === node.id || state.data.edges[i].to === node.id) links++;
      }
      parts.push('edges ' + links);
    }
    var meta = document.createElement('div');
    meta.className = 'tip-meta mono';
    meta.textContent = parts.join(' · ');
    tip.appendChild(meta);
    tip.hidden = false;
    moveTooltip(ev);
  }

  function edgeNodeLabel(node) {
    if (!node) return '?';
    return node.folded ? node.domain + ' x' + node.members : '#' + node.id + ' ' + trunc(node.topic, 16);
  }

  function showEdgeTooltip(ev, edge, byID) {
    var tip = $('graph-tooltip');
    tip.textContent = '';
    var line = document.createElement('div');
    line.className = 'tip-title';
    var rel = document.createElement('span');
    rel.setAttribute('data-i18n', edge.kind === 'lineage' ? 'graph.lineage' : 'graph.relation.' + edge.kind);
    rel.textContent = edge.kind;
    line.appendChild(rel);
    if (edge.count > 1) line.appendChild(document.createTextNode(' x' + edge.count));
    tip.appendChild(line);
    var meta = document.createElement('div');
    meta.className = 'tip-meta mono';
    meta.textContent = edgeNodeLabel(byID[edge.from]) + ' → ' + edgeNodeLabel(byID[edge.to]);
    tip.appendChild(meta);
    if (window.flint) window.flint.applyI18n(tip);
    tip.hidden = false;
    moveTooltip(ev);
  }

  function moveTooltip(ev) {
    var tip = $('graph-tooltip');
    var box = $('graph-canvas').getBoundingClientRect();
    tip.style.left = Math.min(ev.clientX - box.left + 12, box.width - 240) + 'px';
    tip.style.top = (ev.clientY - box.top + 12) + 'px';
  }

  function hideTooltip() {
    $('graph-tooltip').hidden = true;
  }

  function select(id) {
    state.selected = id;
    if (state.view !== 'all') return;
    renderSVG();
    var data = state.data;
    var byID = nodesById(data);
    if (id === null) {
      renderSummary();
      return;
    }
    renderNodeDetail(byID[id], byID, data);
  }

  function renderListFallback() {
    var list = $('graph-list');
    list.textContent = '';
    var h3 = document.createElement('h3');
    label(h3, 'graph.isolated', '고립 지식');
    list.appendChild(h3);
    var ul = document.createElement('ul');
    state.data.nodes.slice().sort(function (a, b) { return a.id - b.id; }).forEach(function (node) {
      var li = document.createElement('li');
      li.textContent = node.id + ' · ' + trunc(node.topic, 48) + ' · r' + node.read_count;
      ul.appendChild(li);
    });
    list.appendChild(ul);
    list.hidden = false;
    $('graph-svg').style.display = 'none';
    if (window.flint) window.flint.applyI18n(list);
  }

  function setView(mode) {
    state.view = mode;
    var modeEl = $('graph-view-mode');
    modeEl.setAttribute('data-i18n', mode === 'all' ? 'graph.view.all' : 'graph.view.list');
    modeEl.textContent = mode === 'all' ? '전체' : '목록';
    if (window.flint) window.flint.applyI18n(modeEl.parentNode);
  }

  function render() {
    var data = state.data;
    updateCounts(data);
    $('graph-svg').style.display = '';
    $('graph-list').hidden = true;
    $('graph-empty').hidden = true;
    if (data.nodes.length === 0) {
      $('graph-svg').style.display = 'none';
      $('graph-empty').hidden = false;
      renderSummary();
      return;
    }
    if (state.view === 'list') {
      renderListFallback();
      renderSummary();
      return;
    }
    if (state.selected !== null) {
      var byID = nodesById(data);
      if (!byID[state.selected]) state.selected = null;
    }
    renderSVG();
    if (state.selected === null) renderSummary();
    else select(state.selected);
  }

  function load() {
    fetch('/api/graph.json')
      .then(function (r) {
        if (!r.ok) throw new Error('http ' + r.status);
        return r.json();
      })
      .then(function (data) {
        state.data = data;
        render();
      })
      .catch(function () {
        $('graph-empty').hidden = false;
      });
  }

  function bindFilters() {
    var bar = $('graph-filters');
    if (!bar) return;
    var chips = bar.querySelectorAll('button.chip[data-rel]');
    for (var i = 0; i < chips.length; i++) {
      chips[i].addEventListener('click', function () {
        var kind = this.getAttribute('data-rel');
        if (TOGGLE_KINDS.indexOf(kind) < 0) return;
        state.filters[kind] = !state.filters[kind];
        this.classList.toggle('chip--on', state.filters[kind]);
        render();
      });
    }
    var viewToggle = $('graph-view-toggle');
    if (viewToggle) {
      viewToggle.addEventListener('click', function () {
        setView(state.view === 'all' ? 'list' : 'all');
        render();
      });
    }
    var zoomIn = $('graph-zoom-in');
    var zoomOut = $('graph-zoom-out');
    if (zoomIn) zoomIn.addEventListener('click', function () { zoomBy(ZOOM_STEP); });
    if (zoomOut) zoomOut.addEventListener('click', function () { zoomBy(-ZOOM_STEP); });
    var refresh = $('graph-refresh');
    if (refresh) refresh.addEventListener('click', load);
    var railClose = $('graph-rail-close');
    if (railClose) railClose.addEventListener('click', function () { select(null); });
    var canvas = $('graph-canvas');
    if (canvas) canvas.addEventListener('click', function () { select(null); });
  }

  function mount() {
    if (!document.getElementById('graph-canvas')) return;
    bindFilters();
    load();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', mount);
  } else {
    mount();
  }

  var observer = new MutationObserver(function () {
    if (document.getElementById('graph-canvas') && !document.getElementById('graph-root')) mount();
  });
  observer.observe(document.body, { childList: true, subtree: true });

  window.flintGraph = window.flintGraph || {};
  window.flintGraph.render = render;
})();
