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

  var KNOWLEDGE_URL = '/api/knowledge.json';
  var KNOWLEDGE_LABELS = {
    'tab.knowledge.loading': '불러오는 중...',
    'tab.knowledge.empty': '표시할 지식이 없습니다.',
    'tab.knowledge.error': '지식을 불러올 수 없습니다.',
    'tab.knowledge.not_found': '해당 지식을 찾을 수 없습니다.',
    'tab.knowledge.retry': '다시 시도',
    'tab.knowledge.total_fmt': '총 {0}건',
    'tab.knowledge.truncated': '상한 도달 — 일부만 표시됩니다.',
    'tab.knowledge.detail_content': '본문',
    'tab.knowledge.detail_links': '연관 지식',
    'tab.knowledge.detail_origin': '출처',
    'tab.knowledge.superseded_fmt': '#{0}으로 대체됨'
  };
  var KNOWLEDGE_MQ = window.matchMedia ? window.matchMedia('(max-width: 390px)') : null;
  var knowledgeItems = null;
  var knowledgeTotal = 0;
  var knowledgeTruncated = false;

  function knowledgeText(key) {
    return t(key, KNOWLEDGE_LABELS[key] != null ? KNOWLEDGE_LABELS[key] : key);
  }

  function knowledgeClear(el) {
    while (el && el.firstChild) el.removeChild(el.firstChild);
  }

  function knowledgeBindToggle(acc) {
    if (acc.__flintKnowledgeToggle) return;
    acc.__flintKnowledgeToggle = true;
    acc.addEventListener('toggle', function () {
      if (acc.open) knowledgeLoadList(false);
    });
  }

  function knowledgeEnsureMount() {
    var panel = document.getElementById('flint-tab-knowledge-panel');
    var acc = document.getElementById('flint-accordion-knowledge');
    var body = acc ? acc.querySelector('.tabs-accordion-body') : null;
    if (!panel || !acc || !body) return null;
    knowledgeBindToggle(acc);
    var mobile = !!(KNOWLEDGE_MQ && KNOWLEDGE_MQ.matches);
    if (mobile && panel.firstElementChild) {
      while (panel.firstChild) body.appendChild(panel.firstChild);
    } else if (!mobile && body.firstElementChild) {
      while (body.firstChild) panel.appendChild(body.firstChild);
    }
    return mobile ? body : panel;
  }

  function knowledgeRootEls(root) {
    return {
      list: root.querySelector('#knowledge-list'),
      detail: root.querySelector('#knowledge-detail'),
      claim: root.querySelector('#knowledge-claim-filter'),
      search: root.querySelector('#knowledge-search'),
      total: root.querySelector('#knowledge-total'),
      loading: root.querySelector('[data-i18n="tab.knowledge.loading"]'),
      empty: root.querySelector('[data-i18n="tab.knowledge.empty"]')
    };
  }

  function knowledgeStateNode(key, retry) {
    var box = document.createElement('div');
    box.className = 'knowledge-state';
    var msg = document.createElement('span');
    msg.className = 'knowledge-state-msg';
    msg.setAttribute('data-i18n', key);
    msg.textContent = knowledgeText(key);
    box.appendChild(msg);
    if (retry) box.appendChild(knowledgeRetryNode());
    return box;
  }

  function knowledgeRetryNode() {
    var btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'knowledge-retry';
    btn.setAttribute('data-action', 'knowledge-retry');
    btn.setAttribute('data-i18n', 'tab.knowledge.retry');
    btn.textContent = knowledgeText('tab.knowledge.retry');
    return btn;
  }

  function knowledgeTagNode(name) {
    var tag = document.createElement('button');
    tag.type = 'button';
    tag.className = 'knowledge-tag';
    tag.textContent = name;
    tag.setAttribute('data-action', 'knowledge-tag');
    return tag;
  }

  function knowledgeMatches(item, claim, query) {
    if (claim && (item.claim || '') !== claim) return false;
    if (!query) return true;
    var hay = ((item.topic || '') + ' ' + (item.tags || '') + ' ' + (item.claim || '')).toLowerCase();
    return hay.indexOf(query) > -1;
  }

  function knowledgeCardNode(item) {
    var card = document.createElement('article');
    card.className = 'knowledge-card';
    card.setAttribute('data-id', String(item.id != null ? item.id : ''));
    var topic = document.createElement('h4');
    topic.className = 'knowledge-card-topic';
    topic.textContent = item.topic || '';
    card.appendChild(topic);
    var meta = document.createElement('p');
    meta.className = 'knowledge-card-meta';
    var metaParts = [];
    if (item.claim) metaParts.push(item.claim);
    if (item.origin) metaParts.push(item.origin);
    meta.textContent = metaParts.join(' · ');
    card.appendChild(meta);
    var stats = document.createElement('p');
    stats.className = 'knowledge-card-stats';
    var statsParts = [];
    if (item.confidence != null) statsParts.push(item.confidence + '%');
    if (item.recall_score != null) statsParts.push('recall ' + item.recall_score);
    if (item.read_count != null) statsParts.push('read ' + item.read_count);
    if (item.last_recalled_at) statsParts.push(item.last_recalled_at);
    stats.textContent = statsParts.join(' · ');
    card.appendChild(stats);
    var tags = document.createElement('div');
    tags.className = 'knowledge-card-tags';
    var names = (item.tags || '').split(',');
    for (var i = 0; i < names.length; i++) {
      var nm = names[i].trim();
      if (nm) tags.appendChild(knowledgeTagNode(nm));
    }
    card.appendChild(tags);
    return card;
  }

  function knowledgeListLoading() {
    var root = knowledgeEnsureMount();
    var els = root ? knowledgeRootEls(root) : null;
    if (!els || !els.list) return null;
    if (els.loading) els.loading.hidden = false;
    if (els.empty) els.empty.hidden = true;
    if (els.total) els.total.hidden = true;
    knowledgeClear(els.list);
    els.list.hidden = true;
    return els;
  }

  function knowledgeListError() {
    var root = knowledgeEnsureMount();
    var els = root ? knowledgeRootEls(root) : null;
    if (!els || !els.list) return;
    if (els.loading) els.loading.hidden = true;
    if (els.empty) els.empty.hidden = true;
    if (els.total) els.total.hidden = true;
    knowledgeClear(els.list);
    els.list.hidden = false;
    els.list.appendChild(knowledgeStateNode('tab.knowledge.error', true));
  }

  function renderKnowledgeCards() {
    var root = knowledgeEnsureMount();
    if (!root || knowledgeItems == null) return;
    var els = knowledgeRootEls(root);
    if (!els.list) return;
    if (els.loading) els.loading.hidden = true;
    if (els.total) {
      els.total.setAttribute('data-i18n-args', String(knowledgeTotal));
      var totalText = formatI18n(knowledgeText('tab.knowledge.total_fmt'), [String(knowledgeTotal)]);
      if (knowledgeTruncated) totalText = totalText + ' · ' + knowledgeText('tab.knowledge.truncated');
      els.total.textContent = totalText;
      els.total.hidden = false;
    }
    knowledgeClear(els.list);
    var claim = els.claim ? els.claim.value : '';
    var query = els.search ? els.search.value.trim().toLowerCase() : '';
    var shown = 0;
    for (var i = 0; i < knowledgeItems.length; i++) {
      if (!knowledgeMatches(knowledgeItems[i], claim, query)) continue;
      els.list.appendChild(knowledgeCardNode(knowledgeItems[i]));
      shown++;
    }
    els.list.hidden = false;
    if (els.empty) {
      if (shown === 0) {
        els.empty.hidden = false;
        var prev = els.empty.querySelector('.knowledge-retry');
        if (prev) prev.remove();
        if (knowledgeItems.length === 0) els.empty.appendChild(knowledgeRetryNode());
      } else {
        els.empty.hidden = true;
      }
    }
  }

  function knowledgeLoadList(force) {
    if (!force && knowledgeItems) {
      renderKnowledgeCards();
      return;
    }
    var els = knowledgeListLoading();
    if (!els) return;
    fetch(KNOWLEDGE_URL)
      .then(function (r) {
        if (!r.ok) throw new Error('HTTP ' + r.status);
        return r.json();
      })
      .then(function (data) {
        knowledgeItems = data && data.items ? data.items : [];
        knowledgeTotal = data && data.total != null ? data.total : knowledgeItems.length;
        knowledgeTruncated = !!(data && data.truncated);
        renderKnowledgeCards();
      })
      .catch(function () {
        knowledgeItems = null;
        knowledgeListError();
      });
  }

  function knowledgeLabelNode(cls, key) {
    var h = document.createElement('h5');
    h.className = cls;
    h.setAttribute('data-i18n', key);
    h.textContent = knowledgeText(key);
    return h;
  }

  function knowledgeLinkNode(link) {
    var li = document.createElement('li');
    var btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'knowledge-link';
    btn.setAttribute('data-id', String(link.id != null ? link.id : ''));
    var parts = [];
    if (link.rel) parts.push(link.rel);
    if (link.topic) parts.push(link.topic);
    if (link.id != null) parts.push('#' + link.id);
    btn.textContent = parts.join(' · ');
    li.appendChild(btn);
    return li;
  }

  function knowledgeDetailState(key) {
    var root = knowledgeEnsureMount();
    var els = root ? knowledgeRootEls(root) : null;
    if (!els || !els.detail) return null;
    knowledgeClear(els.detail);
    els.detail.hidden = false;
    if (key) els.detail.appendChild(knowledgeStateNode(key, false));
    return els;
  }

  function renderKnowledgeDetail(data) {
    var root = knowledgeEnsureMount();
    var els = root ? knowledgeRootEls(root) : null;
    if (!els || !els.detail) return;
    var detail = els.detail;
    knowledgeClear(detail);
    detail.hidden = false;
    var topic = document.createElement('h4');
    topic.className = 'knowledge-detail-topic';
    topic.textContent = data.topic || ('#' + data.id);
    detail.appendChild(topic);
    if (data.superseded_by) {
      var sup = document.createElement('p');
      sup.className = 'knowledge-detail-superseded';
      sup.textContent = formatI18n(knowledgeText('tab.knowledge.superseded_fmt'), [String(data.superseded_by)]);
      detail.appendChild(sup);
    }
    if (data.origin) {
      var origin = document.createElement('p');
      origin.className = 'knowledge-detail-origin';
      origin.textContent = knowledgeText('tab.knowledge.detail_origin') + ': ' + data.origin;
      detail.appendChild(origin);
    }
    detail.appendChild(knowledgeLabelNode('knowledge-detail-content-label', 'tab.knowledge.detail_content'));
    var content = document.createElement('div');
    content.className = 'knowledge-detail-content';
    content.textContent = data.content || '';
    detail.appendChild(content);
    if (data.links && data.links.length) {
      detail.appendChild(knowledgeLabelNode('knowledge-detail-links-label', 'tab.knowledge.detail_links'));
      var list = document.createElement('ul');
      list.className = 'knowledge-detail-links';
      for (var i = 0; i < data.links.length; i++) list.appendChild(knowledgeLinkNode(data.links[i]));
      detail.appendChild(list);
    }
  }

  function knowledgeLoadDetail(id) {
    if (!id) return;
    if (!knowledgeDetailState('tab.knowledge.loading')) return;
    fetch(KNOWLEDGE_URL + '?id=' + encodeURIComponent(id))
      .then(function (r) {
        if (r.status === 404) throw new Error('not_found');
        if (!r.ok) throw new Error('HTTP ' + r.status);
        return r.json();
      })
      .then(function (data) {
        if (!data || data.id == null) throw new Error('not_found');
        renderKnowledgeDetail(data);
      })
      .catch(function (err) {
        var key = err && err.message === 'not_found' ? 'tab.knowledge.not_found' : 'tab.knowledge.error';
        if (!knowledgeDetailState(key)) return;
      });
  }

  document.addEventListener('change', function (e) {
    var el = e.target;
    if (!el) return;
    if (el.id === 'flint-tab-knowledge' && el.checked) {
      knowledgeLoadList(false);
    } else if (el.id === 'knowledge-claim-filter') {
      renderKnowledgeCards();
    }
  });

  document.addEventListener('input', function (e) {
    if (e.target && e.target.id === 'knowledge-search') renderKnowledgeCards();
  });

  document.addEventListener('click', function (e) {
    if (!e.target || !e.target.closest) return;
    if (e.target.closest('[data-action="knowledge-retry"]')) {
      knowledgeLoadList(true);
      return;
    }
    var tag = e.target.closest('[data-action="knowledge-tag"]');
    if (tag) {
      var search = document.getElementById('knowledge-search');
      if (search) {
        search.value = tag.textContent.trim();
        renderKnowledgeCards();
      }
      return;
    }
    var link = e.target.closest('.knowledge-link[data-id]');
    if (link) {
      knowledgeLoadDetail(link.getAttribute('data-id'));
      return;
    }
    var card = e.target.closest('.knowledge-card[data-id]');
    if (card) knowledgeLoadDetail(card.getAttribute('data-id'));
  });

  if (KNOWLEDGE_MQ) {
    var knowledgeOnMedia = function () {
      if (knowledgeItems != null) renderKnowledgeCards();
    };
    if (KNOWLEDGE_MQ.addEventListener) KNOWLEDGE_MQ.addEventListener('change', knowledgeOnMedia);
    else if (KNOWLEDGE_MQ.addListener) KNOWLEDGE_MQ.addListener(knowledgeOnMedia);
  }

  function t(key, fallback) {
    if (i18nCatalog && i18nCatalog[key] != null) return i18nCatalog[key];
    return fallback;
  }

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
