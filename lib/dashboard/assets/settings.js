(function () {
  'use strict';

  var STORAGE_KEY = 'flint.settings';
  var THEME_MIRROR_KEY = 'flint-theme';
  var SETTING_KEYS = ['lang', 'theme', 'tz', 'window', 'poll'];
  var URL_KEYS = ['theme', 'window', 'poll'];
  var URL_PARAM = { theme: 'theme', window: 'days', poll: 'poll' };
  var URL_VALUE = {
    theme: function (v) { return v; },
    window: function (v) { return String(parseInt(v, 10) || 7); },
    poll: function (v) { return String(POLL_SECONDS[v] || 0); }
  };

  var DEFAULTS = {
    lang: 'system',
    theme: 'system',
    tz: 'local',
    window: '14d',
    poll: 'off'
  };

  var CHOICES = {
    lang: ['system', 'ko', 'en'],
    theme: ['system', 'dark', 'light'],
    tz: ['local', 'utc'],
    window: ['7d', '14d'],
    poll: ['off', '30s', '60s', '300s', '900s']
  };

  var POLL_SECONDS = { off: 0, '30s': 30, '60s': 60, '300s': 300, '900s': 900 };

  var panel = null;
  var backdrop = null;
  var current = null;
  var pollTimer = null;

  function normalize(value, key) {
    var choices = CHOICES[key] || [];
    if (choices.indexOf(value) >= 0) return value;
    return DEFAULTS[key];
  }

  function readStoredKey(raw, key) {
    try {
      var parsed = JSON.parse(raw);
      if (parsed && typeof parsed === 'object') return parsed[key];
    } catch (e) {}
    return null;
  }

  function loadSettings() {
    var raw = null;
    try {
      raw = window.localStorage.getItem(STORAGE_KEY);
    } catch (e) {}
    var out = {};
    for (var i = 0; i < SETTING_KEYS.length; i++) {
      var key = SETTING_KEYS[i];
      var stored = raw ? readStoredKey(raw, key) : null;
      out[key] = normalize(stored, key);
    }
    return out;
  }

  function saveSettings(settings) {
    try {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
    } catch (e) {}
  }

  function clearStorage() {
    try {
      window.localStorage.removeItem(STORAGE_KEY);
      window.localStorage.removeItem(THEME_MIRROR_KEY);
    } catch (e) {}
  }

  function pollFromSeconds(seconds) {
    var best = '30s';
    var dist = Infinity;
    for (var k in POLL_SECONDS) {
      if (k === 'off') continue;
      var d = Math.abs(POLL_SECONDS[k] - seconds);
      if (d < dist) {
        dist = d;
        best = k;
      }
    }
    return best;
  }

  function readURLSettings() {
    var params = new URLSearchParams(location.search);
    var out = {};
    var themeRaw = params.get('theme');
    if (themeRaw != null) out.theme = normalize(themeRaw, 'theme');
    var daysRaw = parseInt(params.get('days'), 10);
    if (!isNaN(daysRaw) && daysRaw > 0) out.window = daysRaw <= 7 ? '7d' : '14d';
    var pollRaw = parseInt(params.get('poll'), 10);
    if (!isNaN(pollRaw) && pollRaw > 0) out.poll = pollFromSeconds(pollRaw);
    return out;
  }

  function writeURLSettings(settings) {
    var params = new URLSearchParams(location.search);
    for (var i = 0; i < URL_KEYS.length; i++) {
      var key = URL_KEYS[i];
      var value = settings[key];
      if (value && value !== DEFAULTS[key]) {
        params.set(URL_PARAM[key], URL_VALUE[key](value));
      } else {
        params.delete(URL_PARAM[key]);
      }
    }
    var qs = params.toString();
    history.replaceState(null, '', location.pathname + (qs ? '?' + qs : '') + location.hash);
  }

  function clearURLSettings() {
    var params = new URLSearchParams(location.search);
    for (var i = 0; i < URL_KEYS.length; i++) params.delete(URL_PARAM[URL_KEYS[i]]);
    var qs = params.toString();
    history.replaceState(null, '', location.pathname + (qs ? '?' + qs : '') + location.hash);
  }

  function detectLang() {
    var nav = navigator.language || 'en';
    return nav.indexOf('ko') === 0 ? 'ko' : 'en';
  }

  function effectiveLang(setting) {
    return setting === 'ko' || setting === 'en' ? setting : detectLang();
  }

  function resolvedTheme(setting) {
    if (setting === 'dark' || setting === 'light') return setting;
    if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) return 'dark';
    return 'light';
  }

  function applySetting(key, value) {
    if (key === 'theme') {
      if (window.flint && window.flint.applyTheme) {
        window.flint.applyTheme(value);
      } else {
        document.documentElement.setAttribute('data-theme', resolvedTheme(value));
      }
      try {
        window.localStorage.setItem(THEME_MIRROR_KEY, value);
      } catch (e) {}
      document.dispatchEvent(new CustomEvent('flint:theme', {
        detail: { setting: value, theme: resolvedTheme(value) }
      }));
    }
    if (key === 'lang') {
      document.documentElement.setAttribute('lang', effectiveLang(value));
      if (window.flint && window.flint.loadI18n) window.flint.loadI18n(effectiveLang(value));
    }
    if (key === 'tz') {
      document.dispatchEvent(new CustomEvent('flint:tz', { detail: { value: value } }));
    }
    if (key === 'window') {
      document.dispatchEvent(new CustomEvent('flint:window', { detail: { value: value } }));
    }
    if (key === 'poll') {
      applyPoll(value);
      document.dispatchEvent(new CustomEvent('flint:poll', {
        detail: { value: value, seconds: POLL_SECONDS[value] || 0 }
      }));
    }
  }

  function applyPoll(value) {
    var seconds = POLL_SECONDS[value] || 0;
    var alreadyPolling = document.body
      && document.body.getAttribute('data-polling') === 'on'
      && parseInt(document.body.getAttribute('data-poll'), 10) === seconds;
    if (document.body) {
      document.body.setAttribute('data-poll', String(seconds));
      if (seconds > 0) document.body.setAttribute('data-polling', 'on');
      else document.body.removeAttribute('data-polling');
    }
    if (pollTimer) {
      clearInterval(pollTimer);
      pollTimer = null;
    }
    if (seconds > 0 && !alreadyPolling && window.flint && window.flint.refresh) {
      pollTimer = setInterval(window.flint.refresh, seconds * 1000);
    }
  }

  function updateSegments(settings) {
    var buttons = panel.querySelectorAll('button[data-setting]');
    for (var i = 0; i < buttons.length; i++) {
      var key = buttons[i].getAttribute('data-setting');
      var on = buttons[i].getAttribute('data-value') === settings[key];
      buttons[i].classList.toggle('on', on);
      buttons[i].setAttribute('aria-pressed', on ? 'true' : 'false');
    }
  }

  function applyAll(settings) {
    for (var i = 0; i < SETTING_KEYS.length; i++) {
      applySetting(SETTING_KEYS[i], settings[SETTING_KEYS[i]]);
    }
    updateSegments(settings);
  }

  function changeSetting(key, value) {
    if (!current || normalize(value, key) !== value) return;
    current[key] = value;
    saveSettings(current);
    writeURLSettings(current);
    applySetting(key, value);
    updateSegments(current);
    if (key === 'window' && window.flint && window.flint.refresh) {
      window.flint.refresh();
    }
  }

  function openPanel() {
    panel.setAttribute('data-open', 'true');
    panel.setAttribute('aria-hidden', 'false');
    document.documentElement.classList.add('modal-open');
    if (backdrop) backdrop.setAttribute('data-open', 'true');
  }

  function closePanel() {
    panel.setAttribute('data-open', 'false');
    panel.setAttribute('aria-hidden', 'true');
    document.documentElement.classList.remove('modal-open');
    if (backdrop) backdrop.setAttribute('data-open', 'false');
  }

  function togglePanel() {
    if (panel.getAttribute('data-open') === 'true') closePanel();
    else openPanel();
  }

  function copyURL() {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(location.href).catch(function () {});
    }
  }

  function resetSettings() {
    clearStorage();
    clearURLSettings();
    current = loadSettings();
    applyAll(current);
  }

  function initialSettings() {
    var stored = loadSettings();
    var url = readURLSettings();
    var settings = {};
    for (var i = 0; i < SETTING_KEYS.length; i++) {
      var key = SETTING_KEYS[i];
      settings[key] = url[key] || stored[key];
    }
    return settings;
  }

  function init() {
    panel = document.getElementById('settings-panel');
    if (!panel) return;
    backdrop = document.getElementById('settings-backdrop');
    current = initialSettings();
    applyAll(current);
    document.addEventListener('click', function (e) {
      if (!e.target || !e.target.closest) return;
      if (e.target.closest('#gear-btn')) {
        togglePanel();
        return;
      }
      if (e.target.closest('#settings-close')) {
        closePanel();
        return;
      }
      if (e.target.closest('#settings-backdrop')) {
        closePanel();
        return;
      }
      if (e.target.closest('#settings-copy-url')) {
        copyURL();
        return;
      }
      if (e.target.closest('#settings-reset')) {
        resetSettings();
        return;
      }
      var btn = e.target.closest('#settings-panel button[data-setting]');
      if (btn) changeSetting(btn.getAttribute('data-setting'), btn.getAttribute('data-value'));
    });
    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape' && panel.getAttribute('data-open') === 'true') closePanel();
    });
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();

  window.flintSettings = {
    load: loadSettings,
    save: saveSettings,
    normalize: normalize,
    reset: resetSettings,
    pollFromSeconds: pollFromSeconds
  };
})();
