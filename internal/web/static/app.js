// SmartTrash web UI. Built by itsavik: https://github.com/avik-root/SmartTrash
//
// All DOM is built with textContent (see h()), never innerHTML with data:
// file names are attacker-controlled input. Every API call carries the link
// token, which arrives once in the URL fragment, and the sign-in session.
'use strict';

(() => {
  // ------------------------------------------------------------ storage, theme

  const mkStore = (area) => ({
    get(k) { try { return area().getItem(k); } catch { return null; } },
    set(k, v) { try { area().setItem(k, v); } catch { /* storage disabled */ } },
    del(k) { try { area().removeItem(k); } catch { /* storage disabled */ } },
  });
  const store = mkStore(() => localStorage);
  const tabStore = mkStore(() => sessionStorage);

  const THEME_KEY = 'smarttrash-theme';
  function applyTheme(t) {
    if (t === 'light' || t === 'dark') document.documentElement.dataset.theme = t;
    else delete document.documentElement.dataset.theme;
  }
  applyTheme(store.get(THEME_KEY));
  const theme = () => store.get(THEME_KEY) || 'system';
  function setTheme(t) {
    if (t === 'system') store.del(THEME_KEY); else store.set(THEME_KEY, t);
    applyTheme(t);
    if (S.ready) renderTopbar();
    if (S.view === 'settings' && S.refs?.themeSeg) S.refs.themeSeg.redraw();
  }

  // The link token is kept in localStorage, which is scoped to this exact
  // origin (127.0.0.1:<port> of the running server), so it survives reloads
  // and new tabs. Each run uses a new port and token. The sign-in session
  // lives in sessionStorage: it ends with the tab.
  const TOKEN_KEY = 'smarttrash-token';
  const SESSION_KEY = 'smarttrash-session';
  let token = store.get(TOKEN_KEY) || '';
  if (!/^[0-9a-f]{64}$/.test(token)) token = '';
  const m = location.hash.match(/token=([0-9a-f]{64})/);
  if (m) {
    token = m[1];
    store.set(TOKEN_KEY, token);
    history.replaceState(null, '', location.pathname);
  }
  let session = tabStore.get(SESSION_KEY) || '';
  if (!/^[0-9a-f]{64}$/.test(session)) session = '';
  function setSession(v) { session = v; if (v) tabStore.set(SESSION_KEY, v); else tabStore.del(SESSION_KEY); }

  // ------------------------------------------------------------ helpers

  const $ = (sel) => document.querySelector(sel);
  const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const isMac = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
  const PROPS = new Set(['value', 'checked', 'indeterminate', 'selected', 'disabled']);

  const kidsOf = (kids) => kids.flat(Infinity).filter((k) => k != null && k !== false)
    .map((k) => (k instanceof Node ? k : document.createTextNode(String(k))));
  function mount(el, ...kids) { el.replaceChildren(...kidsOf(kids)); return el; }
  function add(el, ...kids) { el.append(...kidsOf(kids)); return el; }

  function h(tag, props, ...kids) {
    const el = document.createElement(tag);
    if (props) {
      for (const [k, v] of Object.entries(props)) {
        if (v == null || v === false) continue;
        if (k === 'class') el.className = v;
        else if (k === 'text') el.textContent = v;
        else if (k === 'style') Object.assign(el.style, v);
        else if (k === 'vars') for (const [n, val] of Object.entries(v)) el.style.setProperty(n, val);
        else if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
        else if (PROPS.has(k)) el[k] = v;
        else el.setAttribute(k, v === true ? '' : String(v));
      }
    }
    add(el, kids);
    return el;
  }

  const NS = 'http://www.w3.org/2000/svg';
  function svg(tag, attrs, ...kids) {
    const el = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs || {})) if (v != null) el.setAttribute(k, String(v));
    for (const kid of kids.flat()) if (kid) el.append(kid);
    return el;
  }

  // The SmartTrash mark, the same geometry as favicon.svg: a bin of three
  // layers with the middle one pulled out. Drawn inline so its colors follow
  // the theme (--logo-a, --logo-b and --logo-ink in app.css).
  let logoCount = 0;
  function logoMark(size) {
    const id = `st-logo-${++logoCount}`;
    const fill = `url(#${id})`;
    const layer = { 'stroke-width': '3.2', 'stroke-linejoin': 'round' };
    return svg('svg', { class: 'st-logo', width: size, height: size, viewBox: '0 0 64 64', 'aria-hidden': 'true', focusable: 'false' },
      svg('defs', {}, svg('linearGradient', { id, x1: 10, y1: 6, x2: 54, y2: 58, gradientUnits: 'userSpaceOnUse' },
        svg('stop', { class: 'a' }), svg('stop', { class: 'b', offset: 1 }))),
      svg('g', { transform: 'translate(0 1.5)' },
        svg('g', { class: 'lid', fill }, svg('g', { transform: 'rotate(-10 12 20)' },
          svg('rect', { x: 25, y: 9, width: 14, height: 6.5, rx: 3 }), svg('rect', { x: 10, y: 14.5, width: 44, height: 6, rx: 3 }))),
        svg('path', { fill, stroke: fill, ...layer, d: 'M15.5 25.5H48.5L47.3 32.2H16.7ZM19.1 47H44.9L43.8 53.8H20.2Z' }),
        svg('g', { class: 'pull' }, svg('path', { class: 'ink', ...layer, transform: 'translate(6 0)', d: 'M17.3 36.2H46.7L45.5 43H18.5Z' }))));
  }

  const ICONS = {
    folder: 'M3 7.5A2.5 2.5 0 0 1 5.5 5H9l2 2h7.5A2.5 2.5 0 0 1 21 9.5v7a2.5 2.5 0 0 1-2.5 2.5h-13A2.5 2.5 0 0 1 3 16.5z',
    layers: 'M12 3 2.5 8 12 13l9.5-5z|M2.5 12.5 12 17.5l9.5-5|M2.5 16.5 12 21.5l9.5-5',
    home: 'M3.5 10.5 12 4l8.5 6.5|M5.5 9v10.5h13V9|M10 19.5v-5h4v5',
    disk: 'M3 14h18|M5.5 14 7.5 6h9l2 8v4.5a1.5 1.5 0 0 1-1.5 1.5H7a1.5 1.5 0 0 1-1.5-1.5z|M16.5 17h.01|M13.5 17h.01',
    search: 'M11 4a7 7 0 1 0 0 14 7 7 0 1 0 0-14z|M20.5 20.5 16 16',
    grid: 'M4 4h7v7H4z|M13 4h7v7h-7z|M4 13h7v7H4z|M13 13h7v7h-7z',
    gauge: 'M4.5 17a8.5 8.5 0 1 1 15 0|M12 13.5l4-4.5|M12 12.2a1.3 1.3 0 1 0 0 2.6 1.3 1.3 0 1 0 0-2.6z',
    clock: 'M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18z|M12 7.5V12l3 2',
    sliders: 'M4 7h9|M17 7h3|M15 5v4|M4 12h3|M11 12h9|M9 10v4|M4 17h11|M19 17h1|M17 15v4',
    trash: 'M4 7h16|M10 7V5.5A1.5 1.5 0 0 1 11.5 4h1A1.5 1.5 0 0 1 14 5.5V7|M6 7l1 12.5A1.5 1.5 0 0 0 8.5 21h7a1.5 1.5 0 0 0 1.5-1.5L18 7|M10 11v6|M14 11v6',
    reveal: 'M14 4h6v6|M20 4l-8.5 8.5|M18 14v4.5a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 4 18.5v-11A1.5 1.5 0 0 1 5.5 6H10',
    info: 'M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18z|M12 11v5|M12 7.8h.01',
    x: 'M6 6l12 12|M18 6 6 18',
    check: 'M5 12.5l4.5 4.5L19 7.5',
    chevron: 'M6 9l6 6 6-6',
    right: 'M9 6l6 6-6 6',
    lock: 'M6 11h12v9.5H6z|M8.5 11V8a3.5 3.5 0 0 1 7 0v3',
    key: 'M8 11a4 4 0 1 0 0 8 4 4 0 1 0 0-8z|M10.8 12.2 19 4|M16 7l2.5 2.5|M14 9l2 2',
    undo: 'M9 14 4 9l5-5|M4 9h10.5a5.5 5.5 0 0 1 0 11H11',
    copy: 'M9 9h11v11H9z|M5 15H4V4h11v1',
    refresh: 'M20 12a8 8 0 1 1-2.34-5.66|M20 4v5h-5',
    plus: 'M12 5v14|M5 12h14',
    ban: 'M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18z|M5.6 5.6l12.8 12.8',
    eye: 'M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z|M12 9.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 1 0 0-5z',
    eyeOff: 'M3 3l18 18|M10.6 6A9.6 9.6 0 0 1 12 5.5C18 5.5 21.5 12 21.5 12a16 16 0 0 1-3 3.8|M6.6 6.6C4 8.4 2.5 12 2.5 12S6 18.5 12 18.5a9 9 0 0 0 4.4-1.1|M9.9 9.9a3 3 0 0 0 4.2 4.2',
    dash: 'M8 12h8',
    menu: 'M4 7h16|M4 12h16|M4 17h16',
    sun: 'M12 8a4 4 0 1 0 0 8 4 4 0 1 0 0-8z|M12 2.5v2|M12 19.5v2|M4.6 4.6 6 6|M18 18l1.4 1.4|M2.5 12h2|M19.5 12h2|M4.6 19.4 6 18|M18 6l1.4-1.4',
    moon: 'M20 14.5A8.5 8.5 0 1 1 9.5 4a7 7 0 0 0 10.5 10.5z',
    monitor: 'M3.5 5h17v11h-17z|M9 20h6|M12 16v4',
    keyboard: 'M2.5 6.5h19v11h-19z|M6 10h.01|M9 10h.01|M12 10h.01|M15 10h.01|M18 10h.01|M7.5 14h9',
    logout: 'M14 4h4.5A1.5 1.5 0 0 1 20 5.5v13a1.5 1.5 0 0 1-1.5 1.5H14|M10 16l-4-4 4-4|M6 12h10',
    download: 'M12 4v11|M7.5 10.5 12 15l4.5-4.5|M4.5 19.5h15',
    select: 'M4 4h6v6H4z|M14 6.5h6|M4 14h6v6H4z|M14 17h6|M5.5 7l1.5 1.5L9.5 5.5',
    zoomOut: 'M11 4a7 7 0 1 0 0 14 7 7 0 1 0 0-14z|M20.5 20.5 16 16|M8 11h6',
    filter: 'M4 5h16l-6 7.5V19l-4-2v-4.5z',
    external: 'M14 4h6v6|M20 4l-9 9|M18 14v5H5V6h5',
    user: 'M12 4a4 4 0 1 0 0 8 4 4 0 1 0 0-8z|M4.5 20a7.5 7.5 0 0 1 15 0',
    sort: 'M8 5v14|M4.5 15.5 8 19l3.5-3.5|M16 19V5|M12.5 8.5 16 5l3.5 3.5',
    activity: 'M3 12h4l3-8 4 16 3-8h4',
    pie: 'M12 3v9h9|M20.5 15.5A9 9 0 1 1 8.5 3.7',
    command: 'M9 6a3 3 0 1 0-3 3h12a3 3 0 1 0-3-3v12a3 3 0 1 0 3-3H6a3 3 0 1 0 3 3z',
  };

  function icon(name) {
    const el = svg('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '1.8', 'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'aria-hidden': 'true' });
    for (const d of (ICONS[name] || '').split('|')) el.append(svg('path', { d }));
    return el;
  }

  function fmtBytes(b) {
    b = Math.max(0, Math.round(b || 0));
    if (b < 1000) return `${b} B`;
    const units = ['KB', 'MB', 'GB', 'TB', 'PB'];
    let v = b, i = -1;
    do { v /= 1000; i++; } while (v >= 1000 && i < units.length - 1);
    return `${v < 100 ? v.toFixed(1) : v.toFixed(0)} ${units[i]}`;
  }
  const fmtCount = (n) => Math.round(n || 0).toLocaleString();
  const fmtPct = (f) => `${(Math.max(0, Math.min(1, f || 0)) * 100).toFixed(f > 0 && f < 0.01 ? 1 : 0)}%`;
  function fmtDur(ms) {
    const s = Math.max(0, Math.floor((ms || 0) / 1000));
    const hh = Math.floor(s / 3600), mm = Math.floor((s % 3600) / 60), ss = s % 60;
    return hh ? `${hh}:${String(mm).padStart(2, '0')}:${String(ss).padStart(2, '0')}` : `${mm}:${String(ss).padStart(2, '0')}`;
  }
  const DAY = 86400000;
  function ago(ms) {
    if (!ms) return '';
    const s = (Date.now() - ms) / 1000;
    if (s < 60) return 'just now';
    const mins = s / 60; if (mins < 60) return `${mins | 0}m ago`;
    const hrs = mins / 60; if (hrs < 24) return `${hrs | 0}h ago`;
    const d = hrs / 24; if (d < 30) return `${d | 0}d ago`;
    if (d < 365) return `${(d / 30) | 0}mo ago`;
    return `${(d / 365) | 0}y ago`;
  }
  const tail = (s, n) => (s && s.length > n ? '…' + s.slice(-n + 1) : s || '');
  const riskVar = (r) => (r === 'view-only' ? 'var(--view)' : `var(--${r})`);
  const riskLabel = (r) => (r === 'view-only' ? 'view only' : r);
  const plural = (n, w) => `${fmtCount(n)} ${w}${n === 1 ? '' : 's'}`;
  const tries = (n) => `${n} ${n === 1 ? 'try' : 'tries'}`;
  const sum = (xs, f = (x) => x.size) => xs.reduce((s, x) => s + f(x), 0);
  const activityOf = (it) => it.last_activity || it.modified || 0;
  const px = (v) => `${Math.round(v)}px`;

  function counter(el, fmt, initial = 0) {
    let cur = initial, from = initial, target = initial, start = 0, raf = 0;
    el.textContent = fmt(cur);
    function step(t) {
      const k = Math.min(1, (t - start) / 500);
      const e = 1 - Math.pow(1 - k, 3);
      cur = from + (target - from) * e;
      el.textContent = fmt(cur);
      raf = k < 1 ? requestAnimationFrame(step) : 0;
    }
    return {
      set(v) {
        target = v;
        if (reduceMotion) { cur = v; el.textContent = fmt(v); return; }
        from = cur; start = performance.now();
        if (!raf) raf = requestAnimationFrame(step);
      },
    };
  }

  // grow sets a bar size on the next frame so the CSS transition runs.
  function grow(el, frac, prop = 'width') {
    const v = `${Math.max(0, Math.min(1, frac || 0)) * 100}%`;
    if (reduceMotion) { el.style[prop] = v; return; }
    requestAnimationFrame(() => requestAnimationFrame(() => { el.style[prop] = v; }));
  }
  const bar = (frac, color, cls = 'bar') => {
    const i = h('i', color ? { style: { background: color } } : null);
    grow(i, frac);
    return h('div', { class: cls }, i);
  };

  function toast(msg, bad = false) {
    const t = h('div', { class: `toast${bad ? ' bad' : ''}` }, icon(bad ? 'info' : 'check'), h('span', { text: msg }));
    $('#toasts').append(t);
    setTimeout(() => { t.classList.add('out'); setTimeout(() => t.remove(), 300); }, bad ? 6000 : 3500);
  }

  async function copyText(text, what = 'Copied') {
    try { await navigator.clipboard.writeText(text); toast(what); } catch { toast('Could not copy to the clipboard', true); }
  }

  function download(name, mime, text) {
    const url = URL.createObjectURL(new Blob([text], { type: mime }));
    const a = h('a', { href: url, download: name, class: 'hidden' });
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 2000);
  }

  async function api(method, path, body) {
    const opts = { method, headers: { 'X-SmartTrash-Token': token } };
    if (session) opts.headers['X-SmartTrash-Session'] = session;
    if (body !== undefined) {
      opts.headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(body);
    }
    let res;
    try {
      res = await fetch(path, opts);
    } catch {
      throw Object.assign(new Error('SmartTrash is not running. Start it again with: smarttrash web'), { kind: 'offline' });
    }
    let data = {};
    try { data = await res.json(); } catch { /* empty */ }
    if (!res.ok) {
      const err = Object.assign(new Error(data.error || res.statusText), { kind: data.kind, status: res.status, data });
      if (data.kind === 'auth') {
        token = '';
        store.del(TOKEN_KEY);
        if (S.ready) showGate('expired');
      } else if (data.kind === 'login') {
        setSession('');
        if (S.ready && !S.cleaning) showLogin(null, 'expired');
      }
      throw err;
    }
    return data;
  }
  const quiet = (e) => e.kind === 'auth' || e.kind === 'login';

  // ------------------------------------------------------------ state

  const S = {
    ready: false,
    info: null,
    auth: null,
    view: 'overview',
    scan: null,
    since: 0,
    items: [],
    byId: new Map(),
    sel: new Set(),
    recent: [],
    q: '',
    risks: new Set(['safe', 'moderate', 'caution', 'view-only']),
    cat: null,
    age: null,
    zoom: null,
    sort: 'size',
    rev: false,
    groupBy: 'project',
    breakdown: 'eco',
    collapsed: new Set(),
    expanded: new Set(),
    detailId: null,
    cursor: null,
    polling: false,
    lastReq: null,
    refs: null,
    cleaning: false,
    rate: [],
  };

  const deletable = () => S.items.filter((i) => !i.view_only);
  function selectedItems() {
    const out = [];
    for (const id of S.sel) {
      const it = S.byId.get(id);
      if (it && !it.view_only) out.push(it);
    }
    return out.sort((a, b) => b.size - a.size);
  }
  const revealLabel = () => (S.info?.os === 'darwin' ? 'Reveal in Finder' : S.info?.os === 'windows' ? 'Show in Explorer' : 'Open folder');
  const rescan = () => (S.lastReq ? startScan(S.lastReq.scope, S.lastReq.path) : go('overview'));

  // ------------------------------------------------------------ shell

  const SECTIONS = [
    ['overview', 'gauge', 'Overview', 'o'],
    ['results', 'grid', 'Results', 'r'],
    ['history', 'clock', 'History', 'h'],
    ['settings', 'sliders', 'Settings', 's'],
  ];
  const sectionOf = (v) => (v === 'scanning' ? 'overview' : v);

  function renderShell() {
    document.body.classList.remove('bare');
    renderSidebar();
    renderTopbar();
  }

  function renderSidebar() {
    const i = S.info;
    if (!i) return;
    const n = deletable().length;
    const cur = sectionOf(S.view);
    const a = S.auth || i.auth || {};
    const p = S.scan?.progress || {};
    mount($('#sidebar'),
      h('div', { class: 'side-brand' },
        logoMark(28),
        h('div', {}, h('div', { class: 'word', text: 'SmartTrash' }), h('div', { class: 'ver', text: `v${i.version}` })),
        h('button', { class: 'btn icon ghost side-close', 'aria-label': 'Close menu', onclick: closeSidebar }, icon('x'))),
      h('nav', { class: 'side-nav', 'aria-label': 'Sections' },
        SECTIONS.map(([v, ic, label, key]) => h('button', {
          'aria-current': cur === v ? 'page' : null,
          title: `${label} (g then ${key})`,
          onclick: () => { closeSidebar(); go(v === 'overview' && S.scan?.running ? 'scanning' : v); },
        }, icon(ic), h('span', { class: 'lbl', text: label }),
        v === 'results' && n ? h('span', { class: 'count', text: fmtCount(n) }) : null))),
      S.scan?.running ? h('button', { class: 'side-scan', onclick: () => { closeSidebar(); go('scanning'); } },
        h('span', { class: 'pulse-dot' }), h('div', {}, h('b', { text: 'Scanning' }), h('span', { id: 'side-scan-n', text: `${fmtBytes(p.found_bytes)} found` }))) : null,
      h('div', { class: 'side-sec' },
        h('div', { class: 'side-h', text: 'This computer' }),
        h('div', { class: `side-fact${i.full ? '' : ' warn'}` }, h('span', { class: 'dot' }), `${i.os_name} · ${i.arch}${i.full ? '' : ' · read-only'}`),
        h('div', { class: `side-fact${i.config.delete_mode === 'permanent' ? ' bad' : ''}` }, h('span', { class: 'dot' }),
          i.config.delete_mode === 'permanent' ? 'Deletes permanently' : `Moves to ${i.trash_name}`),
        h('div', { class: 'side-fact' }, h('span', { class: 'dot' }), i.config.confirm_each ? 'Asks before every item' : 'Asks once per batch')),
      h('div', { class: 'side-foot' },
        h('div', { class: 'account' },
          h('div', { class: 'avatar', 'aria-hidden': 'true', text: (a.user || i.username || '?').slice(0, 1).toUpperCase() }),
          h('div', { class: 'who' }, h('b', { text: a.user || i.username }),
            h('span', { text: a.required ? 'Signed in' : 'Sign-in off (--no-login)' })),
          a.required ? h('button', { class: 'btn icon ghost', title: 'Sign out', 'aria-label': 'Sign out', onclick: signOut }, icon('logout')) : null),
        h('a', { class: 'credit', href: i.site, target: '_blank', rel: 'noopener noreferrer', title: `${i.author} · ${i.site}` },
          devLogo(16), h('span', { text: 'Built by ' }), h('b', { text: i.author }), h('span', { class: 'site', text: '· itsavik.com' }), icon('external'))));
  }

  function renderTopbar() {
    if (!S.info) return;
    const label = SECTIONS.find(([v]) => v === sectionOf(S.view))?.[2] || '';
    const crumbs = [h('span', { class: 'crumb root', text: 'SmartTrash' }), h('span', { class: 'sep' }, icon('right'))];
    if (S.view === 'scanning') {
      crumbs.push(h('button', { class: 'crumb link', onclick: () => go('overview'), text: 'Overview' }), h('span', { class: 'sep' }, icon('right')), h('span', { class: 'crumb', 'aria-current': 'page', text: 'Scanning' }));
    } else if (S.view === 'results' && S.zoom) {
      crumbs.push(h('button', { class: 'crumb link', onclick: zoomOut, text: label }), h('span', { class: 'sep' }, icon('right')), h('span', { class: 'crumb', 'aria-current': 'page', title: S.zoom.label, text: shortLabel(S.zoom.label) }));
    } else {
      crumbs.push(h('span', { class: 'crumb', 'aria-current': 'page', text: label }));
    }
    mount($('#topbar'),
      h('button', { class: 'btn icon ghost menu-btn', 'aria-label': 'Open menu', onclick: openSidebar }, icon('menu')),
      h('nav', { class: 'crumbs', 'aria-label': 'Breadcrumb' }, crumbs),
      h('button', { class: 'search-btn', onclick: openPalette, 'aria-label': 'Open the command palette' },
        icon('search'), h('span', { class: 'ph', text: 'Search or jump to…' }), h('kbd', { text: isMac ? '⌘K' : 'Ctrl K' })),
      themeSwitch(),
      h('button', { class: 'btn icon ghost', title: 'Keyboard shortcuts (?)', 'aria-label': 'Keyboard shortcuts', onclick: showShortcuts }, icon('keyboard')));
  }

  function themeSwitch() {
    const t = theme();
    return h('div', { class: 'theme-sw', role: 'group', 'aria-label': 'Theme' },
      [['system', 'monitor', 'System theme'], ['light', 'sun', 'Light theme'], ['dark', 'moon', 'Dark theme']].map(([v, ic, l]) =>
        h('button', { 'aria-pressed': t === v ? 'true' : 'false', title: l, 'aria-label': l, onclick: () => setTheme(v) }, icon(ic))));
  }

  function openSidebar() { document.body.classList.add('side-open'); setTimeout(() => $('#sidebar button[aria-current]')?.focus(), 50); }
  function closeSidebar() { document.body.classList.remove('side-open'); }

  function go(view) {
    if (view === 'home') view = 'overview';
    if (view === 'results' && !S.scan) view = 'overview';
    S.view = view;
    closeDetails();
    closeMenus();
    hideTooltip();
    renderSidebar();
    renderTopbar();
    const main = $('#view');
    main.classList.remove('view-enter');
    void main.offsetWidth;
    main.classList.add('view-enter');
    ({ overview: renderOverview, scanning: renderScanning, results: renderResults, history: renderHistory, settings: renderSettings })[view]();
    window.scrollTo({ top: 0 });
  }

  // ------------------------------------------------------------ gate and sign-in

  function bareScreen(...kids) {
    S.ready = false;
    closeDetails();
    $('#modal-root').replaceChildren();
    document.body.classList.add('bare');
    document.body.classList.remove('side-open');
    mount($('#view'), h('div', { class: 'bare-wrap' }, kids,
      h('a', { class: 'credit bare-credit', href: 'https://itsavik.com', target: '_blank', rel: 'noopener noreferrer' },
        devLogo(18), h('span', { text: 'SmartTrash · built by ' }), h('b', { text: 'itsavik' }), h('span', { class: 'site', text: '· itsavik.com' }))));
  }
  // The developer's logo, the same file as https://itsavik.com/favicon.svg.
  const devLogo = (size) => h('img', { class: 'dev-logo', src: '/itsavik.svg', alt: '', width: size, height: size, draggable: 'false' });
  const brandMark = () => h('div', { class: 'bare-brand' }, logoMark(40), h('span', { text: 'SmartTrash' }));

  // showGate explains why this tab is not connected and lets the user paste
  // the link from the terminal instead of restarting SmartTrash.
  function showGate(reason = 'missing', detail = '') {
    S.info = null;
    const copy = {
      missing: ['Connect this tab to SmartTrash', 'This tab does not have the private link for the running session yet.'],
      expired: ['This link is from an earlier session', 'Each run of smarttrash web creates a new private link. This tab still has an old one.'],
      wrong: ['That link is not for this session', 'It may be from an earlier run. Copy the newest link from your terminal.'],
      offline: ['SmartTrash is not running here', 'Nothing answered at this address. Start it again with smarttrash web.'],
      error: ['Could not connect to SmartTrash', detail],
    }[reason] || ['Connect this tab to SmartTrash', detail];
    const input = h('input', { type: 'text', placeholder: 'http://127.0.0.1:…/#token=…', spellcheck: 'false', autocomplete: 'off', 'aria-label': 'Paste the link from your terminal' });
    const msg = h('div', { class: 'form-msg', role: 'alert' });
    const connect = () => {
      const v = input.value.trim();
      const full = v.match(/^https?:\/\/(127\.0\.0\.1|localhost):(\d{1,5})\/?#token=([0-9a-f]{64})$/);
      if (full && `${full[1]}:${full[2]}` !== location.host) { location.assign(v); return; }
      const t = v.match(/token=([0-9a-f]{64})/) || v.match(/^([0-9a-f]{64})$/);
      if (!t) { msg.textContent = 'Paste the whole line that starts with http://127.0.0.1 from your terminal.'; return; }
      token = t[1];
      store.set(TOKEN_KEY, token);
      boot(true);
    };
    input.addEventListener('keydown', (e) => { if (e.key === 'Enter') connect(); });
    bareScreen(h('div', { class: 'gate card' }, brandMark(),
      h('h1', { text: copy[0] }),
      h('p', { class: 'dim', text: copy[1] }),
      h('ol', { class: 'gate-steps' },
        h('li', {}, 'In a terminal, run ', h('code', { text: 'smarttrash web' }), ', or find the window where it is already running.'),
        h('li', {}, 'Click the link it prints, or copy it and paste it here.')),
      h('div', { class: 'add-row' }, input, h('button', { class: 'btn primary', onclick: connect }, 'Connect')),
      msg,
      h('p', { class: 'faint small', text: 'The link carries a private key for this session. It stays in this browser and only works while that session runs.' })));
    setTimeout(() => input.focus(), 50);
  }

  async function showLogin(st, reason = '') {
    if (!st) {
      try { st = await api('GET', '/api/auth/status'); } catch (e) { if (!quiet(e)) showGate('error', e.message); return; }
    }
    S.auth = st;
    const user = h('input', { type: 'text', autocomplete: 'username', value: st.user || '', hidden: true, 'aria-hidden': 'true', tabindex: '-1' });
    const pw = h('input', { type: 'password', autocomplete: 'current-password', placeholder: 'Password', 'aria-label': `Password for ${st.user}`, spellcheck: 'false', required: true });
    const eye = h('button', { type: 'button', class: 'btn icon ghost eye', 'aria-label': 'Show password', 'aria-pressed': 'false' }, icon('eye'));
    eye.addEventListener('click', () => {
      const show = pw.type === 'password';
      pw.type = show ? 'text' : 'password';
      eye.setAttribute('aria-pressed', show ? 'true' : 'false');
      eye.setAttribute('aria-label', show ? 'Hide password' : 'Show password');
      mount(eye, icon(show ? 'eyeOff' : 'eye'));
      pw.focus();
    });
    const btn = h('button', { type: 'submit', class: 'btn grad lg wide' }, icon('key'), 'Sign in');
    const msg = h('div', { class: 'form-msg', role: 'alert' });
    let timer = 0;
    const lockFor = (secs) => {
      clearInterval(timer);
      let left = secs;
      const tick = () => {
        if (left <= 0) { clearInterval(timer); btn.disabled = false; msg.textContent = 'You can try again now.'; msg.className = 'form-msg'; return; }
        btn.disabled = true;
        msg.className = 'form-msg bad';
        msg.textContent = `Too many wrong passwords. Try again in ${fmtDur(left * 1000)}.`;
        left--;
      };
      tick();
      timer = setInterval(tick, 1000);
    };
    const form = h('form', { class: 'login-form', novalidate: true },
      user,
      h('label', { class: 'pw-field' }, icon('lock'), pw, eye),
      btn, msg);
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      if (btn.disabled) return;
      if (!pw.value) { msg.className = 'form-msg bad'; msg.textContent = 'Enter your password.'; pw.focus(); return; }
      btn.disabled = true;
      mount(btn, h('span', { class: 'spinner' }), 'Checking…');
      msg.textContent = '';
      try {
        const r = await api('POST', '/api/auth/login', { password: pw.value });
        pw.value = '';
        clearInterval(timer);
        setSession(r.session);
        boot();
        return;
      } catch (err) {
        pw.value = '';
        mount(btn, icon('key'), 'Sign in');
        btn.disabled = false;
        if (err.kind === 'locked') lockFor(err.data.retry_after || 30);
        else {
          msg.className = 'form-msg bad';
          msg.textContent = err.kind === 'password' && err.data.attempts_left != null
            ? `Wrong password. ${tries(err.data.attempts_left)} left before sign-in pauses.`
            : err.message;
        }
        form.classList.remove('shake'); void form.offsetWidth; form.classList.add('shake');
        pw.focus();
      }
    });
    bareScreen(h('div', { class: 'login card' }, brandMark(),
      h('h1', { text: reason === 'expired' ? 'Your session ended' : 'Sign in to continue' }),
      h('p', { class: 'dim' }, reason === 'expired' ? 'Sessions end after 30 minutes without activity. ' : '',
        'Enter the password for ', h('b', { text: st.user }), ' on this computer.'),
      form,
      h('ul', { class: 'login-notes' },
        h('li', {}, icon('check'), h('span', { text: `Checked by ${st.method || 'your operating system'}. Never stored or logged.` })),
        h('li', {}, icon('check'), h('span', { text: 'Only this computer can reach this page (127.0.0.1).' })),
        h('li', {}, icon('check'), h('span', { text: 'Five wrong passwords pause sign-in for 30 seconds.' })))));
    if (st.locked_seconds) lockFor(st.locked_seconds);
    setTimeout(() => pw.focus(), 50);
  }

  async function signOut() {
    try { await api('POST', '/api/auth/logout', {}); } catch { /* ends anyway */ }
    setSession('');
    toast('Signed out');
    showLogin(null);
  }

  // ------------------------------------------------------------ overview

  function scanCard(cls, ic, title, desc, where, actions) {
    return h('div', { class: `card scan-card ${cls}` },
      h('div', { class: 'ic' }, icon(ic)), h('h3', { text: title }), h('p', { text: desc }),
      where ? h('div', { class: 'where', title: where, text: where }) : null, actions);
  }

  function renderOverview() {
    const i = S.info, c = i.config;
    const roots = c.roots || [];
    const pathInput = h('input', { type: 'text', placeholder: i.cwd, 'aria-label': 'Folder to scan', spellcheck: 'false' });
    const scanFolder = () => startScan('project', pathInput.value.trim());
    pathInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') scanFolder(); });

    const disksBody = h('div', { class: 'disks' }, h('div', { class: 'skeleton' }), h('div', { class: 'skeleton' }));
    const cleanedBody = h('div', {}, h('div', { class: 'skeleton tall' }));
    const all = deletable();
    const total = sum(all);

    let reclaim;
    if (S.scan && !S.scan.running && S.items.length) {
      const byRisk = ['safe', 'moderate', 'caution'].map((r) => [r, sum(all.filter((x) => x.risk === r))]);
      reclaim = h('div', {},
        h('div', { class: 'kpi grad-text', text: fmtBytes(total) }),
        h('div', { class: 'dim small', text: `${plural(all.length, 'item')} in ${S.scan.label}` }),
        h('div', { class: 'stack' }, byRisk.filter(([, b]) => b).map(([r, b]) => {
          const seg = h('i', { class: r, title: `${r}: ${fmtBytes(b)}` });
          grow(seg, b / (total || 1));
          return seg;
        })),
        h('div', { class: 'legend' }, byRisk.filter(([, b]) => b).map(([r, b]) => h('span', {}, h('i', { style: { background: riskVar(r) } }), `${r} ${fmtBytes(b)}`))),
        h('div', { class: 'card-actions' },
          h('button', { class: 'btn primary', onclick: () => go('results') }, 'View results'),
          h('button', { class: 'btn ghost', onclick: rescan }, icon('refresh'), 'Rescan')));
    } else if (S.scan?.running) {
      reclaim = h('div', {}, h('div', { class: 'kpi grad-text', text: fmtBytes(S.scan.progress?.found_bytes) }),
        h('div', { class: 'dim small', text: 'found so far' }),
        h('div', { class: 'card-actions' }, h('button', { class: 'btn primary', onclick: () => go('scanning') }, 'Watch the scan')));
    } else {
      reclaim = h('div', {}, h('div', { class: 'kpi muted', text: '—' }),
        h('p', { class: 'dim small', text: 'Run a scan to see how much space you can get back. Scanning only reads.' }),
        h('div', { class: 'card-actions' }, h('button', { class: 'btn primary', onclick: () => startScan(c.default_scope === 'system' ? 'home' : c.default_scope || 'home') }, icon('search'), 'Quick scan')));
    }

    const p = i.protected;
    const tiers = [['Forbidden', p.forbidden, 'var(--caution)', 'never read or deleted'], ['Restricted', p.restricted, 'var(--moderate)', 'only known caches inside'], ['Anchors', p.anchors, 'var(--safe)', 'never deleted themselves']];
    const maxT = Math.max(...tiers.map((t) => t[1]), 1);

    mount($('#view'),
      h('div', { class: 'page-head' },
        h('div', {}, h('h1', { text: 'Overview' }), h('p', { class: 'lead', text: 'See where your space goes, then choose what to look through. Nothing is removed until you confirm each item.' })),
        h('button', { class: 'btn grad', onclick: () => startScan('system') }, icon('disk'), 'Deep scan')),
      h('div', { class: 'grid ov-top' },
        h('div', { class: 'card' }, h('div', { class: 'card-head' }, h('h3', {}, icon('disk'), 'Drives'), h('span', { class: 'faint small', text: 'free space' })), disksBody),
        h('div', { class: 'card' }, h('div', { class: 'card-head' }, h('h3', {}, icon('search'), 'Reclaimable'), S.scan && !S.scan.running ? h('span', { class: 'faint small', text: 'last scan' }) : null), reclaim),
        h('div', { class: 'card' }, h('div', { class: 'card-head' }, h('h3', {}, icon('clock'), 'Cleaned so far'), h('button', { class: 'btn small ghost', onclick: () => go('history') }, 'History')), cleanedBody)),
      h('h2', { class: 'section-h', text: 'Start a scan' }),
      h('div', { class: 'grid cols-4' },
        scanCard('', 'folder', 'This folder', 'Projects inside one folder. Change the path to scan somewhere else.', null,
          [h('div', { class: 'row' }, pathInput), h('button', { class: 'btn primary', onclick: scanFolder }, icon('search'), 'Scan folder')]),
        scanCard('', 'layers', 'Workspace', roots.length ? `The ${plural(roots.length, 'folder')} you picked in settings.` : 'Pick your project folders in Settings first.',
          roots.length ? roots.slice(0, 3).join(', ') + (roots.length > 3 ? ` +${roots.length - 3} more` : '') : null,
          roots.length ? h('button', { class: 'btn primary', onclick: () => startScan('roots') }, icon('search'), 'Scan workspace')
            : h('button', { class: 'btn', onclick: () => go('settings') }, 'Choose folders')),
        scanCard('', 'home', 'Home folder', 'Every project in your home folder, plus developer caches such as npm, pip, Gradle and Xcode.', '~',
          h('button', { class: 'btn primary', onclick: () => startScan('home') }, icon('search'), 'Scan home')),
        scanCard('deep', 'disk', 'Deep scan', 'The entire system: OS and app caches, browser caches, and the folders taking the most space.',
          c.system_scan ? 'Permission granted' : 'Asks for your permission first',
          h('button', { class: 'btn grad', onclick: () => startScan('system') }, icon('search'), 'Start deep scan'))),
      h('div', { class: 'grid cols-3 mt' },
        h('div', { class: 'card' }, h('h3', {}, icon('lock'), 'Protection'),
          h('p', { class: 'dim', text: `${p.forbidden + p.restricted + p.anchors} built-in protected paths for ${i.os_name}${p.user ? `, plus ${p.user} of yours` : ''}.` }),
          h('div', { class: 'tiers' }, tiers.map(([name, n, color, hint]) => h('div', { class: 'tier', title: hint }, h('span', { text: name }), bar(n / maxT, color), h('b', { class: 'num', text: n }))))),
        h('div', { class: 'card' }, h('h3', {}, icon('check'), 'How cleaning works'),
          h('ul', { class: 'promises' }, [
            'You confirm every item before it is removed.',
            'High-risk (caution) items need your password, their typed name and a math check.',
            `Items go to the ${i.trash_name} by default and can be restored from History.`,
            'Each item is re-checked right before removal; anything that changed is skipped.',
          ].map((t) => h('li', {}, icon('check'), h('span', { text: t }))))),
        h('div', { class: 'card' }, h('h3', {}, icon('monitor'), 'This computer'),
          h('dl', { class: 'facts' },
            h('dt', { text: 'System' }), h('dd', { text: `${i.os_name} (${i.arch})` }),
            h('dt', { text: 'Mode' }), h('dd', { text: i.full ? 'Full' : `Read-only: ${i.mode_reason}` }),
            h('dt', { text: 'User' }), h('dd', { text: `${i.username}${i.elevated ? ' (elevated)' : ''}` }),
            i.fda !== null && i.fda !== undefined ? [h('dt', { text: 'Disk access' }), h('dd', { text: i.fda ? 'Full Disk Access granted' : 'Limited (optional)' })] : null,
            h('dt', { text: 'git' }), h('dd', { text: i.git ? 'found' : 'not found' }),
            h('dt', { text: 'Sign-in' }), h('dd', { text: i.auth.required ? i.auth.method : 'off (--no-login)' }),
            h('dt', { text: 'Version' }), h('dd', { class: 'mono', text: `${i.version} · rules ${i.catalog}` })))));
    loadDisks(disksBody);
    loadCleaned(cleanedBody);
  }

  async function loadDisks(el) {
    let r;
    try { r = await api('GET', '/api/disks'); } catch (e) { if (!quiet(e)) mount(el, h('p', { class: 'faint small', text: e.message })); return; }
    if (!r.disks.length) { mount(el, h('p', { class: 'faint small', text: 'No local drives to show.' })); return; }
    mount(el, r.disks.slice(0, 4).map((d) => {
      const used = d.total - d.free, frac = used / (d.total || 1);
      const color = frac > 0.9 ? 'var(--caution)' : frac > 0.75 ? 'var(--moderate)' : 'var(--grad)';
      return h('div', { class: 'disk', title: `${d.mount} · ${d.fs || ''}` },
        h('div', { class: 'disk-top' }, h('b', { text: d.label }), h('span', { class: 'faint mono', text: d.mount })),
        bar(frac, color, 'bar thick'),
        h('div', { class: 'disk-num' }, h('span', {}, h('b', { text: fmtBytes(d.free) }), ' free'), h('span', { class: 'faint', text: `${fmtPct(frac)} of ${fmtBytes(d.total)} used` })));
    }));
  }

  function dayBuckets(sessions, days) {
    const today = new Date(); today.setHours(0, 0, 0, 0);
    const start = today.getTime() - (days - 1) * DAY;
    const out = Array.from({ length: days }, (_, k) => ({ t: start + k * DAY, v: 0, n: 0 }));
    for (const s of sessions) {
      const k = Math.floor((s.started - start) / DAY);
      if (k >= 0 && k < days) { out[k].v += s.bytes; out[k].n++; }
    }
    return out;
  }

  // barChart draws columns sized relative to the largest value.
  function barChart(points, { label = (p) => '', title = (p) => '', cls = '' } = {}) {
    const max = Math.max(...points.map((p) => p.v), 1);
    return h('div', { class: `bars ${cls}`, role: 'img', 'aria-label': 'Bar chart' }, points.map((p, k) => {
      const col = h('i');
      grow(col, p.v ? Math.max(0.04, p.v / max) : 0, 'height');
      if (!reduceMotion) col.style.transitionDelay = `${k * 14}ms`;
      return h('div', { class: `b${p.v ? '' : ' zero'}`, title: title(p) }, h('div', { class: 'col' }, col), h('span', { text: label(p, k) }));
    }));
  }

  async function loadCleaned(el) {
    let r;
    try { r = await api('GET', '/api/history'); } catch (e) { if (!quiet(e)) mount(el, h('p', { class: 'faint small', text: e.message })); return; }
    const ss = r.sessions;
    const bytes = sum(ss, (s) => s.bytes);
    const inTrash = sum(ss, (s) => s.restorable_bytes || 0);
    const pts = dayBuckets(ss, 14);
    mount(el,
      h('div', { class: 'kpi grad-text', text: fmtBytes(bytes) }),
      h('div', { class: 'dim small', text: ss.length ? `${plural(sum(ss, (s) => s.done), 'item')} in ${plural(ss.length, 'session')}${inTrash ? ` · ${fmtBytes(inTrash)} still in the ${r.trash_name}` : ''}` : 'Nothing cleaned yet.' }),
      barChart(pts, {
        cls: 'mini',
        label: (p, k) => (k === 0 || k === pts.length - 1 ? new Date(p.t).toLocaleDateString(undefined, { month: 'short', day: 'numeric' }) : ''),
        title: (p) => `${new Date(p.t).toLocaleDateString(undefined, { dateStyle: 'medium' })}: ${fmtBytes(p.v)}`,
      }));
  }

  // ------------------------------------------------------------ scanning

  async function startScan(scope, path = '') {
    if (S.cleaning) return;
    try {
      await api('POST', '/api/scan', { scope, path });
    } catch (e) {
      if (e.kind === 'consent') return consentModal(() => startScan(scope, path), scope === 'system' ? '' : e.message);
      if (!quiet(e)) toast(e.message, true);
      return;
    }
    S.lastReq = { scope, path };
    S.scan = { id: -1, running: true, label: '', progress: {} };
    S.items = []; S.byId = new Map(); S.sel = new Set(); S.recent = []; S.rate = [];
    S.since = 0; S.cat = null; S.age = null; S.zoom = null; S.q = ''; S.cursor = null; S.collapsed = new Set(); S.expanded = new Set();
    go('scanning');
    poll();
  }

  function ingest(r) {
    if (!S.scan || S.scan.id !== r.id) {
      S.items = []; S.byId = new Map(); S.sel = new Set(); S.recent = []; S.since = 0;
    }
    if (r.since !== S.since) { S.since = 0; S.items = []; S.byId = new Map(); return false; }
    S.scan = { id: r.id, label: r.label, running: r.running, progress: r.progress || {}, summary: r.summary, scope: r.scope, deep: r.deep };
    if (!S.lastReq && r.scope) S.lastReq = { scope: r.scope, path: r.path || '' };
    for (const it of r.items) {
      if (S.byId.has(it.id)) continue;
      S.items.push(it);
      S.byId.set(it.id, it);
      if (it.preselect) S.sel.add(it.id);
      S.recent.unshift(it);
    }
    S.recent = S.recent.slice(0, 6);
    S.since = r.total;
    const p = S.scan.progress;
    const last = S.rate[S.rate.length - 1];
    const now = { t: p.elapsed_ms || 0, n: (p.files || 0) + (p.dirs || 0) };
    if (!last || now.t > last.t) S.rate.push({ ...now, r: last ? ((now.n - last.n) * 1000) / Math.max(1, now.t - last.t) : 0 });
    if (S.rate.length > 90) S.rate.shift();
    return true;
  }

  async function poll() {
    if (S.polling) return;
    S.polling = true;
    let ticks = 0;
    try {
      for (;;) {
        const r = await api('GET', `/api/scan?since=${S.since}`);
        if (!r.active) break;
        if (!ingest(r)) continue;
        if (S.view === 'scanning') updateScanning();
        if (++ticks % 4 === 0) { const n = $('#side-scan-n'); if (n) n.textContent = `${fmtBytes(S.scan.progress.found_bytes)} found`; }
        if (!r.running) {
          const n = deletable().length;
          renderSidebar();
          if (S.view === 'scanning') go('results');
          toast(n ? `Found ${plural(n, 'item')} · ${fmtBytes(sum(deletable()))} you can clean` : 'Scan finished: nothing to clean');
          break;
        }
        await sleep(250);
      }
    } catch (e) {
      if (!quiet(e)) toast(e.message, true);
    }
    S.polling = false;
  }

  function sparkline(points) {
    const max = Math.max(...points, 1);
    const n = points.length;
    const xy = points.map((v, k) => `${n < 2 ? 0 : (k / (n - 1)) * 100},${30 - (v / max) * 27}`);
    return svg('svg', { viewBox: '0 0 100 30', preserveAspectRatio: 'none', class: 'spark', 'aria-hidden': 'true' },
      svg('defs', {}, svg('linearGradient', { id: 'sg', x1: '0', x2: '0', y1: '0', y2: '1' },
        svg('stop', { offset: '0', class: 'sg0' }), svg('stop', { offset: '1', class: 'sg1' }))),
      n > 1 ? svg('polygon', { points: `0,30 ${xy.join(' ')} 100,30`, fill: 'url(#sg)' }) : null,
      n > 1 ? svg('polyline', { points: xy.join(' '), class: 'line', 'vector-effect': 'non-scaling-stroke' }) : null);
  }

  function renderScanning() {
    const big = h('div', { class: 'big-number grad-text' });
    const stat = (label) => { const b = h('b'); return [h('div', { class: 'stat' }, b, h('span', { text: label })), b]; };
    const [dirsEl, dirsB] = stat('folders');
    const [filesEl, filesB] = stat('files');
    const [bytesEl, bytesB] = stat('data read');
    const [foundEl, foundB] = stat('items found');
    const phase = h('span', { class: 'dim' });
    const clock = h('span', { class: 'mono' });
    const current = h('div', { class: 'current' });
    const finds = h('div', { class: 'finds' });
    const spark = h('div', { class: 'spark-wrap' });
    const rate = h('b');
    const ecos = h('div', { class: 'eco-bars' });
    S.refs = {
      phase, clock, current, finds, spark, rate, ecos, shown: new Set(),
      big: counter(big, fmtBytes), dirs: counter(dirsB, fmtCount), files: counter(filesB, fmtCount),
      bytes: counter(bytesB, fmtBytes), found: counter(foundB, fmtCount),
    };
    mount($('#view'), h('div', { class: 'scanning' },
      h('div', { class: 'page-head' },
        h('div', {},
          h('div', { class: 'scan-title' }, h('span', { class: 'pulse-dot' }), h('h1', { id: 'scan-h', text: `Scanning ${S.scan?.label || ''}`.trim() })),
          h('p', { class: 'lead' }, phase, h('span', { class: 'faint', text: ' · ' }), clock, h('span', { class: 'faint', text: ' elapsed' }))),
        h('div', { class: 'stop-wrap' }, h('button', { class: 'btn', onclick: cancelScan }, icon('x'), 'Stop scan'),
          h('span', { class: 'faint small', text: 'Stopping keeps what was found so far.' }))),
      h('div', { class: 'grid scan-top' },
        h('div', { class: 'card hero-num' }, h('div', { class: 'dim small', text: 'Reclaimable so far' }), big, h('div', { class: 'indeterminate' })),
        h('div', { class: 'card' }, h('div', { class: 'card-head' }, h('h3', {}, icon('activity'), 'Throughput'), h('span', { class: 'small dim' }, rate, ' entries/s')), spark)),
      h('div', { class: 'stats' }, dirsEl, filesEl, bytesEl, foundEl),
      current,
      h('div', { class: 'grid cols-2' },
        h('div', { class: 'card' }, h('h3', {}, icon('layers'), 'By ecosystem'), ecos),
        h('div', { class: 'card' }, h('h3', {}, icon('search'), 'Recent finds'), finds))));
    updateScanning();
  }

  function updateScanning() {
    const R = S.refs, p = S.scan?.progress || {};
    if (!R || !R.big) return;
    const hd = $('#scan-h');
    if (hd) hd.textContent = `Scanning ${S.scan?.label || ''}`.trim();
    R.phase.textContent = p.phase ? `${p.phase[0].toUpperCase()}${p.phase.slice(1)}…` : 'Starting…';
    R.clock.textContent = fmtDur(p.elapsed_ms);
    R.big.set(p.found_bytes || 0);
    R.dirs.set(p.dirs || 0); R.files.set(p.files || 0); R.bytes.set(p.bytes || 0); R.found.set(p.found || 0);
    R.current.textContent = tail(p.current, 120);
    const rates = S.rate.map((x) => x.r).slice(1);
    const recent = rates.slice(-4);
    R.rate.textContent = fmtCount(recent.length ? sum(recent, (x) => x) / recent.length : 0);
    mount(R.spark, sparkline(rates));
    const byCat = new Map();
    for (const it of S.items) {
      if (it.view_only) continue;
      const e = byCat.get(it.category) || { name: it.category_name || it.category, v: 0, n: 0 };
      e.v += it.size; e.n++;
      byCat.set(it.category, e);
    }
    const cats = [...byCat.values()].sort((a, b) => b.v - a.v).slice(0, 7);
    const max = Math.max(...cats.map((c) => c.v), 1);
    if (!cats.length) mount(R.ecos, h('p', { class: 'faint small', text: 'Nothing found yet.' }));
    else {
      const rows = R.ecos.querySelectorAll('.eco');
      if (rows.length !== cats.length || [...rows].some((r, k) => r.dataset.name !== cats[k].name)) {
        mount(R.ecos, cats.map((c) => h('div', { class: 'eco', 'data-name': c.name }, h('span', { class: 'n', text: c.name }), h('div', { class: 'bar' }, h('i')), h('b', { class: 'v' }))));
      }
      R.ecos.querySelectorAll('.eco').forEach((row, k) => {
        row.querySelector('i').style.width = `${(cats[k].v / max) * 100}%`;
        row.querySelector('.v').textContent = fmtBytes(cats[k].v);
      });
    }
    for (const it of [...S.recent].reverse()) {
      if (R.shown.has(it.id)) continue;
      R.shown.add(it.id);
      R.finds.prepend(h('div', { class: 'find' },
        h('span', { class: `risk ${it.risk}`, text: riskLabel(it.risk) }),
        h('div', { class: 'grow-1' }, h('b', { text: it.name }), h('div', { class: 'p', text: it.display })),
        h('b', { text: fmtBytes(it.size) })));
      while (R.finds.children.length > 6) R.finds.lastChild.remove();
    }
  }

  async function cancelScan() {
    try { await api('POST', '/api/scan/cancel', {}); } catch (e) { if (!quiet(e)) toast(e.message, true); }
  }

  async function refreshResults() {
    const r = await api('GET', '/api/scan?since=0');
    if (!r.active) return;
    const prev = S.sel;
    S.items = []; S.byId = new Map(); S.sel = new Set();
    for (const it of r.items) {
      S.items.push(it);
      S.byId.set(it.id, it);
      if (prev.has(it.id)) S.sel.add(it.id);
    }
    S.since = r.total;
    S.scan = { id: r.id, label: r.label, running: r.running, progress: r.progress, summary: r.summary, scope: r.scope, deep: r.deep };
  }

  // ------------------------------------------------------------ results: data

  const AGES = [['< 1 week', 7], ['1–4 weeks', 30], ['1–3 months', 90], ['3–6 months', 180], ['6–12 months', 365], ['> 1 year', Infinity]];
  function ageBucket(it) {
    const a = activityOf(it);
    if (!a) return -1;
    const d = (Date.now() - a) / DAY;
    return AGES.findIndex(([, lim]) => d < lim);
  }

  function groupInfo(it) {
    if (it.view_only) return { key: '__large', label: 'High-storage folders (view only)', kind: 'large' };
    if (S.groupBy === 'category') return { key: `cat:${it.category}`, label: it.category_name || it.category, kind: 'category' };
    return { key: it.group, label: it.group_label, kind: it.group_kind };
  }
  const shortLabel = (l) => (l && l.includes('/') ? l.split('/').slice(-2).join('/') : l || '');

  function visibleItems() {
    const q = S.q.trim().toLowerCase();
    return S.items.filter((it) => S.risks.has(it.risk)
      && (!S.cat || (S.cat === '__large' ? it.view_only : (!it.view_only && it.category === S.cat)))
      && (S.age == null || ageBucket(it) === S.age)
      && (!S.zoom || groupInfo(it).key === S.zoom.key)
      && (!q || it.display.toLowerCase().includes(q) || it.name.toLowerCase().includes(q) || (it.category_name || '').toLowerCase().includes(q)));
  }

  function sorter() {
    let f;
    if (S.sort === 'age') f = (a, b) => (activityOf(a) || Infinity) - (activityOf(b) || Infinity);
    else if (S.sort === 'name') f = (a, b) => a.name.localeCompare(b.name);
    else f = (a, b) => b.size - a.size;
    return S.rev ? (a, b) => f(b, a) : f;
  }

  function groupsOf(items) {
    const map = new Map();
    for (const it of items) {
      const gi = groupInfo(it);
      let g = map.get(gi.key);
      if (!g) { g = { ...gi, items: [], total: 0, activity: 0, stale: true }; map.set(gi.key, g); }
      g.items.push(it);
      g.total += it.size;
      g.activity = Math.max(g.activity, it.last_activity || 0);
      if (gi.kind === 'project' && !it.stale) g.stale = false;
    }
    const cmp = sorter();
    const groups = [...map.values()];
    groups.forEach((g) => g.items.sort(cmp));
    let gcmp = S.sort === 'age' ? (a, b) => (a.activity || Infinity) - (b.activity || Infinity)
      : S.sort === 'name' ? (a, b) => a.label.localeCompare(b.label) : (a, b) => b.total - a.total;
    if (S.rev) { const f = gcmp; gcmp = (a, b) => f(b, a); }
    groups.sort((a, b) => (a.kind === 'large') - (b.kind === 'large') || gcmp(a, b));
    return groups;
  }

  // ------------------------------------------------------------ results: view

  function renderResults() {
    if (!S.items.length) {
      mount($('#view'), h('div', { class: 'empty big' },
        h('div', { class: 'empty-ic' }, icon('check')),
        h('h2', { text: S.scan?.summary?.cancelled ? 'The scan was stopped before anything was found' : 'Nothing to clean here' }),
        h('p', { text: S.scan ? `${S.scan.label} is already tidy.` : 'Run a scan to see what can be cleaned.' }),
        h('div', { class: 'row-c' },
          S.lastReq ? h('button', { class: 'btn', onclick: rescan }, icon('refresh'), 'Scan again') : null,
          h('button', { class: 'btn primary', onclick: () => go('overview') }, 'Choose another scan'))));
      return;
    }
    const all = deletable();
    const total = sum(all);
    const viewOnly = sum(S.items.filter((i) => i.view_only));
    const selCount = h('b'), selBytes = h('b');
    const reviewBtn = h('button', { class: 'btn grad lg', onclick: openReview, title: 'Review and clean (c)' }, icon('trash'), 'Review & clean');
    const hiddenNote = h('div', { class: 'faint small' });
    const sm = S.scan.summary || {};

    const search = h('input', { type: 'search', id: 'res-search', placeholder: 'Filter by name, path or ecosystem', value: S.q, 'aria-label': 'Filter results' });
    search.addEventListener('input', () => { S.q = search.value; renderBody(); });

    const groupSeg = h('div', { class: 'seg', role: 'group', 'aria-label': 'Group by' },
      ['project', 'category'].map((g) => h('button', {
        'aria-pressed': S.groupBy === g ? 'true' : 'false',
        onclick: () => { S.groupBy = g; S.zoom = null; renderTopbar(); renderResults(); },
      }, g === 'project' ? 'By project' : 'By ecosystem')));

    const tm = h('div', { class: 'treemap', role: 'img', 'aria-label': 'Treemap of reclaimable space' });
    const tmCrumbs = h('div', { class: 'tm-crumbs' });
    const breakdown = h('div', { class: 'breakdown' });
    const tabs = h('div', { class: 'tabs', role: 'tablist', 'aria-label': 'Breakdown' });
    const pills = h('div', { class: 'pills' });
    const active = h('div', { class: 'active-filters' });
    const list = h('div', { class: 'list', role: 'grid', 'aria-label': 'Items' });

    S.refs = {
      selCount: counter(selCount, fmtCount), selBytes: counter(selBytes, fmtBytes), reviewBtn, hiddenNote, tm, tmCrumbs, breakdown, tabs, pills, active, list,
      rowBoxes: new Map(), rowEls: new Map(), order: [], groupBoxes: [], tiles: new Map(), headBox: null,
    };

    mount($('#view'),
      h('div', { class: 'summary-bar' },
        h('div', { class: 'sb-total' },
          h('div', { class: 'dim small', text: S.scan.label + (sm.cancelled ? ' · stopped early' : '') }),
          h('div', { class: 'total grad-text', text: fmtBytes(total) }),
          h('div', { class: 'dim small' }, `${plural(all.length, 'item')} you can clean`,
            viewOnly ? h('span', { class: 'tag ml', text: `+${fmtBytes(viewOnly)} view only` }) : null)),
        h('div', { class: 'sb-tools' },
          menuButton('select', 'Select', [
            ['Safe items only', 'A', () => selectOnly((i) => i.risk === 'safe')],
            ['Untouched for 90+ days', '', () => selectOnly((i) => i.risk !== 'caution' && activityOf(i) && Date.now() - activityOf(i) > 90 * DAY)],
            ['10 largest', '', () => { const top = visibleItems().filter((i) => !i.view_only && i.risk !== 'caution').sort((a, b) => b.size - a.size).slice(0, 10); S.sel = new Set(top.map((i) => i.id)); syncSelection(); }],
            null,
            ['All shown', 'a', () => selectWhere(() => true)],
            ['Invert', 'i', invertSelection],
            ['None', 'n', () => { S.sel.clear(); syncSelection(); }],
          ]),
          menuButton('download', 'Export', [
            ['CSV (shown items)', '', exportCSV],
            ['JSON (shown items)', '', exportJSON],
            ['Copy paths', '', () => copyText(visibleItems().map((i) => i.path).join('\n'), `Copied ${plural(visibleItems().length, 'path')}`)],
          ]),
          h('button', { class: 'btn small ghost', title: 'Scan the same place again (r)', onclick: rescan }, icon('refresh'), 'Rescan')),
        h('div', { class: 'sel' }, h('div', { class: 'dim small' }, selCount, ' selected'), selBytes, hiddenNote),
        reviewBtn),
      sm.root_errors?.length ? h('div', { class: 'note warn mb', text: sm.root_errors.join(' · ') }) : null,
      h('div', { class: 'viz' },
        h('div', { class: 'card' },
          h('div', { class: 'viz-head' }, tmCrumbs,
            h('div', { class: 'legend' },
              [['safe', 'safe'], ['moderate', 'moderate'], ['caution', 'caution'], ['view-only', 'view only']].map(([r, l]) => h('span', {}, h('i', { class: `sw ${r}` }), l)))),
          tm,
          h('div', { class: 'faint small mt-s', text: 'Click a tile to select it, double-click for details. Click a group name to zoom in; z zooms out.' })),
        h('div', { class: 'card' }, tabs, breakdown)),
      h('div', { class: 'toolbar' }, h('label', { class: 'search-field' }, icon('search'), search, h('kbd', { text: '/' })), pills, groupSeg),
      active,
      list);
    renderBody();
    observeTreemap(tm);
  }

  function menuButton(ic, label, entries) {
    const btn = h('button', { class: 'btn small', 'aria-haspopup': 'menu', 'aria-expanded': 'false' }, icon(ic), label, icon('chevron'));
    const menu = h('div', { class: 'menu', role: 'menu' }, entries.map((e) => (e
      ? h('button', { role: 'menuitem', onclick: () => { closeMenus(); e[2](); } }, h('span', { text: e[0] }), e[1] ? h('kbd', { text: e[1] }) : null)
      : h('div', { class: 'menu-sep', role: 'separator' }))));
    btn.addEventListener('click', (ev) => {
      ev.stopPropagation();
      const open = menu.classList.contains('open');
      closeMenus();
      if (!open) { menu.classList.add('open'); btn.setAttribute('aria-expanded', 'true'); menu.querySelector('button')?.focus(); }
    });
    menu.addEventListener('keydown', (ev) => {
      const items = [...menu.querySelectorAll('button')];
      const k = items.indexOf(document.activeElement);
      if (ev.key === 'ArrowDown') { ev.preventDefault(); items[(k + 1) % items.length].focus(); }
      if (ev.key === 'ArrowUp') { ev.preventDefault(); items[(k - 1 + items.length) % items.length].focus(); }
      if (ev.key === 'Escape') { ev.preventDefault(); ev.stopPropagation(); closeMenus(); btn.focus(); }
    });
    return h('div', { class: 'menu-wrap' }, btn, menu);
  }
  function closeMenus() {
    let any = false;
    document.querySelectorAll('.menu.open').forEach((m) => { any = true; m.classList.remove('open'); m.previousElementSibling?.setAttribute('aria-expanded', 'false'); });
    return any;
  }
  document.addEventListener('click', (e) => { if (!e.target.closest('.menu-wrap')) closeMenus(); });

  function selectWhere(pred) {
    for (const it of visibleItems()) if (!it.view_only && pred(it)) S.sel.add(it.id);
    syncSelection();
  }
  function selectOnly(pred) {
    S.sel = new Set(visibleItems().filter((it) => !it.view_only && pred(it)).map((it) => it.id));
    syncSelection();
    toast(S.sel.size ? `Selected ${plural(S.sel.size, 'item')}` : 'Nothing shown matches');
  }
  function invertSelection() {
    for (const it of visibleItems()) {
      if (it.view_only) continue;
      if (S.sel.has(it.id)) S.sel.delete(it.id); else S.sel.add(it.id);
    }
    syncSelection();
  }

  function renderBody() {
    const items = visibleItems();
    renderList(items);
    renderTreemap(S.refs.tm, items);
    renderBreakdown();
    renderPills();
    renderActive();
    renderTmCrumbs();
    syncSelection();
  }

  function renderTmCrumbs() {
    const R = S.refs;
    mount(R.tmCrumbs,
      S.zoom ? h('button', { class: 'btn icon ghost small', title: 'Zoom out (z)', 'aria-label': 'Zoom out', onclick: zoomOut }, icon('zoomOut')) : null,
      h('button', { class: `tmc${S.zoom ? ' link' : ''}`, onclick: zoomOut, disabled: !S.zoom, text: 'Where the space is' }),
      S.zoom ? [h('span', { class: 'sep' }, icon('right')), h('b', { class: 'tmc', title: S.zoom.label, text: shortLabel(S.zoom.label) })] : null);
  }
  function zoomIn(g) { S.zoom = { key: g.key, label: g.label }; renderTopbar(); renderBody(); }
  function zoomOut() { if (!S.zoom) return; S.zoom = null; renderTopbar(); renderBody(); }

  function renderPills() {
    const counts = {};
    for (const it of S.items) counts[it.risk] = (counts[it.risk] || 0) + 1;
    mount(S.refs.pills, [['safe', 'Safe'], ['moderate', 'Moderate'], ['caution', 'Caution'], ['view-only', 'View only']].filter(([r]) => counts[r]).map(([r, label]) => h('button', {
      class: 'pill', 'aria-pressed': S.risks.has(r) ? 'true' : 'false', title: S.risks.has(r) ? `Hide ${label.toLowerCase()} items` : `Show ${label.toLowerCase()} items`,
      onclick: () => { if (S.risks.has(r)) S.risks.delete(r); else S.risks.add(r); renderBody(); },
    }, h('i', { class: `sw ${r}` }), label, h('span', { class: 'n', text: fmtCount(counts[r]) }))));
  }

  function renderActive() {
    const chips = [];
    const chip = (label, clear) => chips.push(h('button', { class: 'chip-x', onclick: clear, title: 'Remove this filter' }, h('span', { text: label }), icon('x')));
    if (S.zoom) chip(`In ${shortLabel(S.zoom.label)}`, zoomOut);
    if (S.cat) chip(S.cat === '__large' ? 'High-storage' : (S.items.find((i) => i.category === S.cat)?.category_name || S.cat), () => { S.cat = null; renderBody(); });
    if (S.age != null) chip(`Last touched ${AGES[S.age][0]}${S.age === 0 ? '' : ' ago'}`, () => { S.age = null; renderBody(); });
    if (S.q.trim()) chip(`“${S.q.trim()}”`, () => { S.q = ''; const s = $('#res-search'); if (s) s.value = ''; renderBody(); });
    if (S.risks.size < 4) chip('Some risks hidden', () => { S.risks = new Set(['safe', 'moderate', 'caution', 'view-only']); renderBody(); });
    if (chips.length > 1) chips.push(h('button', { class: 'btn small ghost', onclick: clearFilters }, 'Clear all'));
    mount(S.refs.active, chips.length ? [h('span', { class: 'faint small', text: `${plural(visibleItems().length, 'item')} shown` }), chips] : null);
  }
  function clearFilters() {
    S.zoom = null; S.cat = null; S.age = null; S.q = '';
    S.risks = new Set(['safe', 'moderate', 'caution', 'view-only']);
    const s = $('#res-search'); if (s) s.value = '';
    renderTopbar(); renderBody();
  }

  function renderBreakdown() {
    const R = S.refs;
    mount(R.tabs, [['eco', 'layers', 'Ecosystems'], ['age', 'activity', 'Activity'], ['risk', 'pie', 'Risk']].map(([k, ic, l]) => h('button', {
      role: 'tab', 'aria-selected': S.breakdown === k ? 'true' : 'false', onclick: () => { S.breakdown = k; renderBreakdown(); },
    }, icon(ic), l)));
    if (S.breakdown === 'age') return renderAges();
    if (S.breakdown === 'risk') return renderRisk();
    renderCats();
  }

  function renderCats() {
    const byCat = new Map();
    for (const it of S.items) {
      const key = it.view_only ? '__large' : it.category;
      const name = it.view_only ? 'High-storage (view only)' : (it.category_name || it.category);
      const e = byCat.get(key) || { key, name, size: 0, n: 0 };
      e.size += it.size; e.n++;
      byCat.set(key, e);
    }
    const entries = [...byCat.values()].sort((a, b) => (a.key === '__large') - (b.key === '__large') || b.size - a.size);
    const max = Math.max(...entries.filter((e) => e.key !== '__large').map((e) => e.size), 1);
    mount(S.refs.breakdown, h('div', { class: 'cats' }, entries.slice(0, 14).map((e) => h('button', {
      class: 'cat', 'aria-pressed': S.cat === e.key ? 'true' : 'false', title: S.cat === e.key ? 'Show all' : `Show only ${e.name}`,
      onclick: () => { S.cat = S.cat === e.key ? null : e.key; renderBody(); },
    }, h('span', { class: 'n', text: e.name }), h('span', { class: 'v', text: `${fmtBytes(e.size)} · ${e.n}` }),
    bar(Math.min(1, e.size / max), e.key === '__large' ? 'var(--view)' : null)))));
  }

  function renderAges() {
    const pts = AGES.map(([label]) => ({ label, v: 0, n: 0 }));
    let unknown = 0;
    for (const it of S.items) {
      if (it.view_only) continue;
      const b = ageBucket(it);
      if (b < 0) { unknown += it.size; continue; }
      pts[b].v += it.size; pts[b].n++;
    }
    const max = Math.max(...pts.map((p) => p.v), 1);
    mount(S.refs.breakdown,
      h('p', { class: 'faint small', text: 'Space by when the project was last touched. Click a bar to filter.' }),
      h('div', { class: 'bars hist' }, pts.map((p, k) => {
        const col = h('i');
        grow(col, p.v ? Math.max(0.03, p.v / max) : 0, 'height');
        return h('button', {
          class: `b${S.age === k ? ' on' : ''}${p.v ? '' : ' zero'}`, title: `${p.label}: ${fmtBytes(p.v)} in ${plural(p.n, 'item')}`,
          'aria-pressed': S.age === k ? 'true' : 'false', disabled: !p.v,
          onclick: () => { S.age = S.age === k ? null : k; renderBody(); },
        }, h('em', { text: p.v ? fmtBytes(p.v) : '' }), h('div', { class: 'col' }, col), h('span', { text: p.label }));
      })),
      unknown ? h('p', { class: 'faint small', text: `${fmtBytes(unknown)} has no activity date (global caches).` }) : null);
  }

  function renderRisk() {
    const rs = ['safe', 'moderate', 'caution', 'view-only'];
    const vals = rs.map((r) => sum(S.items.filter((i) => i.risk === r)));
    const tot = sum(vals, (v) => v) || 1;
    let off = 25;
    const ring = svg('svg', { viewBox: '0 0 42 42', class: 'donut', role: 'img', 'aria-label': 'Space by risk' },
      svg('circle', { cx: 21, cy: 21, r: 15.915, class: 'track' }),
      rs.map((r, k) => {
        if (!vals[k]) return null;
        const pct = (vals[k] / tot) * 100;
        const c = svg('circle', { cx: 21, cy: 21, r: 15.915, 'stroke-dasharray': `${pct} ${100 - pct}`, 'stroke-dashoffset': off, class: `arc ${r}` });
        off -= pct;
        c.append(svg('title', {}, document.createTextNode(`${riskLabel(r)}: ${fmtBytes(vals[k])}`)));
        return c;
      }));
    const centre = h('div', { class: 'donut-c' }, h('b', { text: fmtBytes(tot) }), h('span', { class: 'faint small', text: 'total' }));
    mount(S.refs.breakdown, h('div', { class: 'donut-wrap' }, h('div', { class: 'donut-box' }, ring, centre),
      h('div', { class: 'donut-legend' }, rs.map((r, k) => (vals[k] ? h('button', {
        class: 'dl', title: S.risks.size === 1 && S.risks.has(r) ? 'Show all risks' : `Show only ${riskLabel(r)}`,
        'aria-pressed': S.risks.size === 1 && S.risks.has(r) ? 'true' : 'false',
        onclick: () => { S.risks = S.risks.size === 1 && S.risks.has(r) ? new Set(rs) : new Set([r]); renderBody(); },
      }, h('i', { class: `sw ${r}` }), h('span', { text: riskLabel(r) }), h('b', { text: fmtBytes(vals[k]) }), h('em', { text: fmtPct(vals[k] / tot) })) : null)))));
  }

  const ROW_LIMIT = 60;

  function listHead() {
    const R = S.refs;
    const box = h('input', { type: 'checkbox', 'aria-label': 'Select everything shown' });
    box.addEventListener('change', () => {
      const ids = visibleItems().filter((i) => !i.view_only).map((i) => i.id);
      const on = !ids.every((id) => S.sel.has(id));
      for (const id of ids) on ? S.sel.add(id) : S.sel.delete(id);
      syncSelection();
    });
    R.headBox = box;
    const col = (key, label, cls = '') => h('button', {
      class: `th ${cls}${S.sort === key ? ' on' : ''}`, 'aria-sort': S.sort === key ? ((key === 'size') !== S.rev ? 'descending' : 'ascending') : null,
      title: `Sort by ${label.toLowerCase()} (s)`,
      onclick: () => { if (S.sort === key) S.rev = !S.rev; else { S.sort = key; S.rev = false; } renderBody(); },
    }, label, S.sort === key ? h('span', { class: `arrow${S.rev ? ' up' : ''}` }, icon('chevron')) : null);
    return h('div', { class: 'grow head', role: 'row' }, h('span', {}), box, col('name', 'Name'), h('span', { class: 'cat-col th-l', text: 'Ecosystem' }), h('span', { class: 'th-l', text: 'Risk' }),
      h('span', { class: 'meter-col' }), col('size', 'Size', 'r'), col('age', 'Activity', 'r'), h('span', {}));
  }

  function renderList(items) {
    const R = S.refs;
    R.rowBoxes = new Map();
    R.rowEls = new Map();
    R.order = [];
    R.groupBoxes = [];
    if (!items.length) {
      mount(R.list, h('div', { class: 'empty' }, h('p', { text: 'No items match these filters.' }), h('button', { class: 'btn small', onclick: clearFilters }, 'Clear filters')));
      return;
    }
    const groups = groupsOf(items);
    const maxGroup = Math.max(...groups.filter((g) => g.kind !== 'large').map((g) => g.total), 1);
    const maxItem = Math.max(...items.filter((i) => !i.view_only).map((i) => i.size), 1);
    const frag = document.createDocumentFragment();
    frag.append(listHead());
    for (const g of groups) {
      const open = !S.collapsed.has(g.key);
      const selectable = g.items.filter((i) => !i.view_only).map((i) => i.id);
      const box = h('input', { type: 'checkbox', 'aria-label': `Select all in ${g.label}`, disabled: selectable.length === 0 });
      box.addEventListener('change', () => {
        const on = !selectable.every((id) => S.sel.has(id));
        for (const id of selectable) on ? S.sel.add(id) : S.sel.delete(id);
        syncSelection();
      });
      R.groupBoxes.push({ box, ids: selectable });
      frag.append(h('div', { class: 'grow group', role: 'row' },
        h('button', {
          class: 'chev', 'aria-expanded': open ? 'true' : 'false', 'aria-label': open ? `Collapse ${g.label}` : `Expand ${g.label}`,
          onclick: () => { open ? S.collapsed.add(g.key) : S.collapsed.delete(g.key); renderBody(); },
        }, icon('chevron')),
        box,
        h('div', { class: 'group-label' },
          h('span', { class: `t${g.kind === 'project' ? ' path' : ''}`, title: g.label, text: g.label }),
          h('span', { class: 'tag', text: fmtCount(g.items.length) }),
          g.kind === 'project' && !g.stale ? h('span', { class: 'tag active', title: 'Moderate items here are not pre-selected', text: `active ${ago(g.activity)}` }) : null,
          !S.zoom && groups.length > 1 ? h('button', { class: 'btn icon ghost zoom-btn', title: 'Zoom the treemap into this group', 'aria-label': `Zoom into ${g.label}`, onclick: () => zoomIn(g) }, icon('search')) : null),
        h('span', { class: 'cat-col' }),
        h('span', {}),
        h('span', { class: 'meter-col' }, bar(g.kind === 'large' ? 0 : g.total / maxGroup, g.kind === 'large' ? 'var(--view)' : 'var(--grad)', 'meter')),
        h('span', { class: 'size', text: fmtBytes(g.total) }),
        h('span', { class: 'age', text: g.kind === 'project' ? ago(g.activity) : '' }),
        h('span', {})));
      if (!open) continue;
      const limit = S.expanded.has(g.key) ? Infinity : ROW_LIMIT;
      g.items.slice(0, limit).forEach((it) => frag.append(itemRow(it, g, maxItem)));
      if (g.items.length > limit) {
        frag.append(h('div', { class: 'show-more' }, h('button', {
          class: 'btn small ghost', onclick: () => { S.expanded.add(g.key); renderBody(); },
        }, `Show ${fmtCount(g.items.length - limit)} more`)));
      }
    }
    mount(R.list, frag);
    if (S.cursor != null && !R.rowEls.has(S.cursor)) S.cursor = null;
  }

  function itemRow(it, g, maxItem) {
    const R = S.refs;
    const box = h('input', { type: 'checkbox', 'aria-label': `Select ${it.name}`, disabled: it.view_only, title: it.view_only ? 'View only: SmartTrash never deletes this' : null });
    box.addEventListener('change', () => { box.checked ? S.sel.add(it.id) : S.sel.delete(it.id); syncSelection(); });
    R.rowBoxes.set(it.id, box);
    R.order.push(it.id);
    const showPath = g.kind !== 'project';
    const label = it.members ? `${it.name} (${fmtCount(it.members)} files)` : it.name;
    const row = h('div', { class: `grow item${S.detailId === it.id ? ' focus' : ''}${S.cursor === it.id ? ' cursor' : ''}`, 'data-id': it.id, role: 'row' },
      h('span', {}),
      box,
      h('div', { class: 'name', title: it.display },
        h('button', { class: 'linkish', onclick: () => { S.cursor = it.id; openDetails(it.id); }, text: label }),
        showPath ? h('span', { class: 'sub', text: it.display }) : null),
      h('span', { class: 'cat-col faint ell small', text: it.category_name || '' }),
      h('span', {}, h('span', { class: `risk ${it.risk}`, text: riskLabel(it.risk) })),
      h('span', { class: 'meter-col' }, bar(it.view_only ? 0 : it.size / maxItem, riskVar(it.risk), 'meter')),
      h('span', { class: 'size', text: fmtBytes(it.size) }),
      h('span', { class: 'age', text: ago(activityOf(it)) }),
      h('span', { class: 'acts' },
        h('button', { class: 'btn icon ghost', title: 'Details (enter)', 'aria-label': `Details for ${it.name}`, onclick: () => openDetails(it.id) }, icon('info')),
        h('button', { class: 'btn icon ghost', title: `${revealLabel()} (o)`, 'aria-label': revealLabel(), onclick: () => reveal(it.id) }, icon('reveal'))));
    R.rowEls.set(it.id, row);
    return row;
  }

  function syncSelection() {
    const R = S.refs;
    if (!R || !R.rowBoxes) return;
    for (const [id, box] of R.rowBoxes) box.checked = S.sel.has(id);
    for (const { box, ids } of R.groupBoxes) {
      const n = ids.filter((id) => S.sel.has(id)).length;
      box.checked = ids.length > 0 && n === ids.length;
      box.indeterminate = n > 0 && n < ids.length;
    }
    for (const [id, el] of R.tiles) el.classList.toggle('sel', S.sel.has(id));
    const visible = visibleItems();
    if (R.headBox) {
      const ids = visible.filter((i) => !i.view_only).map((i) => i.id);
      const n = ids.filter((id) => S.sel.has(id)).length;
      R.headBox.checked = ids.length > 0 && n === ids.length;
      R.headBox.indeterminate = n > 0 && n < ids.length;
      R.headBox.disabled = ids.length === 0;
    }
    const sel = selectedItems();
    R.selCount.set(sel.length);
    R.selBytes.set(sum(sel));
    R.reviewBtn.disabled = sel.length === 0 || !S.info.full;
    R.reviewBtn.title = !S.info.full ? `Cleaning is disabled: ${S.info.mode_reason}` : 'Review and clean (c)';
    const vis = new Set(visible.map((i) => i.id));
    const hidden = sel.filter((i) => !vis.has(i.id)).length;
    R.hiddenNote.textContent = hidden ? `${hidden} hidden by filters` : '';
    if (S.detailId != null) renderDrawer();
  }

  function moveCursor(d) {
    const R = S.refs;
    if (!R?.order?.length) return;
    let k = R.order.indexOf(S.cursor);
    k = k < 0 ? (d > 0 ? 0 : R.order.length - 1) : Math.max(0, Math.min(R.order.length - 1, k + d));
    setCursor(R.order[k]);
  }
  function setCursor(id) {
    const R = S.refs;
    R.rowEls.get(S.cursor)?.classList.remove('cursor');
    S.cursor = id;
    const row = R.rowEls.get(id);
    if (row) {
      row.classList.add('cursor');
      row.scrollIntoView({ block: 'nearest', behavior: reduceMotion ? 'auto' : 'smooth' });
    }
    if (S.detailId != null) openDetails(id);
  }

  // ------------------------------------------------------------ export

  function csvCell(v) {
    if (typeof v === 'number') return String(v);
    let s = v == null ? '' : String(v);
    if (/^[=+\-@\t\r]/.test(s)) s = `'${s}`; // never let a file name become a formula
    return `"${s.replace(/"/g, '""')}"`;
  }
  const stamp = () => new Date().toISOString().slice(0, 16).replace(/[-:T]/g, '');
  const exportRows = () => visibleItems().map((it) => ({
    path: it.path, name: it.name, ecosystem: it.category_name || it.category, risk: it.risk, size_bytes: it.size,
    size: fmtBytes(it.size), files: it.members || it.files, last_activity: activityOf(it) ? new Date(activityOf(it)).toISOString() : '',
    rule: it.rule_id, project: it.group_kind === 'project' ? it.group_label : '',
  }));
  function exportCSV() {
    const rows = exportRows();
    if (!rows.length) return toast('Nothing to export', true);
    const cols = Object.keys(rows[0]);
    const text = [cols.join(','), ...rows.map((r) => cols.map((c) => csvCell(r[c])).join(','))].join('\r\n');
    download(`smarttrash-${stamp()}.csv`, 'text/csv;charset=utf-8', `\ufeff${text}\r\n`);
    toast(`Exported ${plural(rows.length, 'item')} as CSV`);
  }
  function exportJSON() {
    const rows = exportRows();
    if (!rows.length) return toast('Nothing to export', true);
    const doc = { tool: 'SmartTrash', version: S.info.version, exported_at: new Date().toISOString(), scan: S.scan.label, items: rows };
    download(`smarttrash-${stamp()}.json`, 'application/json', JSON.stringify(doc, null, 2));
    toast(`Exported ${plural(rows.length, 'item')} as JSON`);
  }

  // ------------------------------------------------------------ treemap

  function squarify(nodes, x, y, w, hgt) {
    const out = [];
    const total = nodes.reduce((s, n) => s + n.value, 0);
    if (total <= 0 || w <= 0 || hgt <= 0) return out;
    const scale = (w * hgt) / total;
    const areas = nodes.map((n) => n.value * scale);
    const worst = (row, side) => {
      let s = 0, max = 0, min = Infinity;
      for (const a of row) { s += a; if (a > max) max = a; if (a < min) min = a; }
      return Math.max((side * side * max) / (s * s), (s * s) / (side * side * min));
    };
    let row = [], i = 0;
    const lay = () => {
      const s = row.reduce((t, j) => t + areas[j], 0);
      if (w >= hgt) {
        const cw = s / hgt; let cy = y;
        for (const j of row) { const ch = areas[j] / cw; out.push({ n: nodes[j], x, y: cy, w: cw, h: ch }); cy += ch; }
        x += cw; w -= cw;
      } else {
        const rh = s / w; let cx = x;
        for (const j of row) { const cw = areas[j] / rh; out.push({ n: nodes[j], x: cx, y, w: cw, h: rh }); cx += cw; }
        y += rh; hgt -= rh;
      }
      row = [];
    };
    while (i < nodes.length) {
      const side = Math.min(w, hgt);
      const cur = row.map((j) => areas[j]);
      if (!row.length || worst([...cur, areas[i]], side) <= worst(cur, side)) { row.push(i); i++; } else lay();
    }
    if (row.length) lay();
    return out;
  }

  function drawTiles(parent, items, x, y, w, hgt, total, state) {
    const R = S.refs;
    const area = w * hgt;
    const sorted = [...items].sort((a, b) => b.size - a.size);
    const big = [], small = [];
    for (const it of sorted) ((it.size / total) * area >= 220 ? big : small).push(it);
    const nodes = big.map((it) => ({ value: it.size, it }));
    if (small.length) nodes.push({ value: sum(small), more: small });
    nodes.sort((a, b) => b.value - a.value);
    for (const r of squarify(nodes, x, y, w, hgt)) {
      const it = r.n.it;
      const tile = h('div', {
        class: it ? `tile ${it.risk}${S.sel.has(it.id) ? ' sel' : ''}` : 'tile more', vars: { '--d': `${Math.min(state.delay, 700)}ms` },
        style: { left: px(r.x), top: px(r.y), width: px(Math.max(1, r.w - 1)), height: px(Math.max(1, r.h - 1)) },
      });
      state.delay += 14;
      if (r.w > 58 && r.h > 32) tile.append(h('div', { class: 'tl' }, h('b', { text: it ? it.name : `${r.n.more.length} smaller` }), h('span', { text: fmtBytes(r.n.value) })));
      if (it) {
        tile.append(h('span', { class: 'ck' }, icon('check')));
        R.tiles.set(it.id, tile);
        tile.addEventListener('click', () => {
          if (it.view_only) return openDetails(it.id);
          S.sel.has(it.id) ? S.sel.delete(it.id) : S.sel.add(it.id);
          syncSelection();
        });
        tile.addEventListener('dblclick', () => openDetails(it.id));
        tile.addEventListener('mousemove', (e) => showTooltip(e, it));
      } else {
        tile.addEventListener('mousemove', (e) => showTooltip(e, null, r.n.more));
      }
      tile.addEventListener('mouseleave', hideTooltip);
      parent.append(tile);
    }
  }

  function renderTreemap(el, items) {
    if (!el) return;
    const R = S.refs;
    R.tiles = new Map();
    const W = el.clientWidth, H = el.clientHeight;
    el.replaceChildren();
    if (!W || !H) return;
    const sized = items.filter((i) => i.size > 0);
    if (!sized.length) { el.append(h('div', { class: 'empty tm-empty', text: 'No space to show for these filters.' })); return; }
    const state = { delay: 0 };
    if (S.zoom) { drawTiles(el, sized, 0, 0, W, H, sum(sized), state); return; }
    const groups = groupsOf(sized);
    const nodes = groups.map((g) => ({ value: g.total, g })).sort((a, b) => b.value - a.value);
    for (const gr of squarify(nodes, 0, 0, W, H)) {
      const g = gr.n.g;
      const gEl = h('div', { class: 'tm-group', style: { left: px(gr.x), top: px(gr.y), width: px(gr.w), height: px(gr.h) } });
      const showLabel = gr.h > 46 && gr.w > 70;
      const pad = 2, top = showLabel ? 18 : pad;
      if (showLabel) {
        gEl.append(h('button', { class: 'tm-glabel', title: `Zoom into ${g.label}`, onclick: () => zoomIn(g), text: `${shortLabel(g.label)} · ${fmtBytes(g.total)}` }));
      }
      el.append(gEl);
      const iw = gr.w - pad * 2, ih = gr.h - top - pad;
      if (iw < 3 || ih < 3) continue;
      drawTiles(gEl, g.items, pad, top, iw, ih, g.total, state);
    }
  }

  let tmObserver = null, tmWidth = 0;
  function observeTreemap(el) {
    if (tmObserver) tmObserver.disconnect();
    tmWidth = el.clientWidth;
    let timer = 0;
    tmObserver = new ResizeObserver(() => {
      if (Math.abs(el.clientWidth - tmWidth) < 4) return;
      tmWidth = el.clientWidth;
      clearTimeout(timer);
      timer = setTimeout(() => { renderTreemap(el, visibleItems()); syncSelection(); }, 120);
    });
    tmObserver.observe(el);
  }

  function showTooltip(e, it, more) {
    const tip = $('#tooltip');
    if (it) {
      mount(tip,
        h('div', { class: 'tt-h' }, h('b', { text: it.name }), h('span', { class: `risk ${it.risk}`, text: riskLabel(it.risk) })),
        h('div', { class: 'p', text: it.display }),
        h('div', {}, h('b', { text: fmtBytes(it.size) }), h('span', { class: 'dim', text: ` · ${it.category_name || ''}` })),
        h('div', { class: 'faint tt-f', text: it.view_only ? 'View only. Click for details.' : (S.sel.has(it.id) ? 'Selected. Click to deselect.' : 'Click to select.') }));
    } else {
      mount(tip, h('b', { text: `${more.length} smaller items` }), h('div', { class: 'dim', text: fmtBytes(sum(more)) }), h('div', { class: 'faint', text: 'Listed below.' }));
    }
    tip.classList.add('show');
    const r = tip.getBoundingClientRect();
    let x = e.clientX + 14, y = e.clientY + 14;
    if (x + r.width > innerWidth - 8) x = e.clientX - r.width - 14;
    if (y + r.height > innerHeight - 8) y = e.clientY - r.height - 14;
    tip.style.left = px(x); tip.style.top = px(y);
  }
  function hideTooltip() { $('#tooltip').classList.remove('show'); }

  // ------------------------------------------------------------ details drawer

  function openDetails(id) {
    S.detailId = id;
    renderDrawer();
    const d = $('#drawer');
    d.classList.add('open');
    d.setAttribute('aria-hidden', 'false');
    document.querySelectorAll('.grow.item').forEach((r) => r.classList.toggle('focus', Number(r.dataset.id) === id));
  }
  function closeDetails() {
    S.detailId = null;
    const d = $('#drawer');
    d.classList.remove('open');
    d.setAttribute('aria-hidden', 'true');
    document.querySelectorAll('.grow.item.focus').forEach((r) => r.classList.remove('focus'));
  }

  function renderDrawer() {
    const it = S.byId.get(S.detailId);
    const d = $('#drawer');
    if (!it) { closeDetails(); return; }
    const selected = S.sel.has(it.id);
    const why = [];
    if (it.marker) why.push(`found ${it.marker} next to it`);
    if (it.contains) why.push(`contains ${it.contains}`);
    const groupTotal = sum(S.items.filter((x) => x.group === it.group));
    const total = sum(deletable());
    const share = (label, frac, color) => h('div', { class: 'share' }, h('div', { class: 'share-top' }, h('span', { class: 'dim', text: label }), h('b', { text: fmtPct(frac) })), bar(frac, color));
    mount(d,
      h('header', {},
        h('div', { class: 'grow-1' },
          h('h2', { text: it.name }),
          h('div', { class: 'row-w' }, h('span', { class: `risk ${it.risk}`, text: riskLabel(it.risk) }), h('span', { class: 'dim', text: it.category_name || '' }))),
        h('button', { class: 'btn icon ghost', 'aria-label': 'Close details', onclick: closeDetails }, icon('x'))),
      h('div', { class: 'body' },
        h('div', {},
          h('div', { class: 'path', text: it.path }),
          h('div', { class: 'row-w mt-s' },
            h('button', { class: 'btn small', onclick: () => reveal(it.id) }, icon('reveal'), revealLabel()),
            h('button', { class: 'btn small', onclick: () => copyText(it.path, 'Path copied') }, icon('copy'), 'Copy path'))),
        h('div', { class: 'drawer-size' }, h('div', { class: 'big grad-text', text: fmtBytes(it.size) }), h('span', { class: 'dim', text: `${plural(it.members || it.files, 'file')}` })),
        it.view_only ? null : h('div', { class: 'shares' },
          it.group_kind === 'project' ? share('Share of this project', it.size / (groupTotal || 1), riskVar(it.risk)) : null,
          share('Share of everything found', it.size / (total || 1), 'var(--grad)')),
        it.description ? h('p', { class: 'm0', text: it.description }) : null,
        h('dl', { class: 'kv' },
          it.hardlinked ? [h('dt', { text: 'Hard links' }), h('dd', { text: `+${fmtBytes(it.hardlinked)} shared, not counted` })] : null,
          it.group_kind === 'project' ? [h('dt', { text: 'Project' }), h('dd', { class: 'mono ell', title: it.group_label, text: it.group_label })] : null,
          it.last_activity ? [h('dt', { text: 'Project activity' }), h('dd', { text: `${ago(it.last_activity)}${it.stale ? ' · stale' : ' · active'}` })] : null,
          it.modified ? [h('dt', { text: 'Modified' }), h('dd', { text: new Date(it.modified).toLocaleString() })] : null,
          why.length ? [h('dt', { text: 'Evidence' }), h('dd', { text: why.join(' · ') })] : null,
          it.git ? [h('dt', { text: 'git' }), h('dd', { text: it.git })] : null,
          h('dt', { text: 'Rule' }), h('dd', { class: 'mono', text: it.rule_id })),
        it.regenerate && !it.view_only ? h('div', {}, h('h3', { text: 'Rebuild with' }), h('div', { class: 'cmd', text: it.regenerate })) : null,
        it.native?.length ? h('div', {}, h('h3', { text: "Tool's own clean command" }), h('div', { class: 'cmd', text: it.native.join(' ') })) : null,
        (it.notes || []).map((n) => h('div', { class: 'note warn', text: n })),
        it.risk === 'caution' ? h('div', { class: 'note bad' }, h('b', { text: 'High risk. ' }), 'This may be expensive or impossible to regenerate. It is never pre-selected, and removing it needs your password, its typed name and a math check.') : null,
        it.view_only ? h('div', { class: 'note info' },
          h('b', { text: 'View only. ' }), 'SmartTrash shows this so you can see where space goes, but never deletes it.',
          it.advice ? h('div', { class: 'mt-s', text: it.advice }) : null) : null),
      h('footer', {},
        it.view_only ? null : h('button', {
          class: `btn ${selected ? '' : 'primary'}`,
          onclick: () => { selected ? S.sel.delete(it.id) : S.sel.add(it.id); syncSelection(); },
        }, selected ? 'Deselect' : 'Select for cleaning'),
        h('button', { class: 'btn ghost', title: 'Never show this path again (undo in Settings)', onclick: () => exclude(it) }, icon('ban'), 'Always exclude')));
  }

  async function reveal(id) {
    try { await api('POST', '/api/reveal', { scan_id: S.scan.id, id }); } catch (e) { if (!quiet(e)) toast(e.message, true); }
  }

  async function exclude(it) {
    try {
      await api('POST', '/api/exclude', { scan_id: S.scan.id, id: it.id });
      S.items = S.items.filter((x) => x.id !== it.id);
      S.byId.delete(it.id);
      S.sel.delete(it.id);
      closeDetails();
      toast(`Excluded ${it.display} from future scans. You can undo this in Settings.`);
      renderSidebar();
      renderResults();
    } catch (e) { if (!quiet(e)) toast(e.message, true); }
  }

  // ------------------------------------------------------------ modals

  function modal({ wide = false, dismissable = true, label = 'Dialog', onClose = null, cls = '' } = {}) {
    const prevFocus = document.activeElement;
    const box = h('div', { class: `modal${wide ? ' wide' : ''} ${cls}`, role: 'dialog', 'aria-modal': 'true', 'aria-label': label, tabindex: '-1' });
    const back = h('div', { class: `backdrop ${cls ? `${cls}-back` : ''}` }, box);
    let onKey = null;
    let closed = false;
    const close = () => {
      if (closed) return;
      closed = true;
      back.remove();
      if (onKey) document.removeEventListener('keydown', onKey, true);
      if (prevFocus && prevFocus.focus) prevFocus.focus();
      if (onClose) onClose();
    };
    if (dismissable) {
      back.addEventListener('mousedown', (e) => { if (e.target === back) close(); });
      onKey = (e) => { if (e.key === 'Escape') { e.stopPropagation(); close(); } };
      document.addEventListener('keydown', onKey, true);
    }
    // Keep Tab inside the dialog.
    box.addEventListener('keydown', (e) => {
      if (e.key !== 'Tab') return;
      const f = [...box.querySelectorAll('button:not([disabled]), input:not([disabled]):not([hidden]), select, [tabindex="0"]')].filter((x) => x.offsetParent !== null);
      if (!f.length) return;
      const first = f[0], last = f[f.length - 1];
      if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
      else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
    });
    $('#modal-root').append(back);
    // Focus at once, so keys typed right after opening land in the dialog,
    // and again after the caller has filled it.
    (box.querySelector('[autofocus]') || box).focus();
    setTimeout(() => { if (!box.contains(document.activeElement) || document.activeElement === box) (box.querySelector('[autofocus]') || box).focus(); }, 30);
    return { box, close };
  }

  function confirmModal({ title, body, confirm = 'Confirm', danger = false, typed = null }) {
    return new Promise((resolve) => {
      let settled = false;
      const { box, close } = modal({ label: title, onClose: () => { if (!settled) { settled = true; resolve(false); } } });
      const input = typed ? h('input', { type: 'text', placeholder: typed, autofocus: true, 'aria-label': `Type ${typed} to confirm`, spellcheck: 'false', autocomplete: 'off' }) : null;
      const ok = h('button', { class: `btn ${danger ? 'danger' : 'primary'}`, autofocus: !typed, disabled: !!typed }, confirm);
      const done = (v) => { if (!settled) { settled = true; resolve(v); } close(); };
      ok.addEventListener('click', () => done(true));
      if (input) {
        input.addEventListener('input', () => { ok.disabled = input.value.trim().toLowerCase() !== typed; });
        input.addEventListener('keydown', (e) => { if (e.key === 'Enter' && !ok.disabled) done(true); });
      }
      add(box,
        h('h2', { text: title }),
        typeof body === 'string' ? h('p', { class: 'dim', text: body }) : body,
        typed ? h('div', { class: 'mt' }, h('span', {}, 'Type ', h('b', { class: 'mono', text: typed }), ' to confirm:'), input) : null,
        h('div', { class: 'actions' }, h('button', { class: 'btn ghost', onclick: () => done(false) }, 'Cancel'), ok));
    });
  }

  function consentModal(then, reason = '') {
    const { box, close } = modal({ label: 'Allow deep scans' });
    const input = h('input', { type: 'text', placeholder: 'scan system', autofocus: true, spellcheck: 'false', autocomplete: 'off', 'aria-label': 'Type scan system to allow' });
    const ok = h('button', { class: 'btn grad', disabled: true }, 'Allow and scan');
    const submit = async () => {
      try {
        await api('POST', '/api/consent', { text: input.value });
        S.info = await api('GET', '/api/info');
        close();
        then();
      } catch (e) { if (!quiet(e)) toast(e.message, true); }
    };
    input.addEventListener('input', () => { ok.disabled = input.value.trim().toLowerCase() !== 'scan system'; });
    input.addEventListener('keydown', (e) => { if (e.key === 'Enter' && !ok.disabled) submit(); });
    ok.addEventListener('click', submit);
    add(box,
      h('h2', { text: 'Allow deep scans of the entire system?' }),
      reason ? h('div', { class: 'note warn', text: reason }) : null,
      h('p', { class: 'dim', text: 'A deep scan reads every local drive to show OS and app caches, browser caches, old temp files and logs, and the folders taking the most space.' }),
      h('ul', { class: 'promises' },
        ['Protected system folders are never read or touched.', 'Large folders are shown for information only and are never deleted.', 'Nothing is removed without asking you first.']
          .map((t) => h('li', {}, icon('check'), h('span', { text: t })))),
      h('div', {}, h('span', {}, 'Type ', h('b', { class: 'mono', text: 'scan system' }), ' to allow it. You can revoke this in Settings.'), input),
      h('div', { class: 'actions' }, h('button', { class: 'btn ghost', onclick: close }, 'Cancel'), ok));
  }

  // ------------------------------------------------------------ review

  function openReview() {
    const items = selectedItems();
    if (!items.length) return toast('Select something first', true);
    if (!S.info.full) return toast(`Cleaning is disabled: ${S.info.mode_reason}`, true);
    const cfg = S.info.config;
    let mode = cfg.delete_mode === 'permanent' ? 'permanent' : 'trash';
    let each = cfg.confirm_each;
    const total = sum(items);
    const { box, close } = modal({ wide: true, label: 'Review' });

    const byRisk = { safe: [0, 0], moderate: [0, 0], caution: [0, 0] };
    for (const it of items) { byRisk[it.risk][0]++; byRisk[it.risk][1] += it.size; }
    const riskRows = Object.entries(byRisk).filter(([, v]) => v[0]).map(([r, [n, b]]) => h('div', { class: 'risk-row' },
      h('span', { class: `risk ${r}`, text: r }), bar(b / total, riskVar(r)), h('span', { class: 'dim r', text: plural(n, 'item') }), h('b', { class: 'r', text: fmtBytes(b) })));
    const need = new Map();
    for (const it of items) {
      if (it.risk !== 'safe' && it.regenerate && it.is_dir) {
        const k = it.regenerate.split(/ [·/] /)[0];
        need.set(k, (need.get(k) || 0) + 1);
      }
    }
    const cautions = byRisk.caution[0];

    const typed = h('input', { type: 'text', placeholder: 'delete', spellcheck: 'false', autocomplete: 'off', 'aria-label': 'Type delete to confirm permanent deletion' });
    const typedWrap = h('div', { class: 'note bad' },
      h('div', {}, h('b', { text: 'Permanent deletion cannot be undone. ' }), 'Type ', h('b', { class: 'mono', text: 'delete' }), ' to allow it:'), typed);
    const modeNote = h('span');
    const start = h('button', { class: 'btn grad lg' });
    const modeSeg = h('div', { class: 'seg', role: 'group', 'aria-label': 'When removing' });
    const eachSeg = h('div', { class: 'seg', role: 'group', 'aria-label': 'Confirmation' });

    const sync = () => {
      mount(modeSeg,
        h('button', { 'aria-pressed': mode === 'trash' ? 'true' : 'false', onclick: () => { mode = 'trash'; sync(); } }, `Move to ${S.info.trash_name}`),
        h('button', { class: 'danger', 'aria-pressed': mode === 'permanent' ? 'true' : 'false', onclick: () => { mode = 'permanent'; sync(); typed.focus(); } }, 'Delete permanently'));
      mount(eachSeg,
        h('button', { 'aria-pressed': each ? 'true' : 'false', onclick: () => { each = true; sync(); } }, 'Ask for each item'),
        h('button', { 'aria-pressed': !each ? 'true' : 'false', onclick: () => { each = false; sync(); } }, 'Ask once'));
      modeNote.textContent = mode === 'trash'
        ? (S.info.os === 'windows' ? 'Restore from the Recycle Bin. Space is freed when it is emptied.' : 'Restore any time from History. Space is freed when the Trash is emptied.')
        : 'Frees space immediately. Cannot be undone.';
      typedWrap.classList.toggle('hidden', mode !== 'permanent');
      start.className = `btn lg ${mode === 'permanent' ? 'danger' : 'grad'}`;
      mount(start, icon('trash'), each ? 'Start, asking for each item' : 'Continue');
      start.disabled = mode === 'permanent' && typed.value.trim().toLowerCase() !== 'delete';
    };
    typed.addEventListener('input', sync);
    start.addEventListener('click', () => {
      close();
      runClean(items, mode, each, mode === 'permanent' ? typed.value.trim().toLowerCase() : '');
    });
    sync();

    add(box,
      h('h2', { text: `Review: ${plural(items.length, 'item')} · ${fmtBytes(total)}` }),
      h('p', { class: 'dim m0', text: 'Nothing has been removed yet.' }),
      h('div', { class: 'risk-rows' }, riskRows),
      cautions ? h('div', { class: 'note bad three' }, icon('lock'), h('span', {}, h('b', { text: `${plural(cautions, 'high-risk item')}. ` }), 'Each one needs three checks before removal: your password, its name typed exactly, and a math question.')) : null,
      need.size ? h('div', { class: 'note info', text: `Afterwards you may need: ${[...need].map(([k, n]) => `${k} ×${n}`).join(', ')}` }) : null,
      h('div', { class: 'option-row' }, h('div', { class: 'lbl' }, h('b', { text: 'When removing' }), modeNote), modeSeg),
      typedWrap,
      h('div', { class: 'option-row' }, h('div', { class: 'lbl' }, h('b', { text: 'Confirmation' }), h('span', { text: 'High-risk items are always confirmed one at a time.' })), eachSeg),
      h('div', { class: 'mini-list' }, items.map((it) => h('div', {},
        h('div', { class: 'grow-1' }, h('span', { class: `risk ${it.risk} mr`, text: it.risk }), h('b', { text: it.name }), h('div', { class: 'p', text: it.display })),
        h('b', { text: fmtBytes(it.size) })))),
      h('div', { class: 'actions' }, h('button', { class: 'btn ghost', onclick: close }, 'Cancel'), start));
  }

  // ------------------------------------------------------------ cleaning

  async function runClean(items, mode, each, typedText) {
    let start;
    try {
      start = await api('POST', '/api/clean/start', { scan_id: S.scan.id, ids: items.map((i) => i.id), mode, confirm_text: typedText });
    } catch (e) { if (!quiet(e)) toast(e.message, true); return; }
    if (start.warning) toast(start.warning, true);
    S.cleaning = true;
    const C = { id: start.clean_id, items: start.items, idx: 0, mode, each, yesAll: false, stop: false, freed: 0 };
    const trash = S.info.trash_name;
    const { box } = modal({ wide: true, dismissable: false, label: 'Cleaning' });
    const title = h('h2');
    const counterEl = h('span', { class: 'dim' });
    const prog = h('i');
    const stage = h('div');
    const log = h('div', { class: 'log', 'aria-live': 'polite' });
    add(box, h('div', { class: 'row-sb' }, title, counterEl), h('div', { class: 'progress' }, prog), stage, log);
    const progress = () => {
      title.textContent = mode === 'permanent' ? 'Deleting permanently' : `Moving to the ${trash}`;
      counterEl.textContent = `${Math.min(C.idx, C.items.length)} / ${C.items.length}`;
      prog.style.width = `${(C.idx / C.items.length) * 100}%`;
    };
    const addLog = (kind, text) => log.prepend(h('div', { class: kind }, icon(kind === 'ok' ? 'check' : kind === 'bad' ? 'x' : 'dash'), h('span', { text })));
    const report = (it, r) => {
      C.freed += r.freed;
      for (const x of r.results) {
        if (x.status === 'done') continue;
        addLog(x.status === 'failed' ? 'bad' : 'skip', `${x.display} · ${x.reason || x.status}`);
      }
      if (r.freed > 0) addLog('ok', `${it.name} · ${fmtBytes(r.freed)} ${mode === 'permanent' ? 'deleted' : `moved to the ${trash}`}`);
    };
    const skipItem = async (it, why = 'skipped') => {
      try { await api('POST', '/api/clean/skip', { clean_id: C.id, id: it.id }); } catch (e) { if (!quiet(e)) toast(e.message, true); }
      addLog('skip', `${it.name} · ${why}`);
    };
    progress();

    if (!each) {
      const ok = await batchConfirm(stage, C, start.typed_required && mode !== 'permanent');
      if (!ok) C.stop = true;
    }
    while (!C.stop && C.idx < C.items.length) {
      const it = C.items[C.idx];
      const caution = it.risk === 'caution';
      const ask = caution || (C.each && !C.yesAll);
      if (ask) {
        const choice = await askItem(stage, it, C);
        if (choice === 'stop') { C.stop = true; break; }
        if (choice === 'skip') { await skipItem(it); C.idx++; progress(); continue; }
        if (choice === 'all') C.yesAll = true;
      }
      if (caution) {
        const res = await threeChecks(stage, it, C);
        if (res === 'stop') { C.stop = true; break; }
        if (res === 'skip' || res.skip) { await skipItem(it, res.skip || 'skipped'); C.idx++; progress(); continue; }
        if (res.err) addLog('bad', `${it.name} · ${res.err.message}`); else report(it, res.r);
        C.idx++; progress();
        continue;
      }
      mount(stage, h('div', { class: 'working' },
        h('span', { class: 'spinner' }),
        h('span', {}, mode === 'permanent' ? 'Deleting ' : `Moving to the ${trash}: `, h('b', { text: it.name })),
        h('span', { class: 'faint mono ell', text: it.display }),
        h('button', { class: 'btn small ghost ml-auto', onclick: (e) => { C.stop = true; e.currentTarget.disabled = true; e.currentTarget.textContent = 'Stopping after this item'; } }, 'Stop')));
      try {
        report(it, await api('POST', '/api/clean/item', { clean_id: C.id, id: it.id }));
      } catch (e) {
        addLog('bad', `${it.name} · ${e.message}`);
      }
      C.idx++; progress();
    }

    let sm;
    try {
      sm = await api('POST', '/api/clean/finish', { clean_id: C.id });
    } catch {
      await sleep(400);
      try { sm = await api('POST', '/api/clean/finish', { clean_id: C.id }); } catch (e2) { if (!quiet(e2)) toast(e2.message, true); }
    }
    S.cleaning = false;
    try { await refreshResults(); } catch { /* shown on next action */ }
    if (S.view === 'results') renderResults();
    renderSidebar();
    if (sm) showSummary(box, sm); else box.closest('.backdrop')?.remove();
  }

  function batchConfirm(stage, C, typedRequired) {
    return new Promise((resolve) => {
      const total = sum(C.items);
      const cautions = C.items.filter((i) => i.risk === 'caution').length;
      const input = typedRequired ? h('input', { type: 'text', placeholder: 'delete', spellcheck: 'false', autocomplete: 'off', 'aria-label': 'Type delete to confirm' }) : null;
      const ok = h('button', { class: `btn ${C.mode === 'permanent' ? 'danger' : 'grad'}`, disabled: typedRequired }, C.mode === 'permanent' ? 'Delete permanently' : `Move to the ${S.info.trash_name}`);
      if (input) input.addEventListener('input', () => { ok.disabled = input.value.trim().toLowerCase() !== 'delete'; });
      ok.addEventListener('click', () => resolve(true));
      mount(stage, h('div', { class: `confirm-card${C.mode === 'permanent' ? ' permanent' : ''}` },
        h('div', { class: 'nm', text: C.mode === 'permanent'
          ? `Permanently delete ${plural(C.items.length, 'item')} (${fmtBytes(total)})?`
          : `Move ${plural(C.items.length, 'item')} (${fmtBytes(total)}) to the ${S.info.trash_name}?` }),
        cautions ? h('p', { class: 'dim', text: `${plural(cautions, 'high-risk item')} will still be confirmed one at a time, with three checks each.` }) : null,
        input ? h('div', { class: 'mt' }, h('span', {}, 'This is a large batch. Type ', h('b', { class: 'mono', text: 'delete' }), ' to confirm:'), input) : null,
        h('div', { class: 'actions' }, h('button', { class: 'btn ghost', onclick: () => resolve(false) }, 'Cancel'), ok)));
      setTimeout(() => (input || ok).focus(), 30);
    });
  }

  function askItem(stage, it, C) {
    return new Promise((resolve) => {
      const caution = it.risk === 'caution';
      const done = (v) => { document.removeEventListener('keydown', onKey, true); resolve(v); };
      const onKey = (e) => {
        if (e.target instanceof HTMLInputElement) return;
        const k = e.key.toLowerCase();
        if (k === 'y') done('yes');
        else if (k === 'n' || k === 's') done('skip');
        else if (k === 'a' && !caution) done('all');
        else if (k === 'escape' || k === 'q') done('stop');
        else return;
        e.preventDefault(); e.stopPropagation();
      };
      document.addEventListener('keydown', onKey, true);
      const action = C.mode === 'permanent' ? 'Will be permanently deleted.' : `Will be moved to the ${S.info.trash_name}.`;
      mount(stage,
        h('div', { class: 'dim mt-s', text: `Remove item ${C.idx + 1} of ${C.items.length}?` }),
        h('div', { class: `confirm-card${caution ? ' caution' : ''}${C.mode === 'permanent' ? ' permanent' : ''}` },
          h('div', { class: 'nm' }, h('span', { text: it.members ? `${it.name} (${fmtCount(it.members)} files)` : it.name }), h('span', { class: `risk ${it.risk}`, text: it.risk })),
          h('div', { class: 'mono dim brk mt-xs', text: it.display }),
          h('div', { class: 'sz', text: fmtBytes(it.size) }),
          h('div', { class: 'dim', text: `${plural(it.members || it.files, 'file')} · ${it.category_name || ''}` }),
          it.regenerate ? h('div', { class: 'mt-s' }, h('span', { class: 'dim', text: 'Rebuild with: ' }), h('span', { class: 'mono', text: it.regenerate })) : null,
          (it.notes || []).map((n) => h('div', { class: 'note warn mt-s', text: n })),
          caution ? h('div', { class: 'note bad mt-s three' }, icon('lock'), h('span', { text: 'High risk: this may be expensive or impossible to regenerate. Removing it needs your password, its typed name and a math check.' })) : null,
          h('div', { class: `action-line ${C.mode === 'permanent' ? 'bad' : 'ok'}`, text: action })),
        h('div', { class: 'actions' },
          h('button', { class: 'btn ghost left', onclick: () => done('stop') }, 'Stop', h('kbd', { text: 'Esc' })),
          h('button', { class: 'btn', onclick: () => done('skip') }, 'Skip', h('kbd', { text: 'N' })),
          caution ? null : h('button', { class: 'btn', onclick: () => done('all') }, 'Yes to all remaining', h('kbd', { text: 'A' })),
          h('button', { class: `btn ${C.mode === 'permanent' ? 'danger' : 'primary'}`, onclick: () => done('yes') }, caution ? 'Continue to checks' : C.mode === 'permanent' ? 'Delete' : 'Remove', h('kbd', { text: 'Y' }))));
      stage.closest('.modal').focus();
    });
  }

  // threeChecks walks a caution item through the server-enforced checks:
  // password (verified by the OS), the typed name, and a math answer. It
  // resolves to {r} after removal, {err}, {skip: reason}, 'skip' or 'stop'.
  function threeChecks(stage, it, C) {
    return new Promise((resolve) => {
      let step = 1, ch = null, typedName = '', msg = '', bad = false, busy = false, timer = 0;
      const finish = (v) => { clearInterval(timer); resolve(v); };
      const steps = ['Password', 'Type the name', 'Math check'];
      const draw = () => {
        const msgEl = h('div', { class: `form-msg${bad ? ' bad' : ''}`, role: 'alert', text: msg });
        let body;
        if (step === 1) {
          const pw = h('input', { type: 'password', autocomplete: 'current-password', placeholder: 'Account password', 'aria-label': 'Account password', autofocus: true });
          const go1 = h('button', { class: 'btn primary', disabled: busy }, busy ? [h('span', { class: 'spinner' }), 'Checking…'] : [icon('key'), 'Verify']);
          const submit = async () => {
            if (busy || !pw.value) return;
            busy = true; msg = ''; draw();
            try {
              ch = await api('POST', '/api/clean/unlock', { clean_id: C.id, id: it.id, password: pw.value });
              busy = false; step = 2; msg = ''; bad = false; draw();
            } catch (e) {
              busy = false; bad = true;
              if (e.kind === 'noauth') return finish({ skip: 'needs the terminal UI on this system' });
              if (e.kind === 'locked') return lock(e.data.retry_after || 30);
              msg = e.kind === 'password' && e.data.attempts_left != null ? `Wrong password. ${tries(e.data.attempts_left)} left before checks pause.` : e.message;
              draw();
            }
          };
          pw.addEventListener('keydown', (e) => { if (e.key === 'Enter') submit(); });
          go1.addEventListener('click', submit);
          body = [h('p', { class: 'dim', text: `Enter the password for ${S.auth?.user || S.info.auth.user || S.info.username}. It is checked by ${S.info.auth.method || 'your operating system'} and never stored.` }),
            h('div', { class: 'add-row' }, h('label', { class: 'pw-field' }, icon('lock'), pw), go1)];
          setTimeout(() => pw.focus(), 30);
        } else if (step === 2) {
          const inp = h('input', { type: 'text', placeholder: ch.name, 'aria-label': `Type ${ch.name} to confirm`, spellcheck: 'false', autocomplete: 'off', value: typedName });
          const next = h('button', { class: 'btn primary', disabled: inp.value.trim() !== ch.name }, 'Continue');
          inp.addEventListener('input', () => { next.disabled = inp.value.trim() !== ch.name; });
          const submit = () => { if (next.disabled) return; typedName = inp.value.trim(); step = 3; msg = ''; bad = false; draw(); };
          inp.addEventListener('keydown', (e) => { if (e.key === 'Enter') submit(); });
          next.addEventListener('click', submit);
          body = [h('p', {}, 'Type the item’s name exactly: ', h('b', { class: 'mono hl', text: ch.name })), h('div', { class: 'add-row' }, inp, next)];
          setTimeout(() => inp.focus(), 30);
        } else {
          const inp = h('input', { type: 'text', inputmode: 'numeric', placeholder: 'Answer', 'aria-label': `Answer to ${ch.question}`, autocomplete: 'off' });
          const rm = h('button', { class: `btn ${C.mode === 'permanent' ? 'danger' : 'grad'}`, disabled: busy }, busy ? [h('span', { class: 'spinner' }), 'Removing…'] : [icon('trash'), C.mode === 'permanent' ? 'Delete' : 'Remove']);
          const submit = async () => {
            if (busy || !inp.value.trim()) return;
            busy = true; draw();
            try {
              const r = await api('POST', '/api/clean/item', { clean_id: C.id, id: it.id, challenge: ch.challenge, typed: typedName, answer: inp.value.trim() });
              finish({ r });
            } catch (e) {
              busy = false; bad = true;
              if (e.kind === 'answer') { ch.question = e.data.question; msg = `Not quite. ${tries(e.data.tries_left)} left. Here is a new question.`; }
              else if (e.kind === 'typed') { step = 2; typedName = ''; msg = e.message; }
              else if (e.kind === 'challenge') { step = 1; ch = null; typedName = ''; msg = 'Too many wrong answers, or the checks expired. Start again with your password.'; }
              else if (e.kind === 'locked') return lock(e.data.retry_after || 30);
              else return finish({ err: e });
              draw();
            }
          };
          inp.addEventListener('keydown', (e) => { if (e.key === 'Enter') submit(); });
          rm.addEventListener('click', submit);
          body = [h('p', {}, 'What is ', h('b', { class: 'mono hl q', text: ch.question }), ' ?'), h('div', { class: 'add-row' }, inp, rm)];
          setTimeout(() => inp.focus(), 30);
        }
        mount(stage,
          h('div', { class: 'three-head' }, h('span', { class: 'lock-ic' }, icon('lock')),
            h('div', { class: 'grow-1' }, h('b', { text: 'Three checks for a high-risk item' }),
              h('div', { class: 'dim small ell' }, h('b', { text: it.name }), ` · ${fmtBytes(it.size)} · ${it.display}`))),
          h('ol', { class: 'steps3' }, steps.map((l, k) => h('li', { class: k + 1 < step ? 'done' : k + 1 === step ? 'now' : '' },
            h('span', { class: 'n' }, k + 1 < step ? icon('check') : String(k + 1)), h('span', { text: l })))),
          h('div', { class: 'three-body' }, body, msgEl),
          h('div', { class: 'actions' },
            h('button', { class: 'btn ghost left', onclick: () => finish('stop') }, 'Stop cleaning'),
            h('button', { class: 'btn', onclick: () => finish('skip') }, 'Skip this item')));
      };
      const lock = (secs) => {
        let left = secs;
        step = 1; ch = null; typedName = '';
        clearInterval(timer);
        const tick = () => {
          if (left <= 0) { clearInterval(timer); msg = 'You can try again now.'; bad = false; busy = false; draw(); return; }
          busy = true; bad = true; msg = `Too many wrong passwords. Try again in ${fmtDur(left * 1000)}.`;
          draw();
          left--;
        };
        tick();
        timer = setInterval(tick, 1000);
      };
      draw();
    });
  }

  function showSummary(box, sm) {
    const big = h('div', { class: 'big-number grad-text' });
    const sparks = h('div', { class: 'sparks' });
    if (!reduceMotion && sm.removed) {
      for (let i = 0; i < 26; i++) {
        const a = (Math.PI * 2 * i) / 26 + Math.random() * 0.3;
        const d = 80 + Math.random() * 120;
        sparks.append(h('i', { vars: { '--x': px(Math.cos(a) * d), '--y': px(Math.sin(a) * d * 0.6) }, style: { animationDelay: `${Math.random() * 200}ms` } }));
      }
    }
    const canUndo = sm.mode === 'trash' && sm.removed > 0 && sm.session && S.info.os !== 'windows';
    const actions = h('div', { class: 'actions' });
    const close = () => box.closest('.backdrop')?.remove();
    if (canUndo) {
      actions.append(h('button', {
        class: 'btn left', onclick: async () => {
          const ok = await confirmModal({ title: `Restore ${plural(sm.removed, 'item')}?`, body: `They go back from the ${sm.trash_name} to where they were.`, confirm: 'Restore' });
          if (!ok) return;
          try {
            const r = await api('POST', '/api/history/undo', { id: sm.session });
            toast(r.failed ? `Restored ${r.restored}, ${r.failed} could not be restored` : `Restored ${plural(r.restored, 'item')}`, r.failed > 0);
            close();
            rescan();
          } catch (e) { if (!quiet(e)) toast(e.message, true); }
        },
      }, icon('undo'), 'Undo'));
    }
    actions.append(h('button', { class: 'btn primary', autofocus: true, onclick: () => { close(); if (S.view !== 'results') go('results'); } }, 'Done'));
    mount(box,
      h('div', { class: 'done-hero' }, sparks, big,
        h('div', { class: 'dim', text: sm.mode === 'permanent' ? 'freed' : `moved to the ${sm.trash_name}` })),
      h('p', { class: 'center' },
        h('b', { text: plural(sm.removed, 'item') }), ' removed · ', `${fmtCount(sm.skipped)} skipped · `,
        h('span', { class: sm.failed.length ? 'bad-text' : '', text: `${fmtCount(sm.failed.length)} failed` })),
      sm.mode === 'trash' && sm.removed ? h('p', { class: 'faint center m0', text: `Space is freed when you empty the ${sm.trash_name}, or from History › Purge.` }) : null,
      sm.failed.length ? h('div', { class: 'mini-list' }, sm.failed.map((f) => h('div', {}, h('div', { class: 'p', text: f.display }), h('span', { class: 'dim', text: f.reason })))) : null,
      actions);
    counter(big, fmtBytes).set(sm.bytes);
    setTimeout(() => box.querySelector('[autofocus]')?.focus(), 30);
  }

  // ------------------------------------------------------------ history

  async function renderHistory() {
    const wrap = h('div', { class: 'card flush' }, h('div', { class: 'loading' }, h('span', { class: 'spinner' })));
    const kpis = h('div', { class: 'grid kpis' });
    const chart = h('div', { class: 'card' });
    mount($('#view'),
      h('div', { class: 'page-head' }, h('div', {}, h('h1', { text: 'History' }),
        h('p', { class: 'lead', text: 'Every cleanup is recorded here. Items moved to the Trash can be restored, or purged to free the space.' }))),
      kpis, chart, wrap);
    let r;
    try { r = await api('GET', '/api/history'); } catch (e) { if (!quiet(e)) mount(wrap, h('p', { class: 'empty', text: e.message })); return; }
    const ss = r.sessions;
    const kpi = (label, value, sub, ic) => h('div', { class: 'card kpi-card' }, h('div', { class: 'kpi-top' }, icon(ic), h('span', { text: label })), h('div', { class: 'kpi', text: value }), h('div', { class: 'faint small', text: sub }));
    const inTrash = sum(ss, (s) => s.restorable_bytes || 0);
    mount(kpis,
      kpi('Space reclaimed', fmtBytes(sum(ss, (s) => s.bytes)), 'all sessions', 'trash'),
      kpi('Items removed', fmtCount(sum(ss, (s) => s.done)), `${fmtCount(sum(ss, (s) => s.skipped))} skipped`, 'check'),
      kpi('Sessions', fmtCount(ss.length), ss.length ? `last ${ago(ss[0].started)}` : 'none yet', 'clock'),
      kpi(`In the ${r.trash_name}`, fmtBytes(inTrash), inTrash ? 'restorable or purgeable' : 'nothing waiting', 'undo'));
    const pts = dayBuckets(ss, 30);
    mount(chart, h('div', { class: 'card-head' }, h('h3', {}, icon('activity'), 'Space reclaimed, last 30 days'), h('span', { class: 'faint small', text: fmtBytes(sum(pts, (p) => p.v)) })),
      barChart(pts, {
        label: (p, k) => (k % 5 === 0 || k === pts.length - 1 ? new Date(p.t).toLocaleDateString(undefined, { month: 'short', day: 'numeric' }) : ''),
        title: (p) => `${new Date(p.t).toLocaleDateString(undefined, { dateStyle: 'medium' })}: ${fmtBytes(p.v)}${p.n ? ` in ${plural(p.n, 'session')}` : ''}`,
      }));
    if (!ss.length) {
      mount(wrap, h('div', { class: 'empty' }, h('div', { class: 'empty-ic' }, icon('clock')), h('h2', { text: 'No cleanups yet' }), h('p', { text: 'Everything you remove will be listed here, ready to undo.' })));
      return;
    }
    const tbody = h('tbody');
    for (const s of ss) {
      const sub = h('tr', { class: 'sub hidden' }, h('td', { colspan: 7 }, h('div', { class: 'inner' })));
      const status = s.mode === 'permanent' ? h('span', { class: 'tag', text: 'permanent' })
        : s.restorable ? h('span', { class: 'tag ok', text: `${fmtCount(s.restorable)} in ${r.trash_name} · ${fmtBytes(s.restorable_bytes)}` })
          : h('span', { class: 'tag', text: s.restored ? 'restored' : s.purged ? 'purged' : 'emptied' });
      const toggle = async (btn) => {
        const open = sub.classList.toggle('hidden') === false;
        btn.setAttribute('aria-expanded', open ? 'true' : 'false');
        if (!open || sub.dataset.loaded) return;
        try {
          const d = await api('GET', `/api/history/items?id=${encodeURIComponent(s.id)}`);
          sub.dataset.loaded = '1';
          mount(sub.querySelector('.inner'), ...d.items.map((it) => h('div', { class: 'it' },
            h('span', { class: it.restored ? 'dim' : it.status === 'done' ? '' : 'faint', text: it.restored ? 'restored' : it.purged ? 'purged' : it.status }),
            h('b', { class: 'num', text: fmtBytes(it.bytes) }),
            h('span', { class: 'mono ell', title: it.display, text: it.display + (it.reason ? `  · ${it.reason}` : '') }))));
        } catch (e) { if (!quiet(e)) toast(e.message, true); }
      };
      const acts = h('div', { class: 'row-e' },
        h('button', { class: 'btn small', 'aria-expanded': 'false', onclick: (e) => toggle(e.currentTarget) }, 'Details'),
        s.restorable && r.can_restore ? h('button', { class: 'btn small', onclick: () => undoSession(s) }, icon('undo'), 'Undo') : null,
        s.restorable ? h('button', { class: 'btn small ghost', onclick: () => purgeSession(s, r.trash_name) }, 'Purge') : null);
      tbody.append(h('tr', {},
        h('td', { text: new Date(s.started).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }) }),
        h('td', {}, h('span', { class: `risk ${s.mode === 'permanent' ? 'caution' : 'safe'}`, text: s.mode })),
        h('td', { class: 'num', text: fmtCount(s.done) }),
        h('td', { class: 'num', text: fmtBytes(s.bytes) }),
        h('td', { class: 'dim scope', title: s.scope, text: s.scope }),
        h('td', {}, status),
        h('td', {}, acts)), sub);
    }
    mount(wrap, h('div', { class: 'table-wrap' }, h('table', { class: 'table' },
      h('thead', {}, h('tr', {}, ['When', 'Mode', 'Items', 'Size', 'Scope', 'Status', ''].map((t, i) => h('th', { class: i === 2 || i === 3 ? 'num' : null, text: t })))), tbody)));
  }

  async function undoSession(s) {
    const ok = await confirmModal({ title: `Restore ${plural(s.restorable, 'item')} (${fmtBytes(s.restorable_bytes)})?`, body: 'They go back to their original folders. If something now exists there, the item is restored next to it.', confirm: 'Restore' });
    if (!ok) return;
    try {
      const r = await api('POST', '/api/history/undo', { id: s.id });
      toast(r.failed ? `Restored ${r.restored}, ${r.failed} could not be restored` : `Restored ${plural(r.restored, 'item')}`, r.failed > 0);
      renderHistory();
    } catch (e) { if (!quiet(e)) toast(e.message, true); }
  }

  async function purgeSession(s, trashName) {
    const ok = await confirmModal({
      title: `Permanently delete ${plural(s.restorable, 'item')} (${fmtBytes(s.restorable_bytes)})?`,
      body: `This frees the space now and cannot be undone. Only items SmartTrash put in the ${trashName} are touched.`,
      confirm: 'Purge', danger: true, typed: 'purge',
    });
    if (!ok) return;
    try {
      const r = await api('POST', '/api/history/purge', { id: s.id, confirm_text: 'purge' });
      toast(r.failed ? `Freed ${fmtBytes(r.bytes)}, ${r.failed} failed` : `Freed ${fmtBytes(r.bytes)}`, r.failed > 0);
      renderHistory();
    } catch (e) { if (!quiet(e)) toast(e.message, true); }
  }

  // ------------------------------------------------------------ settings

  async function renderSettings() {
    mount($('#view'), h('div', { class: 'loading' }, h('span', { class: 'spinner' })));
    let st;
    try { st = await api('GET', '/api/settings'); } catch (e) { if (!quiet(e)) toast(e.message, true); return; }
    if (S.view !== 'settings') return;
    const orig = JSON.stringify(formOf(st));
    const F = formOf(st);
    const i = S.info;
    const saveBar = h('div', { class: 'save-bar' }, h('span', { text: st.first_run ? 'Save to finish setup' : 'Unsaved changes' }),
      st.first_run ? null : h('button', { class: 'btn ghost small', onclick: () => renderSettings() }, 'Discard'),
      h('button', { class: 'btn grad', onclick: save }, st.first_run ? 'Save and start' : 'Save settings'));
    const dirty = () => saveBar.classList.toggle('show', st.first_run || JSON.stringify(F) !== orig);

    const field = (label, hint, control) => h('div', { class: 'field' }, h('div', { class: 'lbl' }, h('b', { text: label }), hint ? h('span', { text: hint }) : null), control);
    const seg = (key, options) => {
      const el = h('div', { class: 'seg', role: 'group', 'aria-label': key });
      const draw = () => mount(el, ...options.map(([v, l, danger]) => h('button', {
        class: danger ? 'danger' : null, 'aria-pressed': F[key] === v ? 'true' : 'false',
        onclick: () => { F[key] = v; draw(); dirty(); },
      }, l)));
      draw();
      return el;
    };
    const select = (key, options) => {
      if (!options.some(([v]) => String(v) === String(F[key]))) options = [...options, [F[key], String(F[key])]];
      const el = h('select', { 'aria-label': key }, options.map(([v, l]) => h('option', { value: String(v), text: l })));
      el.value = String(F[key]);
      el.addEventListener('change', () => { F[key] = typeof F[key] === 'number' ? Number(el.value) : el.value; dirty(); });
      return el;
    };
    const check = (key, label) => {
      const el = h('input', { type: 'checkbox', checked: F[key] });
      el.addEventListener('change', () => { F[key] = el.checked; dirty(); });
      return h('label', { class: 'check' }, el, label);
    };
    const pathList = (key, { canAdd = true, placeholder = '', onChange = null } = {}) => {
      const wrap = h('div');
      const draw = () => {
        if (onChange) onChange();
        const list = h('div', { class: 'pathlist' },
          F[key].length ? F[key].map((p, idx) => h('div', { class: 'pi' }, h('span', { class: 'p', title: p, text: p }),
            h('button', { class: 'btn icon ghost', 'aria-label': `Remove ${p}`, onclick: () => { F[key].splice(idx, 1); draw(); dirty(); } }, icon('x'))))
            : h('div', { class: 'faint', text: 'None' }));
        const input = h('input', { type: 'text', placeholder, spellcheck: 'false', 'aria-label': placeholder });
        const doAdd = () => {
          const v = input.value.trim();
          if (!v) return;
          if (!F[key].includes(v)) F[key].push(v);
          draw(); dirty();
        };
        input.addEventListener('keydown', (e) => { if (e.key === 'Enter') doAdd(); });
        mount(wrap, list, canAdd ? h('div', { class: 'add-row' }, input, h('button', { class: 'btn small', onclick: doAdd }, icon('plus'), 'Add')) : null);
      };
      draw();
      wrap.redraw = draw;
      return wrap;
    };

    const scopes = h('div', { class: 'radio-cards' });
    const drawScopes = () => mount(scopes, ...[
      ['project', 'This folder', 'Where you start SmartTrash'],
      ['roots', 'Workspace', 'The folders listed below'],
      ['home', 'Home folder', 'Projects and developer caches'],
      ['system', 'Entire system', F.system_scan ? 'Deep scan allowed' : 'Needs deep scan permission'],
    ].map(([v, t, d]) => h('button', {
      class: 'radio-card', 'aria-pressed': F.default_scope === v ? 'true' : 'false', disabled: v === 'system' && !F.system_scan,
      onclick: () => { F.default_scope = v; drawScopes(); dirty(); },
    }, h('b', { text: t }), h('span', { text: d }))));
    drawScopes();

    const suggestions = h('div', { class: 'row-w mt-s' });
    let rootsList = null;
    const drawSuggestions = () => mount(suggestions, ...(st.suggested_roots || []).filter((p) => !F.roots.includes(p)).map((p) =>
      h('button', { class: 'btn small ghost', title: 'Found automatically: contains git projects', onclick: () => { F.roots.push(p); rootsList.redraw(); dirty(); } }, icon('plus'), p)));
    rootsList = pathList('roots', { placeholder: 'Add a folder, e.g. ~/code', onChange: drawSuggestions });
    const rootsHost = h('div', {}, rootsList, suggestions);

    const consent = h('div');
    const drawConsent = () => {
      if (F.system_scan) {
        mount(consent, h('div', { class: 'row-w' },
          h('span', { class: 'tag ok', text: st.system_scan_granted_at ? `Allowed since ${st.system_scan_granted_at.slice(0, 10)}` : 'Allowed' }),
          h('button', { class: 'btn small', onclick: () => { F.system_scan = false; F.consent_text = ''; if (F.default_scope === 'system') F.default_scope = 'home'; drawConsent(); drawScopes(); dirty(); } }, 'Revoke')));
      } else {
        const input = h('input', { type: 'text', placeholder: 'scan system', spellcheck: 'false', autocomplete: 'off', 'aria-label': 'Type scan system to allow deep scans' });
        const allow = h('button', { class: 'btn small', disabled: true }, 'Allow');
        input.addEventListener('input', () => { allow.disabled = input.value.trim().toLowerCase() !== 'scan system'; });
        allow.addEventListener('click', () => { F.system_scan = true; F.consent_text = input.value.trim(); drawConsent(); drawScopes(); dirty(); });
        mount(consent, h('div', { class: 'add-row' }, input, allow), h('div', { class: 'faint small mt-xs', text: 'Type "scan system" to allow deep scans of every local drive.' }));
      }
    };
    drawConsent();

    const catGrid = h('div', { class: 'cat-grid' });
    const drawCats = () => mount(catGrid, ...st.categories.map((c) => {
      const box = h('input', { type: 'checkbox', checked: F.categories.includes(c.id) });
      box.addEventListener('change', () => { box.checked ? F.categories.push(c.id) : F.categories.splice(F.categories.indexOf(c.id), 1); dirty(); });
      return h('label', {}, box, h('span', { text: c.name }), c.detected ? h('span', { class: 'tag ok', text: 'detected' }) : null);
    }));
    drawCats();

    const themeSeg = h('div', { class: 'seg', role: 'group', 'aria-label': 'Theme' });
    themeSeg.redraw = () => mount(themeSeg, [['system', 'monitor', 'System'], ['light', 'sun', 'Light'], ['dark', 'moon', 'Dark']].map(([v, ic, l]) =>
      h('button', { 'aria-pressed': theme() === v ? 'true' : 'false', onclick: () => setTheme(v) }, icon(ic), l)));
    themeSeg.redraw();
    S.refs = { themeSeg };

    async function save() {
      try {
        const res = await api('POST', '/api/settings', F);
        S.info = await api('GET', '/api/info');
        renderSidebar();
        toast('Settings saved');
        if (st.first_run) go('overview'); else { Object.assign(st, res); renderSettings(); }
      } catch (e) { if (!quiet(e)) toast(e.message, true); }
    }

    const a = i.auth;
    mount($('#view'),
      st.first_run ? h('div', { class: 'welcome' },
        h('h1', { text: 'Welcome to SmartTrash' }),
        h('p', { class: 'dim', text: `Detected ${i.os_name} (${i.arch}) and loaded ${i.protected.forbidden + i.protected.restricted + i.protected.anchors} protected system paths. Check these settings, then save to start.` }),
        h('ul', { class: 'promises' }, ['System folders such as /, /System, /usr and C:\\Windows can never be deleted.', 'You are asked before every deletion.', `Items go to the ${i.trash_name} by default, so you can undo.`]
          .map((t) => h('li', {}, icon('check'), h('span', { text: t })))))
        : h('div', { class: 'page-head' }, h('div', {}, h('h1', { text: 'Settings' }), h('p', { class: 'lead' }, 'Saved to ', h('span', { class: 'mono', text: st.config_path }), '. The terminal UI uses the same settings.'))),
      h('div', { class: 'settings' },
        h('div', { class: 'card' }, h('h2', { text: 'Where to look' }),
          field('Default scan', 'Used by the terminal UI and smarttrash scan', scopes),
          field('Workspace folders', 'Folders that hold your projects', rootsHost),
          field('Deep scan permission', 'Lets SmartTrash read every local drive', consent)),
        h('div', { class: 'card' }, h('h2', { text: 'Removing' }),
          field('When removing', 'The Trash keeps things recoverable', seg('delete_mode', [['trash', `Move to ${i.trash_name}`], ['permanent', 'Delete permanently', true]])),
          field('Ask me', 'High-risk items are always confirmed one at a time', seg('confirm_each', [[true, 'Before every item'], [false, 'Once per batch']]))),
        h('div', { class: 'card' }, h('h2', { text: 'What to show' }),
          field('Project counts as stale after', 'Moderate items in active projects are not pre-selected', select('stale_days', [[7, '7 days'], [14, '14 days'], [30, '30 days'], [60, '60 days'], [90, '90 days']])),
          field('Hide items smaller than', null, select('min_size', [['0', 'Show everything'], ['1MB', '1 MB'], ['10MB', '10 MB'], ['50MB', '50 MB'], ['100MB', '100 MB']])),
          field('Large folder threshold', 'Deep scan reports folders at least this big', select('large_folder_size', [['200MB', '200 MB'], ['500MB', '500 MB'], ['1GB', '1 GB'], ['5GB', '5 GB']])),
          field('Drives', null, check('include_removable', 'Include removable drives')),
          field('Terminal UI', null, check('animations', 'Animations'))),
        h('div', { class: 'card' }, h('h2', {}, 'Ecosystems', h('span', { class: 'row-w' },
          h('button', { class: 'btn small ghost', onclick: () => { F.categories = st.categories.map((c) => c.id); drawCats(); dirty(); } }, 'All'),
          h('button', { class: 'btn small ghost', onclick: () => { F.categories = []; drawCats(); dirty(); } }, 'None'))),
          h('p', { class: 'dim m0t', text: 'Every rule checks for evidence, such as a package.json next to node_modules, before offering anything.' }),
          catGrid),
        h('div', { class: 'card' }, h('h2', {}, h('span', { class: 'row-w' }, icon('lock'), 'Your protected folders')),
          h('p', { class: 'dim m0t', text: 'SmartTrash never touches these or anything inside them. Built-in system protections cannot be removed.' }),
          pathList('protect', { placeholder: 'Folder to protect, e.g. ~/clients' })),
        h('div', { class: 'card' }, h('h2', { text: 'Excluded paths' }),
          h('p', { class: 'dim m0t', text: 'Paths you chose to always exclude. Remove one to see it in scans again.' }),
          pathList('exclude', { canAdd: false })),
        h('div', { class: 'card' }, h('h2', { text: 'Appearance' }),
          field('Theme', 'Saved in this browser', themeSeg),
          field('Motion', null, h('span', { class: 'dim', text: reduceMotion ? 'Reduced, following your system setting' : 'Animations on. They stop when your system asks for reduced motion.' }))),
        h('div', { class: 'card' }, h('h2', {}, h('span', { class: 'row-w' }, icon('key'), 'Sign-in and security')),
          h('dl', { class: 'facts' },
            h('dt', { text: 'Sign-in' }), h('dd', { text: a.required ? `On, as ${a.user}` : 'Off (--no-login): the private link alone opens this page' }),
            h('dt', { text: 'Password check' }), h('dd', { text: a.available ? a.method : 'Not available on this system' }),
            h('dt', { text: 'Sessions' }), h('dd', { text: 'End after 30 minutes idle or 12 hours' }),
            h('dt', { text: 'High-risk items' }), h('dd', { text: a.available ? 'Password, typed name and a math check' : 'Removable only from the terminal UI here' }),
            h('dt', { text: 'Server' }), h('dd', { class: 'mono', text: location.host })),
          a.required ? h('div', { class: 'card-actions' }, h('button', { class: 'btn', onclick: signOut }, icon('logout'), 'Sign out')) : null),
        h('div', { class: 'card about', id: 'about' },
          h('div', { class: 'about-head' }, h('img', { src: '/favicon.svg', alt: '', width: 44, height: 44 }),
            h('div', {}, h('h2', { class: 'm0', text: 'SmartTrash' }), h('div', { class: 'dim small', text: 'Safety-first junk cleaner for developers' }))),
          h('dl', { class: 'facts' },
            h('dt', { text: 'Version' }), h('dd', { class: 'mono', text: i.version }),
            h('dt', { text: 'Rules' }), h('dd', { class: 'mono', text: i.catalog }),
            h('dt', { text: 'Developer' }), h('dd', { class: 'dev-dd' }, devLogo(18), h('b', { class: 'grad-text', text: i.author }), ' · ', h('a', { href: i.site, target: '_blank', rel: 'noopener noreferrer', text: i.site.replace(/^https:\/\//, '') })),
            h('dt', { text: 'Source' }), h('dd', {}, h('a', { href: i.repo, target: '_blank', rel: 'noopener noreferrer', text: i.repo.replace(/^https:\/\//, '') }))),
          h('p', { class: 'faint small m0', text: 'Everything runs on this computer. SmartTrash makes no network requests.' }))),
      saveBar);
    dirty();
  }

  function formOf(st) {
    return {
      default_scope: st.default_scope, delete_mode: st.delete_mode, confirm_each: st.confirm_each,
      stale_days: st.stale_days, min_size: st.min_size, large_folder_size: st.large_folder_size,
      include_removable: st.include_removable, animations: st.animations,
      roots: [...st.roots], protect: [...st.protect], exclude: [...st.exclude],
      categories: st.categories.filter((c) => c.enabled).map((c) => c.id),
      system_scan: st.system_scan, consent_text: '',
    };
  }

  // ------------------------------------------------------------ command palette

  function commands() {
    const out = [];
    const c = S.info.config;
    const cmd = (group, title, ic, run, keys = '', sub = '') => out.push({ group, title, ic, run, keys, sub });
    for (const [v, ic, label, key] of SECTIONS) cmd('Go to', label, ic, () => go(v === 'overview' && S.scan?.running ? 'scanning' : v), `g ${key}`);
    if (S.scan?.running) cmd('Go to', 'Scan in progress', 'activity', () => go('scanning'));
    cmd('Scan', 'Scan this folder', 'folder', () => startScan('project', ''), '', S.info.cwd);
    if ((c.roots || []).length) cmd('Scan', 'Scan workspace', 'layers', () => startScan('roots'), '', `${plural(c.roots.length, 'folder')}`);
    cmd('Scan', 'Scan home folder', 'home', () => startScan('home'), '', '~');
    cmd('Scan', 'Deep scan the entire system', 'disk', () => startScan('system'));
    if (S.lastReq) cmd('Scan', 'Rescan', 'refresh', rescan, S.view === 'results' ? 'r' : '');
    if (S.scan?.running) cmd('Scan', 'Stop the scan', 'x', cancelScan);
    if (S.items.length && !S.scan?.running) {
      const inRes = S.view === 'results';
      cmd('Results', 'Review and clean the selection', 'trash', () => { if (!inRes) go('results'); openReview(); }, inRes ? 'c' : '', `${plural(selectedItems().length, 'item')} selected`);
      cmd('Results', 'Select safe items only', 'select', () => { go('results'); selectOnly((i) => i.risk === 'safe'); }, inRes ? 'A' : '');
      cmd('Results', 'Select everything shown', 'select', () => { go('results'); selectWhere(() => true); }, inRes ? 'a' : '');
      cmd('Results', 'Clear the selection', 'x', () => { S.sel.clear(); if (inRes) syncSelection(); renderSidebar(); }, inRes ? 'n' : '');
      cmd('Results', 'Export shown items as CSV', 'download', exportCSV);
      cmd('Results', 'Export shown items as JSON', 'download', exportJSON);
      cmd('Results', 'Copy paths of shown items', 'copy', () => copyText(visibleItems().map((i) => i.path).join('\n'), 'Paths copied'));
      if (S.zoom) cmd('Results', 'Zoom the treemap out', 'zoomOut', zoomOut, 'z');
      if (S.zoom || S.cat || S.age != null || S.q || S.risks.size < 4) cmd('Results', 'Clear all filters', 'filter', () => { go('results'); clearFilters(); });
    }
    cmd('Appearance', 'Use the system theme', 'monitor', () => setTheme('system'), '', theme() === 'system' ? 'current' : '');
    cmd('Appearance', 'Use the light theme', 'sun', () => setTheme('light'), '', theme() === 'light' ? 'current' : '');
    cmd('Appearance', 'Use the dark theme', 'moon', () => setTheme('dark'), '', theme() === 'dark' ? 'current' : '');
    cmd('Help', 'Keyboard shortcuts', 'keyboard', showShortcuts, '?');
    cmd('Help', 'Visit itsavik.com', 'external', () => window.open(S.info.site, '_blank', 'noopener,noreferrer'), '', 'the developer’s site');
    cmd('Help', 'About SmartTrash', 'info', () => { go('settings'); setTimeout(() => $('#about')?.scrollIntoView({ behavior: reduceMotion ? 'auto' : 'smooth' }), 400); }, '', `built by ${S.info.author}`);
    if (S.info.auth.required) cmd('Account', 'Sign out', 'logout', signOut);
    return out;
  }

  function openPalette() {
    if (!S.ready || document.querySelector('.palette')) return;
    const { box, close } = modal({ label: 'Command palette', cls: 'palette' });
    const input = h('input', { type: 'text', class: 'pal-input', placeholder: 'Type a command, or search results…', 'aria-label': 'Command', autocomplete: 'off', spellcheck: 'false', autofocus: true, role: 'combobox', 'aria-expanded': 'true', 'aria-controls': 'pal-list' });
    const list = h('div', { class: 'pal-list', id: 'pal-list', role: 'listbox' });
    let sel = 0, shown = [];
    const all = commands();
    const run = (c) => { close(); setTimeout(() => c.run(), 10); };
    const draw = () => {
      const q = input.value.trim().toLowerCase();
      const words = q.split(/\s+/).filter(Boolean);
      const match = (s) => words.every((w) => s.includes(w));
      shown = all.filter((c) => !q || match(`${c.group} ${c.title} ${c.sub}`.toLowerCase()));
      if (q.length >= 2 && S.items.length) {
        for (const it of S.items.filter((x) => match(`${x.name} ${x.display}`.toLowerCase())).slice(0, 8)) {
          shown.push({ group: 'Items', title: it.name, sub: `${fmtBytes(it.size)} · ${it.display}`, ic: 'folder', run: () => { go('results'); setTimeout(() => { if (S.refs?.rowEls?.has(it.id)) setCursor(it.id); openDetails(it.id); }, 30); } });
        }
      }
      sel = Math.min(sel, Math.max(0, shown.length - 1));
      const kids = [];
      let last = '';
      shown.forEach((c, k) => {
        if (c.group !== last) { kids.push(h('div', { class: 'pal-group', text: c.group })); last = c.group; }
        kids.push(h('button', {
          class: `pal-item${k === sel ? ' on' : ''}`, role: 'option', 'aria-selected': k === sel ? 'true' : 'false', id: `pal-${k}`, tabindex: '-1',
          onclick: () => run(c), onmousemove: () => { if (sel !== k) { sel = k; draw(); } },
        }, h('span', { class: 'pi-ic' }, icon(c.ic)), h('span', { class: 'pi-t' }, h('b', { text: c.title }), c.sub ? h('span', { class: 'faint', text: c.sub }) : null),
        c.keys ? h('kbd', { text: c.keys }) : null));
      });
      if (!shown.length) kids.push(h('div', { class: 'pal-empty', text: 'No matching commands.' }));
      mount(list, kids);
      input.setAttribute('aria-activedescendant', shown.length ? `pal-${sel}` : '');
      list.querySelector('.pal-item.on')?.scrollIntoView({ block: 'nearest' });
    };
    input.addEventListener('input', () => { sel = 0; draw(); });
    input.addEventListener('keydown', (e) => {
      if (e.key === 'ArrowDown' || (e.key === 'Tab' && !e.shiftKey)) { e.preventDefault(); sel = (sel + 1) % Math.max(1, shown.length); draw(); }
      else if (e.key === 'ArrowUp' || (e.key === 'Tab' && e.shiftKey)) { e.preventDefault(); sel = (sel - 1 + shown.length) % Math.max(1, shown.length); draw(); }
      else if (e.key === 'Enter' && shown[sel]) { e.preventDefault(); run(shown[sel]); }
    });
    add(box, h('div', { class: 'pal-top' }, icon('search'), input, h('kbd', { text: 'esc' })), list,
      h('div', { class: 'pal-foot' }, h('span', {}, h('kbd', { text: '↑↓' }), ' move'), h('span', {}, h('kbd', { text: 'enter' }), ' run'), h('span', { class: 'ml-auto faint', text: `SmartTrash ${S.info.version}` })));
    input.focus();
    draw();
  }

  function showShortcuts() {
    if (document.querySelector('.shortcuts')) return;
    const { box, close } = modal({ label: 'Keyboard shortcuts', cls: 'shortcuts', wide: true });
    const sec = (title, rows) => h('div', { class: 'sc-sec' }, h('h3', { text: title }),
      h('dl', {}, rows.map(([keys, what]) => [h('dt', {}, keys.split(' ').map((k) => h('kbd', { text: k }))), h('dd', { text: what })])));
    add(box,
      h('div', { class: 'row-sb' }, h('h2', { class: 'm0', text: 'Keyboard shortcuts' }), h('button', { class: 'btn icon ghost', 'aria-label': 'Close', onclick: close }, icon('x'))),
      h('div', { class: 'sc-grid' },
        sec('Everywhere', [[isMac ? '⌘ K' : 'Ctrl K', 'Command palette'], ['?', 'This list'], ['g o', 'Go to Overview'], ['g r', 'Go to Results'], ['g h', 'Go to History'], ['g s', 'Go to Settings'], ['esc', 'Close a dialog or the drawer']]),
        sec('Results', [['j k', 'Move the cursor (or ↓ ↑)'], ['space', 'Select or deselect'], ['enter', 'Open details'], ['o', revealLabel()], ['a n i', 'Select all, none, invert'], ['A', 'Select only safe items'], ['/', 'Search the results'], ['s', 'Change the sort order'], ['z', 'Zoom the treemap out'], ['c', 'Review and clean'], ['r', 'Rescan']]),
        sec('While cleaning', [['y', 'Remove this item'], ['n', 'Skip it'], ['a', 'Yes to all remaining (not for high-risk items)'], ['esc', 'Stop']])));
  }

  // ------------------------------------------------------------ keyboard

  let gPending = 0;
  document.addEventListener('keydown', (e) => {
    const mod = e.metaKey || e.ctrlKey;
    if (mod && !e.altKey && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      const pal = document.querySelector('.palette');
      if (pal) pal.closest('.backdrop')?.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }));
      else openPalette();
      return;
    }
    if (!S.ready || $('#modal-root').children.length) return;
    const t = e.target;
    const typing = t instanceof HTMLInputElement || t instanceof HTMLTextAreaElement || t instanceof HTMLSelectElement || t.isContentEditable;
    if (e.key === 'Escape') {
      if (closeMenus()) return;
      if (S.detailId != null) { closeDetails(); return; }
      if (document.body.classList.contains('side-open')) { closeSidebar(); return; }
      if (typing) t.blur();
      return;
    }
    if (typing || mod || e.altKey) return;
    if (gPending && Date.now() - gPending < 1500) {
      gPending = 0;
      const v = { o: 'overview', r: 'results', h: 'history', s: 'settings' }[e.key];
      if (v) { e.preventDefault(); go(v === 'overview' && S.scan?.running ? 'scanning' : v); }
      return;
    }
    if (e.key === 'g') { gPending = Date.now(); return; }
    if (e.key === '?') { e.preventDefault(); showShortcuts(); return; }
    if (S.view === 'results' && S.items.length && S.refs?.order) resultsKey(e, t);
  });

  function resultsKey(e, t) {
    const onControl = t instanceof HTMLButtonElement || t instanceof HTMLAnchorElement;
    const cur = S.cursor != null ? S.byId.get(S.cursor) : null;
    switch (e.key) {
      case 'j': case 'ArrowDown': moveCursor(1); break;
      case 'k': case 'ArrowUp': moveCursor(-1); break;
      case ' ':
        if (onControl || !cur) return;
        if (!cur.view_only) { S.sel.has(cur.id) ? S.sel.delete(cur.id) : S.sel.add(cur.id); syncSelection(); }
        break;
      case 'Enter': if (onControl || !cur) return; openDetails(cur.id); break;
      case 'o': if (!cur) return; reveal(cur.id); break;
      case 'a': selectWhere(() => true); break;
      case 'n': S.sel.clear(); syncSelection(); break;
      case 'i': invertSelection(); break;
      case 'A': selectOnly((i) => i.risk === 'safe'); break;
      case '/': $('#res-search')?.focus(); break;
      case 's': {
        const order = ['size', 'age', 'name'];
        S.sort = order[(order.indexOf(S.sort) + 1) % order.length]; S.rev = false;
        toast(`Sorted by ${{ size: 'size', age: 'oldest activity', name: 'name' }[S.sort]}`);
        renderBody();
        break;
      }
      case 'z': zoomOut(); break;
      case 'c': openReview(); break;
      case 'r': rescan(); break;
      default: return;
    }
    e.preventDefault();
  }

  $('#scrim').addEventListener('click', closeSidebar);

  // ------------------------------------------------------------ boot

  async function boot(pasted = false) {
    if (!token) { showGate('missing'); return; }
    let st;
    try {
      st = await api('GET', '/api/auth/status');
    } catch (e) {
      if (e.kind === 'auth') showGate(pasted ? 'wrong' : 'expired');
      else if (e.kind === 'offline') showGate('offline');
      else showGate('error', e.message);
      return;
    }
    S.auth = st;
    if (st.required && !st.signed_in) { setSession(''); showLogin(st); return; }
    try {
      S.info = await api('GET', '/api/info');
    } catch (e) {
      if (e.kind === 'login') { showLogin(null); return; }
      if (e.kind === 'auth') showGate(pasted ? 'wrong' : 'expired');
      else if (e.kind === 'offline') showGate('offline');
      else showGate('error', e.message);
      return;
    }
    S.ready = true;
    renderShell();
    let r = { active: false };
    try { r = await api('GET', '/api/scan?since=0'); } catch { /* no scan yet */ }
    if (r.active) ingest(r);
    if (S.info.first_run) go('settings');
    else if (r.active && r.running) { go('scanning'); poll(); }
    else if (r.active && S.items.length) go('results');
    else go('overview');
  }

  boot();
})();
