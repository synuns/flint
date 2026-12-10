(function () {
  'use strict';

  var THEME_KEY = 'flint-theme';

  function resolveTheme(theme) {
    if (theme === 'system' || !theme) {
      theme = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
    }
    return theme === 'dark' ? 'dark' : 'light';
  }

  function applyTheme(theme) {
    var resolved = resolveTheme(theme);
    document.documentElement.setAttribute('data-theme', resolved);
    return resolved;
  }

  var i18nCatalog = null;

  function buildLangMap(catalog, lang) {
    var map = {};
    var keys = Object.keys(catalog);
    for (var i = 0; i < keys.length; i++) {
      var entry = catalog[keys[i]];
      if (entry && entry[lang] != null) map[keys[i]] = entry[lang];
    }
    return map;
  }

  function loadI18n(lang) {
    return fetch('/assets/i18n.json')
      .then(function (r) {
        if (!r.ok) return null;
        return r.json();
      })
      .then(function (catalog) {
        if (!catalog || !lang) return null;
        i18nCatalog = buildLangMap(catalog, lang);
        applyI18n();
        return i18nCatalog;
      })
      .catch(function () {
        return null;
      });
  }

  function formatI18n(tpl, args) {
    var out = tpl;
    for (var i = 0; i < args.length; i++) {
      out = out.split('{' + i + '}').join(args[i]);
    }
    return out;
  }

  function applyI18n(root) {
    if (!i18nCatalog) return;
    var scope = root || document;
    var nodes = scope.querySelectorAll('[data-i18n],[data-i18n-title],[data-i18n-aria-label],[data-i18n-fmt]');
    for (var i = 0; i < nodes.length; i++) {
      var el = nodes[i];
      var fmtKey = el.getAttribute('data-i18n-fmt');
      if (fmtKey != null && i18nCatalog[fmtKey] != null) {
        var rawArgs = el.getAttribute('data-i18n-args');
        var args = rawArgs == null || rawArgs === '' ? [] : rawArgs.split(',');
        el.textContent = formatI18n(i18nCatalog[fmtKey], args);
      }
      var key = el.getAttribute('data-i18n');
      if (key != null && i18nCatalog[key] != null) el.textContent = i18nCatalog[key];
      var attrs = Array.prototype.slice.call(el.attributes);
      for (var j = 0; j < attrs.length; j++) {
        var name = attrs[j].name;
        if (name.indexOf('data-i18n-') !== 0) continue;
        if (name === 'data-i18n-fmt' || name === 'data-i18n-args') continue;
        var attr = name.slice('data-i18n-'.length);
        if (!attr) continue;
        var val = i18nCatalog[attrs[j].value];
        if (val != null) el.setAttribute(attr, val);
      }
    }
  }

  function atDocEnd() {
    var doc = document.documentElement;
    return doc.scrollHeight - doc.clientHeight - window.scrollY <= 8;
  }

  function scrollToDocEnd() {
    requestAnimationFrame(function () {
      window.scrollTo({ top: document.documentElement.scrollHeight, behavior: 'smooth' });
    });
  }

  function replaceMain(html) {
    var next = new DOMParser().parseFromString(html, 'text/html').querySelector('main');
    var cur = document.querySelector('main');
    if (!next || !cur) return;
    var wasAtEnd = atDocEnd();
    cur.replaceWith(next);
    applyI18n(next);
    if (wasAtEnd) scrollToDocEnd();
  }

  function refresh() {
    return fetch(location.href)
      .then(function (r) { return r.text(); })
      .then(replaceMain)
      .catch(function () {});
  }

  function startPolling() {
    var poll = parseInt(document.body.getAttribute('data-poll'), 10);
    if (poll > 0) {
      setInterval(refresh, poll * 1000);
      document.body.setAttribute('data-polling', 'on');
    }
  }

  function initTheme() {
    var url = new URLSearchParams(location.search).get('theme');
    var stored = null;
    try {
      stored = window.localStorage.getItem(THEME_KEY);
    } catch (e) {}
    applyTheme(url || stored || 'system');
  }

  initTheme();
  startPolling();

  document.addEventListener('click', function (e) {
    var tabs = document.getElementById('flint-tabs');
    if (!tabs || !tabs.contains(e.target) || !atDocEnd()) return;
    scrollToDocEnd();
  }, true);

  function approvePending(btn, card, id) {
    if (btn.disabled) return;
    btn.disabled = true;
    fetch('/api/pending/' + encodeURIComponent(id) + '/approve', { method: 'POST' })
      .then(function (r) {
        return r.json().catch(function () { return {}; }).then(function (b) { return { ok: r.ok, body: b }; });
      })
      .then(function (res) {
        if (!res.ok) throw new Error(res.body.error || 'HTTP error');
        card.remove();
        refresh();
      })
      .catch(function (err) {
        console.error('flint approve failed:', err);
        btn.disabled = false;
        btn.classList.add('pbtn--error');
      });
  }

  function holdPending(btn, card, id) {
    if (btn.disabled) return;
    btn.disabled = true;
    fetch('/api/pending/' + encodeURIComponent(id) + '/hold', { method: 'POST' })
      .then(function (r) {
        return r.json().catch(function () { return {}; }).then(function (b) { return { ok: r.ok, body: b }; });
      })
      .then(function (res) {
        if (!res.ok) throw new Error(res.body.error || 'HTTP error');
        card.remove();
        refresh();
      })
      .catch(function (err) {
        console.error('flint hold failed:', err);
        btn.disabled = false;
        btn.classList.add('pbtn--error');
      });
  }

  document.addEventListener('click', function (e) {
    var btn = e.target && e.target.closest ? e.target.closest('.pbtn') : null;
    if (!btn) return;
    var card = btn.closest('.pending-card[data-id]');
    if (!card) return;
    var id = card.getAttribute('data-id');
    var action = btn.getAttribute('data-action');
    if (action === 'approve') approvePending(btn, card, id);
    else if (action === 'hold') holdPending(btn, card, id);
  });

  function postMaintain(btn, card, path, body) {
    if (btn.disabled) return;
    btn.disabled = true;
    fetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
      .then(function (r) {
        return r.json().catch(function () { return {}; }).then(function (b) { return { ok: r.ok, body: b }; });
      })
      .then(function (res) {
        if (!res.ok) throw new Error(res.body.error || 'HTTP error');
        card.remove();
        refresh();
      })
      .catch(function (err) {
        console.error('flint maintain failed:', err);
        btn.disabled = false;
        btn.classList.add('pbtn--error');
      });
  }

  document.addEventListener('click', function (e) {
    var btn = e.target && e.target.closest ? e.target.closest('.pbtn') : null;
    if (!btn) return;
    var card = btn.closest('.suspect-card[data-ids]');
    if (!card) return;
    var rawIds = (card.getAttribute('data-ids') || '').split(',');
    var ids = [];
    for (var i = 0; i < rawIds.length; i++) {
      var n = parseInt(rawIds[i], 10);
      if (n > 0) ids.push(n);
    }
    if (!ids.length) return;
    var action = btn.getAttribute('data-action');
    if (action === 'supersede' && ids.length > 1) {
      postMaintain(btn, card, '/api/maintain/supersede', { old: ids[0], by: ids[1] });
    } else if (action === 'prune') {
      postMaintain(btn, card, '/api/maintain/prune', { ids: ids });
    }
  });

  function t(key, fallback) {
    if (i18nCatalog && i18nCatalog[key] != null) return i18nCatalog[key];
    return fallback;
  }

  var tipNode = null;

  function panelTip() {
    if (!tipNode) {
      tipNode = document.createElement('div');
      tipNode.className = 'panel-tip';
      var title = document.createElement('span');
      title.className = 'panel-tip-title';
      var meta = document.createElement('span');
      meta.className = 'panel-tip-meta';
      tipNode.appendChild(title);
      tipNode.appendChild(meta);
      tipNode.hidden = true;
      document.body.appendChild(tipNode);
    }
    return tipNode;
  }

  function hidePanelTip() {
    if (tipNode) tipNode.hidden = true;
  }

  function placePanelTip(evt) {
    var tip = panelTip();
    var x = evt.clientX + 14;
    var y = evt.clientY + 14;
    var rect = tip.getBoundingClientRect();
    if (x + rect.width + 8 > window.innerWidth) x = Math.max(8, window.innerWidth - rect.width - 8);
    if (y + rect.height + 8 > window.innerHeight) y = Math.max(8, window.innerHeight - rect.height - 8);
    tip.style.left = x + 'px';
    tip.style.top = y + 'px';
  }

  document.addEventListener('mouseover', function (e) {
    var el = e.target && e.target.closest ? e.target.closest('[data-tip-title]') : null;
    if (!el) return;
    var tip = panelTip();
    tip.firstChild.textContent = el.getAttribute('data-tip-title') || '';
    tip.lastChild.textContent = el.getAttribute('data-tip-meta') || '';
    tip.hidden = false;
    placePanelTip(e);
  });

  document.addEventListener('mousemove', function (e) {
    if (tipNode && !tipNode.hidden) placePanelTip(e);
  });

  document.addEventListener('mouseout', function (e) {
    var el = e.target && e.target.closest ? e.target.closest('[data-tip-title]') : null;
    if (el && !(e.relatedTarget && el.contains(e.relatedTarget))) hidePanelTip();
  });

  window.addEventListener('scroll', hidePanelTip, true);

  window.flint = {
    applyTheme: applyTheme,
    resolveTheme: resolveTheme,
    loadI18n: loadI18n,
    applyI18n: applyI18n,
    refresh: refresh,
    t: t,
    THEME_KEY: THEME_KEY
  };
})();
