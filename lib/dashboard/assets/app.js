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

  var APPROVE_UNDO_MS = 5000;

  var toastWrap = null;

  function toastContainer() {
    if (!toastWrap) {
      toastWrap = document.createElement('div');
      toastWrap.className = 'toast-stack';
      document.body.appendChild(toastWrap);
    }
    return toastWrap;
  }

  function showToast(opts) {
    var tone = opts.tone || 'ok';
    var el = document.createElement('div');
    el.className = 'toast toast--' + tone;
    var msg = document.createElement('span');
    msg.className = 'toast-msg';
    msg.textContent = opts.message;
    el.appendChild(msg);
    if (opts.actionLabel) {
      var act = document.createElement('button');
      act.type = 'button';
      act.className = 'toast-action';
      act.textContent = opts.actionLabel;
      el.appendChild(act);
    }
    var close = document.createElement('button');
    close.type = 'button';
    close.className = 'toast-close';
    close.setAttribute('aria-label', t('common.close', '닫기'));
    close.textContent = '×';
    el.appendChild(close);
    var duration = opts.duration != null ? opts.duration : (tone === 'error' ? 8000 : 5000);
    var timer = setTimeout(dismiss, duration);
    function dismiss() {
      clearTimeout(timer);
      if (el.parentNode) el.parentNode.removeChild(el);
    }
    close.addEventListener('click', function () {
      dismiss();
    });
    if (act) {
      act.addEventListener('click', function () {
        dismiss();
        if (opts.onAction) opts.onAction();
      });
    }
    toastContainer().appendChild(el);
    return { dismiss: dismiss };
  }

  function postJSON(path, body) {
    return fetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body || {})
    }).then(function (r) {
      return r.json().catch(function () { return {}; }).then(function (b) { return { ok: r.ok, body: b }; });
    });
  }

  function cardTopic(card) {
    var el = card.querySelector('.pending-topic, .pending-row-topic');
    return el ? el.textContent.trim() : '';
  }

  function restoreCard(card, parent, next) {
    if (card.parentNode) return;
    if (next && next.parentNode === parent) parent.insertBefore(card, next);
    else parent.appendChild(card);
  }

  function approvePending(btn, card, id) {
    if (btn.disabled) return;
    var sel = card.querySelector('[data-claim-select]');
    var chosen = sel ? sel.value : '';
    if (sel && !chosen) {
      showToast({ message: t('toast.claim_required', 'claim 미설정 — 유형을 선택한 뒤 승인'), tone: 'error' });
      return;
    }
    var body = chosen ? { claim: chosen } : {};
    var topic = cardTopic(card);
    var parent = card.parentNode;
    var next = card.nextSibling;
    card.remove();
    var committed = false;
    var timer = setTimeout(function () {
      committed = true;
      postJSON('/api/pending/' + encodeURIComponent(id) + '/approve', body)
        .then(function (res) {
          if (!res.ok) throw new Error(res.body.error || 'HTTP error');
          refresh();
        })
        .catch(function (err) {
          console.error('flint approve failed:', err);
          restoreCard(card, parent, next);
          btn.classList.add('pbtn--error');
          showToast({ message: t('toast.approve_failed', '승인 실패') + ': ' + err.message, tone: 'error' });
        });
    }, APPROVE_UNDO_MS);
    showToast({
      message: t('toast.approved', '승인됨') + ': #' + id + (topic ? ' ' + topic : ''),
      tone: 'ok',
      duration: APPROVE_UNDO_MS,
      actionLabel: t('toast.undo', '취소'),
      onAction: function () {
        if (committed) return;
        clearTimeout(timer);
        restoreCard(card, parent, next);
      }
    });
  }

  function holdPending(btn, card, id) {
    if (btn.disabled) return;
    btn.disabled = true;
    postJSON('/api/pending/' + encodeURIComponent(id) + '/hold')
      .then(function (res) {
        if (!res.ok) throw new Error(res.body.error || 'HTTP error');
        card.remove();
        showToast({ message: t('toast.held', '보류 처리') + ': #' + id, tone: 'ok' });
        refresh();
      })
      .catch(function (err) {
        console.error('flint hold failed:', err);
        btn.disabled = false;
        btn.classList.add('pbtn--error');
        showToast({ message: t('toast.hold_failed', '보류 실패') + ': ' + err.message, tone: 'error' });
      });
  }

  function approveAllPending(btn) {
    if (btn.disabled) return;
    btn.disabled = true;
    postJSON('/api/pending/approve-all', {})
      .then(function (res) {
        btn.disabled = false;
        if (!res.ok) throw new Error(res.body.error || 'HTTP error');
        var approved = res.body.approved_n != null ? res.body.approved_n : (res.body.approved || []).length;
        var skipped = res.body.skipped_n != null ? res.body.skipped_n : (res.body.skipped || []).length;
        var msg = t('toast.approve_all_done', '전체 승인 완료') + ': ' +
          t('toast.approve_all_approved', '승인') + ' ' + approved +
          (skipped > 0 ? ' · ' + t('toast.approve_all_skipped', '스킵(claim 미설정)') + ' ' + skipped : '');
        showToast({ message: msg, tone: skipped > 0 ? 'warn' : 'ok' });
        refresh();
      })
      .catch(function (err) {
        btn.disabled = false;
        showToast({ message: t('toast.approve_all_failed', '전체 승인 실패') + ': ' + err.message, tone: 'error' });
      });
  }

  document.addEventListener('click', function (e) {
    var btn = e.target && e.target.closest ? e.target.closest('[data-action="approve-all"]') : null;
    if (btn) approveAllPending(btn);
  });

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

  function postMaintain(btn, card, path, body, label, ids) {
    if (btn.disabled) return;
    btn.disabled = true;
    postJSON(path, body)
      .then(function (res) {
        if (!res.ok) throw new Error(res.body.error || 'HTTP error');
        card.remove();
        showToast({ message: label + ': ' + ids, tone: 'ok' });
        refresh();
      })
      .catch(function (err) {
        console.error('flint maintain failed:', err);
        btn.disabled = false;
        btn.classList.add('pbtn--error');
        showToast({ message: t('toast.maintain_failed', '유지보수 실패') + ': ' + err.message, tone: 'error' });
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
    var idLabels = [];
    for (var j = 0; j < ids.length; j++) idLabels.push('#' + ids[j]);
    var action = btn.getAttribute('data-action');
    if (action === 'supersede' && ids.length > 1) {
      postMaintain(btn, card, '/api/maintain/supersede', { old: ids[0], by: ids[1] },
        t('tab.maintenance.supersede', '대체'), idLabels.join(' vs '));
    } else if (action === 'prune') {
      postMaintain(btn, card, '/api/maintain/prune', { ids: ids },
        t('tab.maintenance.prune', '정리'), idLabels.join(' · '));
    }
  });

  function t(key, fallback) {
    if (i18nCatalog && i18nCatalog[key] != null) return i18nCatalog[key];
    return fallback;
  }

  var tipNode = null;
  var hoverTipEl = null;
  var tipRafId = 0;
  var tipLastX = 0;
  var tipLastY = 0;
  var tipRectCache = null;
  var hostBoundsCache = null;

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
    hoverTipEl = null;
    tipRectCache = null;
    hostBoundsCache = null;
    if (tipRafId) { cancelAnimationFrame(tipRafId); tipRafId = 0; }
    if (tipNode) tipNode.hidden = true;
  }

  function capturePanelTipRects() {
    tipRectCache = tipNode.getBoundingClientRect();
    var host = hoverTipEl && hoverTipEl.isConnected ? hoverTipEl.closest('.card') : null;
    hostBoundsCache = host ? host.getBoundingClientRect() : null;
  }

  function placePanelTip(evt) {
    tipLastX = evt.clientX;
    tipLastY = evt.clientY;
    if (tipRafId) return;
    tipRafId = requestAnimationFrame(positionPanelTip);
  }

  function positionPanelTip() {
    tipRafId = 0;
    if (!tipNode || tipNode.hidden) return;
    if (!hoverTipEl || !hoverTipEl.isConnected || !hoverTipEl.matches(':hover')) {
      hidePanelTip();
      return;
    }
    var x = tipLastX + 14;
    var y = tipLastY + 14;
    var rect = tipRectCache || { width: 0, height: 0 };
    var bounds = hostBoundsCache;
    var left = bounds ? bounds.left + 8 : 8;
    var top = bounds ? bounds.top + 8 : 8;
    var right = bounds ? bounds.right : window.innerWidth;
    var bottom = bounds ? bounds.bottom : window.innerHeight;
    if (x + rect.width + 8 > right) x = Math.max(left, right - rect.width - 8);
    if (y + rect.height + 8 > bottom) y = Math.max(top, bottom - rect.height - 8);
    tipNode.style.left = x + 'px';
    tipNode.style.top = y + 'px';
  }

  document.addEventListener('mouseover', function (e) {
    var el = e.target && e.target.closest ? e.target.closest('[data-tip-title]') : null;
    if (!el) return;
    var tip = panelTip();
    if (hoverTipEl !== el) {
      tip.firstChild.textContent = el.getAttribute('data-tip-title') || '';
      tip.lastChild.textContent = el.getAttribute('data-tip-meta') || '';
      hoverTipEl = el;
      tip.hidden = false;
      capturePanelTipRects();
    }
    placePanelTip(e);
  });

  document.addEventListener('mousemove', function (e) {
    if (!tipNode || tipNode.hidden) return;
    placePanelTip(e);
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
