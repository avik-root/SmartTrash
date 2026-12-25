// SmartTrash web UI.
//
// All DOM is built with textContent (see h()), never innerHTML with data:
// file names are attacker-controlled input. Every API call carries the
// session token, which arrives once in the URL fragment.
'use strict';

(() => {
  // ------------------------------------------------------------ session token

  let token = sessionStorage.getItem('smarttrash-token') || '';
  const m = location.hash.match(/token=([0-9a-f]{64})/);
  if (m) {
    token = m[1];
    sessionStorage.setItem('smarttrash-token', token);
    history.replaceState(null, '', location.pathname);
  }

  // ------------------------------------------------------------ helpers

  const $ = (sel) => document.querySelector(sel);
  const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
  const PROPS = new Set(['value', 'checked', 'indeterminate', 'selected']);

  // mount and add accept the same children as h(): nested arrays, strings,
  // and null/false for "nothing" (the DOM methods would print "null").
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
    for (const kid of kids.flat(Infinity)) {
      if (kid == null || kid === false) continue;
      el.append(kid instanceof Node ? kid : document.createTextNode(String(kid)));
    }
    return el;
  }

  const ICONS = {
    folder: 'M3 7.5A2.5 2.5 0 0 1 5.5 5H9l2 2h7.5A2.5 2.5 0 0 1 21 9.5v7a2.5 2.5 0 0 1-2.5 2.5h-13A2.5 2.5 0 0 1 3 16.5z',
    layers: 'M12 3 2.5 8 12 13l9.5-5z|M2.5 12.5 12 17.5l9.5-5|M2.5 16.5 12 21.5l9.5-5',
    home: 'M3.5 10.5 12 4l8.5 6.5|M5.5 9v10.5h13V9|M10 19.5v-5h4v5',
    disk: 'M3 14h18|M5.5 14 7.5 6h9l2 8v4.5a1.5 1.5 0 0 1-1.5 1.5H7a1.5 1.5 0 0 1-1.5-1.5z|M16.5 17h.01|M13.5 17h.01',
    search: 'M11 4a7 7 0 1 0 0 14 7 7 0 1 0 0-14z|M20.5 20.5 16 16',
    grid: 'M4 4h7v7H4z|M13 4h7v7h-7z|M4 13h7v7H4z|M13 13h7v7h-7z',
    clock: 'M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18z|M12 7.5V12l3 2',
    sliders: 'M4 7h9|M17 7h3|M15 5v4|M4 12h3|M11 12h9|M9 10v4|M4 17h11|M19 17h1|M17 15v4',
    trash: 'M4 7h16|M10 7V5.5A1.5 1.5 0 0 1 11.5 4h1A1.5 1.5 0 0 1 14 5.5V7|M6 7l1 12.5A1.5 1.5 0 0 0 8.5 21h7a1.5 1.5 0 0 0 1.5-1.5L18 7|M10 11v6|M14 11v6',
    reveal: 'M14 4h6v6|M20 4l-8.5 8.5|M18 14v4.5a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 4 18.5v-11A1.5 1.5 0 0 1 5.5 6H10',
    info: 'M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18z|M12 11v5|M12 7.8h.01',
    x: 'M6 6l12 12|M18 6 6 18',
    check: 'M5 12.5l4.5 4.5L19 7.5',
    chevron: 'M6 9l6 6 6-6',
    lock: 'M6 11h12v9.5H6z|M8.5 11V8a3.5 3.5 0 0 1 7 0v3',
    undo: 'M9 14 4 9l5-5|M4 9h10.5a5.5 5.5 0 0 1 0 11H11',
    copy: 'M9 9h11v11H9z|M5 15H4V4h11v1',
    refresh: 'M20 12a8 8 0 1 1-2.34-5.66|M20 4v5h-5',
    plus: 'M12 5v14|M5 12h14',
    ban: 'M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18z|M5.6 5.6l12.8 12.8',
    eye: 'M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z|M12 9.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 1 0 0-5z',
    minus: 'M5 12h14',
    dash: 'M8 12h8',
  };

  function icon(name) {
    const NS = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(NS, 'svg');
    svg.setAttribute('viewBox', '0 0 24 24');
    svg.setAttribute('fill', 'none');
    svg.setAttribute('stroke', 'currentColor');
    svg.setAttribute('stroke-width', '1.8');
    svg.setAttribute('stroke-linecap', 'round');
    svg.setAttribute('stroke-linejoin', 'round');
    svg.setAttribute('aria-hidden', 'true');
    for (const d of (ICONS[name] || '').split('|')) {
      const p = document.createElementNS(NS, 'path');
      p.setAttribute('d', d);
      svg.append(p);
    }
    return svg;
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
  const plural = (n, w) => `${fmtCount(n)} ${w}${n === 1 ? '' : 's'}`;

  // counter animates a number shown in el.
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

  // growBar sets a bar width on the next frame so the CSS transition runs.
  function growBar(el, frac) {
    requestAnimationFrame(() => requestAnimationFrame(() => { el.style.width = `${Math.max(0, Math.min(1, frac)) * 100}%`; }));
  }

  function toast(msg, bad = false) {
    const t = h('div', { class: `toast${bad ? ' bad' : ''}`, text: msg });
    $('#toasts').append(t);
    setTimeout(() => { t.classList.add('out'); setTimeout(() => t.remove(), 300); }, bad ? 6000 : 3500);
  }

  async function api(method, path, body) {
    const opts = { method, headers: { 'X-SmartTrash-Token': token } };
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
      const err = Object.assign(new Error(data.error || res.statusText), { kind: data.kind, status: res.status });
      if (data.kind === 'auth') showGate();
      throw err;
    }
    return data;
  }

  // ------------------------------------------------------------ state

  const S = {
    info: null,
    view: 'home',
    scan: null,
    since: 0,
    items: [],
    byId: new Map(),
    sel: new Set(),
    recent: [],
    q: '',
    risks: new Set(['safe', 'moderate', 'caution', 'view-only']),
    cat: null,
    sort: 'size',
    groupBy: 'project',
    collapsed: new Set(),
    expanded: new Set(),
    detailId: null,
    polling: false,
    lastReq: null,
    refs: null,
    cleaning: false,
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

  // ------------------------------------------------------------ top bar

  function renderTopbar() {
    const i = S.info;
    const bar = $('#topbar');
    const nav = [
      ['home', 'search', 'Scan'],
      ['results', 'grid', 'Results'],
      ['history', 'clock', 'History'],
      ['settings', 'sliders', 'Settings'],
    ];
    const n = deletable().length;
    const current = S.view === 'scanning' ? 'home' : S.view;
    mount(bar, 
      h('div', { class: 'brand' }, h('img', { src: '/favicon.svg', alt: '', width: 26, height: 26 }), h('span', { class: 'word', text: 'SmartTrash' })),
      h('nav', { class: 'nav', 'aria-label': 'Main' },
        nav.map(([v, ic, label]) => h('button', {
          'aria-current': current === v ? 'page' : null,
          onclick: () => go(v === 'home' && S.scan?.running ? 'scanning' : v),
        }, icon(ic), label, v === 'results' && n ? h('span', { class: 'count', text: fmtCount(n) }) : null))),
      i ? h('div', { class: 'chips' },
        h('span', { class: `chip${i.full ? '' : ' warn'}` }, h('span', { class: 'dot' }), `${i.os_name} · ${i.arch}${i.full ? '' : ' · read-only'}`),
        h('span', { class: `chip${i.config.delete_mode === 'permanent' ? ' bad' : ''}` }, h('span', { class: 'dot' }),
          i.config.delete_mode === 'permanent' ? 'Deletes permanently' : `Moves to ${i.trash_name}`),
        h('span', { class: 'chip' }, h('span', { class: 'dot' }), i.config.confirm_each ? 'Asks before every item' : 'Asks once per batch'),
      ) : null,
    );
  }

  // ------------------------------------------------------------ routing

  function go(view) {
    if (view === 'results' && !S.scan) view = 'home';
    S.view = view;
    closeDetails();
    hideTooltip();
    renderTopbar();
    const main = $('#view');
    main.classList.remove('view-enter');
    void main.offsetWidth;
    main.classList.add('view-enter');
    ({ home: renderHome, scanning: renderScanning, results: renderResults, history: renderHistory, settings: renderSettings })[view]();
    window.scrollTo({ top: 0 });
  }

  function showGate(msg) {
    mount($('#topbar'), h('div', { class: 'brand' }, h('img', { src: '/favicon.svg', alt: '', width: 26, height: 26 }), h('span', { class: 'word', text: 'SmartTrash' })));
    mount($('#view'), h('div', { class: 'gate card' },
      h('h1', { text: 'Open SmartTrash from your terminal' }),
      h('p', { class: 'dim', text: msg || 'This page only works with the private link SmartTrash prints when it starts. Each run creates a new link.' }),
      h('p', {}, 'Run ', h('code', { text: 'smarttrash web' }), ' and open the link it shows.'),
    ));
  }

  // ------------------------------------------------------------ home

  function renderHome() {
    const i = S.info, c = i.config;
    const roots = c.roots || [];
    const pathInput = h('input', { type: 'text', placeholder: i.cwd, 'aria-label': 'Folder to scan', spellcheck: 'false' });
    const scanFolder = () => startScan('project', pathInput.value.trim());
    pathInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') scanFolder(); });

    const card = (cls, ic, title, desc, where, actions) => h('div', { class: `card scan-card ${cls}` },
      h('div', { class: 'ic' }, icon(ic)), h('h2', { text: title }), h('p', { text: desc }),
      where ? h('div', { class: 'where', title: where, text: where }) : null, actions);

    const lastScan = S.scan && !S.scan.running && S.items.length
      ? h('div', { class: 'card', style: { display: 'flex', alignItems: 'center', gap: '16px', marginBottom: '18px' } },
        h('div', {}, h('b', { text: `Last scan: ${S.scan.label}` }), h('div', { class: 'dim', text: `${plural(deletable().length, 'item')} · ${fmtBytes(deletable().reduce((s, x) => s + x.size, 0))} you can clean` })),
        h('button', { class: 'btn primary', style: { marginLeft: 'auto' }, onclick: () => go('results') }, 'View results'))
      : null;

    const p = i.protected;
    const tiers = [
      ['Forbidden', p.forbidden, 'var(--caution)', 'never read or deleted'],
      ['Restricted', p.restricted, 'var(--moderate)', 'only known caches inside'],
      ['Anchors', p.anchors, 'var(--safe)', 'never deleted themselves'],
    ];
    const maxT = Math.max(...tiers.map((t) => t[1]), 1);
    const tierBars = tiers.map(([name, n, color, hint]) => {
      const bar = h('i', { style: { background: color } });
      growBar(bar, n / maxT);
      return h('div', { class: 'tier', title: hint }, h('span', { text: name }), h('div', { class: 'bar' }, bar), h('b', { class: 'num', text: n }));
    });

    mount($('#view'), 
      h('h1', { text: 'What should SmartTrash look through?' }),
      h('p', { class: 'lead', text: 'Scanning only reads. Nothing is removed until you review the results and confirm each item.' }),
      lastScan,
      h('div', { class: 'grid cols-4' },
        card('', 'folder', 'This folder', 'Projects inside one folder. Change the path to scan somewhere else.', null,
          [h('div', { class: 'row' }, pathInput), h('button', { class: 'btn primary', onclick: scanFolder }, icon('search'), 'Scan folder')]),
        card('', 'layers', 'Workspace', roots.length ? `The ${plural(roots.length, 'folder')} you picked in settings.` : 'Pick your project folders in Settings first.',
          roots.length ? roots.slice(0, 3).join(', ') + (roots.length > 3 ? ` +${roots.length - 3} more` : '') : null,
          roots.length ? h('button', { class: 'btn primary', onclick: () => startScan('roots') }, icon('search'), 'Scan workspace')
            : h('button', { class: 'btn', onclick: () => go('settings') }, 'Choose folders')),
        card('', 'home', 'Home folder', 'Every project in your home folder, plus developer caches such as npm, pip, Gradle and Xcode.', '~',
          h('button', { class: 'btn primary', onclick: () => startScan('home') }, icon('search'), 'Scan home')),
        card('deep', 'disk', 'Deep scan', 'The entire system: OS and app caches, browser caches, and the folders taking the most space.',
          c.system_scan ? 'Permission granted' : 'Asks for your permission first',
          h('button', { class: 'btn grad', onclick: () => startScan('system') }, icon('search'), 'Start deep scan')),
      ),
      h('div', { class: 'grid cols-3', style: { marginTop: '16px' } },
        h('div', { class: 'card' }, h('h3', { text: 'Protection' }),
          h('p', { class: 'dim', style: { marginTop: 0 }, text: `${p.forbidden + p.restricted + p.anchors} built-in protected paths for ${i.os_name}${p.user ? `, plus ${p.user} of yours` : ''}.` }),
          h('div', { class: 'tiers' }, tierBars)),
        h('div', { class: 'card' }, h('h3', { text: 'How cleaning works' }),
          h('ul', { class: 'promises' },
            [
              'You confirm every item before it is removed. Caution items are always asked one at a time.',
              `Items go to the ${i.trash_name} by default and can be restored from History.`,
              'Git repositories, protected folders and anything marked with .smarttrashkeep are never offered.',
              'Each item is re-checked right before removal; anything that changed is skipped.',
            ].map((t) => h('li', {}, icon('check'), h('span', { text: t }))))),
        h('div', { class: 'card' }, h('h3', { text: 'This computer' }),
          h('dl', { class: 'facts' },
            h('dt', { text: 'System' }), h('dd', { text: `${i.os_name} (${i.arch})` }),
            h('dt', { text: 'Mode' }), h('dd', { text: i.full ? 'Full' : `Read-only: ${i.mode_reason}` }),
            h('dt', { text: 'User' }), h('dd', { text: `${i.username}${i.elevated ? ' (elevated)' : ''}` }),
            h('dt', { text: 'Drives' }), h('dd', { text: (i.volumes || []).map((v) => v.mount).join('  ') || '/' }),
            i.fda !== null && i.fda !== undefined ? [h('dt', { text: 'Disk access' }), h('dd', { text: i.fda ? 'Full Disk Access granted' : 'Limited (optional)' })] : null,
            h('dt', { text: 'git' }), h('dd', { text: i.git ? 'found' : 'not found' }),
            h('dt', { text: 'Version' }), h('dd', { class: 'mono', text: `${i.version} · rules ${i.catalog}` }),
          )),
      ),
    );
  }

  // ------------------------------------------------------------ scanning

  async function startScan(scope, path = '') {
    if (S.cleaning) return;
    try {
      await api('POST', '/api/scan', { scope, path });
    } catch (e) {
      if (e.kind === 'consent') return consentModal(() => startScan(scope, path), scope === 'system' ? '' : e.message);
      return toast(e.message, true);
    }
    S.lastReq = { scope, path };
    S.scan = { id: -1, running: true, label: '', progress: {} };
    S.items = []; S.byId = new Map(); S.sel = new Set(); S.recent = [];
    S.since = 0; S.cat = null; S.q = ''; S.collapsed = new Set(); S.expanded = new Set();
    go('scanning');
    poll();
  }

  function ingest(r) {
    if (!S.scan || S.scan.id !== r.id) {
      S.items = []; S.byId = new Map(); S.sel = new Set(); S.recent = []; S.since = 0;
    }
    if (r.since !== S.since) { S.since = 0; S.items = []; S.byId = new Map(); return false; }
    S.scan = { id: r.id, label: r.label, running: r.running, progress: r.progress || {}, summary: r.summary, scope: r.scope, deep: r.deep };
    for (const it of r.items) {
      if (S.byId.has(it.id)) continue;
      S.items.push(it);
      S.byId.set(it.id, it);
      if (it.preselect) S.sel.add(it.id);
      S.recent.unshift(it);
    }
    S.recent = S.recent.slice(0, 6);
    S.since = r.total;
    return true;
  }

  async function poll() {
    if (S.polling) return;
    S.polling = true;
    try {
      for (;;) {
        const r = await api('GET', `/api/scan?since=${S.since}`);
        if (!r.active) break;
        if (!ingest(r)) continue;
        if (S.view === 'scanning') updateScanning();
        if (!r.running) {
          const n = deletable().length;
          if (S.view === 'scanning') go('results');
          toast(n ? `Found ${plural(n, 'item')} · ${fmtBytes(deletable().reduce((s, x) => s + x.size, 0))} you can clean` : 'Scan finished: nothing to clean');
          break;
        }
        await sleep(250);
      }
    } catch (e) {
      toast(e.message, true);
    }
    S.polling = false;
  }

  function renderScanning() {
    const big = h('div', { class: 'big-number grad-text' });
    const stat = (label) => { const b = h('b'); return [h('div', { class: 'stat' }, b, h('span', { text: label })), b]; };
    const [dirsEl, dirsB] = stat('folders');
    const [filesEl, filesB] = stat('files');
    const [bytesEl, bytesB] = stat('data scanned');
    const [foundEl, foundB] = stat('items found');
    const phase = h('span', { class: 'dim' });
    const current = h('div', { class: 'current' });
    const finds = h('div', { class: 'finds' });
    S.refs = {
      phase, current, finds, shown: new Set(),
      big: counter(big, fmtBytes), dirs: counter(dirsB, fmtCount), files: counter(filesB, fmtCount),
      bytes: counter(bytesB, fmtBytes), found: counter(foundB, fmtCount),
    };
    mount($('#view'), h('div', { class: 'scanning' },
      h('div', {},
        h('div', { style: { display: 'flex', alignItems: 'center', gap: '12px' } }, h('span', { class: 'pulse-dot' }),
          h('h1', { style: { margin: 0 }, text: `Scanning ${S.scan?.label || ''}`.trim() })),
        h('p', { class: 'lead', style: { margin: '6px 0 0' } }, phase)),
      h('div', {}, big, h('div', { class: 'dim', text: 'reclaimable so far' })),
      h('div', { class: 'indeterminate' }),
      h('div', { class: 'stats' }, dirsEl, filesEl, bytesEl, foundEl),
      current,
      h('div', {}, h('h3', { text: 'Recent finds' }), finds),
      h('div', {}, h('button', { class: 'btn', onclick: cancelScan }, icon('x'), 'Stop scan'),
        h('span', { class: 'faint', style: { marginLeft: '12px' }, text: 'Stopping keeps what was found so far.' })),
    ));
    updateScanning();
  }

  function updateScanning() {
    const R = S.refs, p = S.scan?.progress || {};
    if (!R || !R.big) return;
    $('#view h1') && ($('#view h1').textContent = `Scanning ${S.scan?.label || ''}`.trim());
    R.phase.textContent = p.phase ? `${p.phase}…` : 'Starting…';
    R.big.set(p.found_bytes || 0);
    R.dirs.set(p.dirs || 0); R.files.set(p.files || 0); R.bytes.set(p.bytes || 0); R.found.set(p.found || 0);
    R.current.textContent = tail(p.current, 110);
    for (const it of [...S.recent].reverse()) {
      if (R.shown.has(it.id)) continue;
      R.shown.add(it.id);
      R.finds.prepend(h('div', { class: 'find' },
        h('span', { class: `risk ${it.risk}`, text: it.risk }),
        h('div', { style: { minWidth: 0 } }, h('b', { text: it.name }), h('div', { class: 'p', text: it.display })),
        h('b', { text: fmtBytes(it.size) })));
      while (R.finds.children.length > 6) R.finds.lastChild.remove();
    }
  }

  async function cancelScan() {
    try { await api('POST', '/api/scan/cancel', {}); } catch (e) { toast(e.message, true); }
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

  // ------------------------------------------------------------ results

  function visibleItems() {
    const q = S.q.trim().toLowerCase();
    return S.items.filter((it) => S.risks.has(it.risk)
      && (!S.cat || (S.cat === '__large' ? it.view_only : (!it.view_only && it.category === S.cat)))
      && (!q || it.display.toLowerCase().includes(q) || it.name.toLowerCase().includes(q) || (it.category_name || '').toLowerCase().includes(q)));
  }

  function sorter() {
    if (S.sort === 'age') return (a, b) => (a.last_activity || a.modified || 0) - (b.last_activity || b.modified || 0);
    if (S.sort === 'name') return (a, b) => a.name.localeCompare(b.name);
    return (a, b) => b.size - a.size;
  }

  function groupsOf(items) {
    const map = new Map();
    for (const it of items) {
      let key, label, kind;
      if (it.view_only) { key = '__large'; label = 'High-storage folders (view only)'; kind = 'large'; }
      else if (S.groupBy === 'category') { key = `cat:${it.category}`; label = it.category_name || it.category; kind = 'category'; }
      else { key = it.group; label = it.group_label; kind = it.group_kind; }
      let g = map.get(key);
      if (!g) { g = { key, label, kind, items: [], total: 0, activity: 0, stale: true }; map.set(key, g); }
      g.items.push(it);
      g.total += it.size;
      g.activity = Math.max(g.activity, it.last_activity || 0);
      if (kind === 'project' && !it.stale) g.stale = false;
    }
    const cmp = sorter();
    const groups = [...map.values()];
    groups.forEach((g) => g.items.sort(cmp));
    const gcmp = S.sort === 'age' ? (a, b) => a.activity - b.activity
      : S.sort === 'name' ? (a, b) => a.label.localeCompare(b.label) : (a, b) => b.total - a.total;
    groups.sort((a, b) => (a.kind === 'large') - (b.kind === 'large') || gcmp(a, b));
    return groups;
  }

  function renderResults() {
    if (!S.items.length) {
      mount($('#view'), h('div', { class: 'empty' },
        h('h2', { text: S.scan?.summary?.cancelled ? 'The scan was stopped before anything was found' : 'Nothing to clean here' }),
        h('p', { text: S.scan ? `${S.scan.label} is already tidy.` : 'Run a scan to see what can be cleaned.' }),
        h('div', { style: { display: 'flex', gap: '10px', justifyContent: 'center' } },
          S.lastReq ? h('button', { class: 'btn', onclick: () => startScan(S.lastReq.scope, S.lastReq.path) }, icon('refresh'), 'Scan again') : null,
          h('button', { class: 'btn primary', onclick: () => go('home') }, 'Choose another scan'))));
      return;
    }
    const all = deletable();
    const total = all.reduce((s, x) => s + x.size, 0);
    const viewOnly = S.items.filter((i) => i.view_only).reduce((s, x) => s + x.size, 0);
    const selCount = h('b'), selBytes = h('b');
    const reviewBtn = h('button', { class: 'btn grad lg', onclick: openReview }, icon('trash'), 'Review & clean');
    const hiddenNote = h('div', { class: 'faint', style: { fontSize: '12px' } });
    const sum = S.scan.summary || {};

    const search = h('input', { type: 'search', placeholder: 'Filter by name, path or ecosystem   ( / )', value: S.q, 'aria-label': 'Filter results' });
    search.addEventListener('input', () => { S.q = search.value; renderBody(); });

    const riskChip = (r, label) => h('button', {
      class: 'filter-chip', 'aria-pressed': S.risks.has(r) ? 'true' : 'false',
      onclick: (e) => {
        if (S.risks.has(r)) S.risks.delete(r); else S.risks.add(r);
        e.currentTarget.setAttribute('aria-pressed', S.risks.has(r) ? 'true' : 'false');
        renderBody();
      },
    }, h('i', { style: { background: riskVar(r) } }), label);

    const sortSel = h('select', { 'aria-label': 'Sort' },
      h('option', { value: 'size', text: 'Largest first' }), h('option', { value: 'age', text: 'Oldest activity first' }), h('option', { value: 'name', text: 'Name' }));
    sortSel.value = S.sort;
    sortSel.addEventListener('change', () => { S.sort = sortSel.value; renderBody(); });

    const groupSeg = h('div', { class: 'seg', role: 'group', 'aria-label': 'Group by' },
      ['project', 'category'].map((g) => h('button', {
        'aria-pressed': S.groupBy === g ? 'true' : 'false',
        onclick: () => { S.groupBy = g; renderResults(); },
      }, g === 'project' ? 'By project' : 'By ecosystem')));

    const tm = h('div', { class: 'treemap', role: 'img', 'aria-label': 'Treemap of reclaimable space' });
    const cats = h('div', { class: 'cats' });
    const list = h('div', { class: 'list' });

    S.refs = { selCount: counter(selCount, fmtCount), selBytes: counter(selBytes, fmtBytes), reviewBtn, hiddenNote, tm, cats, list, rowBoxes: new Map(), groupBoxes: [], tiles: new Map() };

    mount($('#view'), 
      h('div', { class: 'summary-bar' },
        h('div', {},
          h('div', { class: 'dim', style: { fontSize: '12.5px' }, text: S.scan.label + (sum.cancelled ? ' · stopped early' : '') }),
          h('div', { class: 'total', text: fmtBytes(total) }),
          h('div', { class: 'dim', style: { fontSize: '12.5px' } }, `${plural(all.length, 'item')} you can clean`,
            viewOnly ? h('span', { class: 'tag', style: { marginLeft: '8px' }, text: `+${fmtBytes(viewOnly)} view only` }) : null)),
        h('div', { style: { display: 'flex', gap: '6px', flexWrap: 'wrap' } },
          h('button', { class: 'btn small', onclick: () => selectWhere((i) => i.risk === 'safe') }, 'Select safe'),
          h('button', { class: 'btn small', onclick: () => selectWhere(() => true) }, 'Select all shown'),
          h('button', { class: 'btn small ghost', onclick: () => { S.sel.clear(); syncSelection(); } }, 'Clear')),
        h('div', { class: 'sel' }, h('div', { class: 'dim', style: { fontSize: '12.5px' } }, selCount, ' selected'), selBytes, hiddenNote),
        reviewBtn),
      sum.root_errors?.length ? h('div', { class: 'note warn', style: { marginBottom: '14px' }, text: sum.root_errors.join(' · ') }) : null,
      h('div', { class: 'viz' },
        h('div', { class: 'card' },
          h('div', { class: 'viz-head' }, h('h2', { style: { margin: 0 }, text: 'Where the space is' }),
            h('div', { class: 'legend' },
              [['safe', 'safe'], ['moderate', 'moderate'], ['caution', 'caution'], ['view-only', 'view only']].map(([r, l]) => h('span', {}, h('i', { style: { background: riskVar(r) } }), l)))),
          tm,
          h('div', { class: 'faint', style: { fontSize: '12px', marginTop: '8px' }, text: 'Click a tile to select or deselect it. Double-click for details.' })),
        h('div', { class: 'card' }, h('h2', { text: 'By ecosystem' }), cats)),
      h('div', { class: 'toolbar' }, search,
        riskChip('safe', 'Safe'), riskChip('moderate', 'Moderate'), riskChip('caution', 'Caution'), riskChip('view-only', 'View only'),
        sortSel, groupSeg,
        h('button', { class: 'btn small', title: 'Scan the same place again', onclick: () => S.lastReq ? startScan(S.lastReq.scope, S.lastReq.path) : go('home') }, icon('refresh'), 'Rescan')),
      list,
    );
    renderBody();
    observeTreemap(tm);
  }

  function selectWhere(pred) {
    for (const it of visibleItems()) if (!it.view_only && pred(it)) S.sel.add(it.id);
    syncSelection();
  }

  function renderBody() {
    const items = visibleItems();
    renderList(items);
    renderTreemap(S.refs.tm, items);
    renderCats();
    syncSelection();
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
    mount(S.refs.cats, ...entries.slice(0, 14).map((e) => {
      const bar = h('i', e.key === '__large' ? { style: { background: 'var(--view)' } } : null);
      growBar(bar, Math.min(1, e.size / max));
      return h('button', {
        class: 'cat', 'aria-pressed': S.cat === e.key ? 'true' : 'false', title: S.cat === e.key ? 'Show all' : `Show only ${e.name}`,
        onclick: () => { S.cat = S.cat === e.key ? null : e.key; renderBody(); },
      }, h('span', { class: 'n', text: e.name }), h('span', { class: 'v', text: `${fmtBytes(e.size)} · ${e.n}` }), h('div', { class: 'bar' }, bar));
    }));
  }

  const ROW_LIMIT = 60;

  function renderList(items) {
    const R = S.refs;
    R.rowBoxes = new Map();
    R.groupBoxes = [];
    if (!items.length) {
      mount(R.list, h('div', { class: 'empty', style: { padding: '40px' } }, h('p', { text: 'No items match these filters.' })));
      return;
    }
    const groups = groupsOf(items);
    const maxGroup = Math.max(...groups.filter((g) => g.kind !== 'large').map((g) => g.total), 1);
    const maxItem = Math.max(...items.filter((i) => !i.view_only).map((i) => i.size), 1);
    const frag = document.createDocumentFragment();
    let rowIdx = 0;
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
      const meter = h('i', { style: { background: g.kind === 'large' ? 'var(--view)' : 'var(--grad)' } });
      growBar(meter, g.kind === 'large' ? 0 : g.total / maxGroup);
      frag.append(h('div', { class: 'grow group' },
        h('button', {
          class: 'chev', 'aria-expanded': open ? 'true' : 'false', 'aria-label': open ? 'Collapse' : 'Expand',
          onclick: () => { open ? S.collapsed.add(g.key) : S.collapsed.delete(g.key); renderBody(); },
        }, icon('chevron')),
        box,
        h('div', { class: 'group-label' },
          h('span', { class: `t${g.kind === 'project' ? ' path' : ''}`, title: g.label, text: g.label }),
          h('span', { class: 'tag', text: fmtCount(g.items.length) }),
          g.kind === 'project' && !g.stale ? h('span', { class: 'tag active', title: 'Moderate items here are not pre-selected', text: `active ${ago(g.activity)}` }) : null),
        h('span', { class: 'cat-col' }),
        h('span', {}),
        h('span', { class: 'meter-col' }, h('div', { class: 'meter' }, meter)),
        h('span', { class: 'size', text: fmtBytes(g.total) }),
        h('span', { class: 'age', text: g.kind === 'project' ? ago(g.activity) : '' }),
        h('span', {})));
      if (!open) continue;
      const limit = S.expanded.has(g.key) ? Infinity : ROW_LIMIT;
      g.items.slice(0, limit).forEach((it) => frag.append(itemRow(it, g, maxItem, rowIdx++)));
      if (g.items.length > limit) {
        frag.append(h('div', { class: 'show-more' }, h('button', {
          class: 'btn small ghost', onclick: () => { S.expanded.add(g.key); renderBody(); },
        }, `Show ${fmtCount(g.items.length - limit)} more`)));
      }
    }
    mount(R.list, frag);
  }

  function itemRow(it, g, maxItem) {
    const R = S.refs;
    const box = h('input', { type: 'checkbox', 'aria-label': `Select ${it.name}`, disabled: it.view_only, title: it.view_only ? 'View only: SmartTrash never deletes this' : null });
    box.addEventListener('change', () => { box.checked ? S.sel.add(it.id) : S.sel.delete(it.id); syncSelection(); });
    R.rowBoxes.set(it.id, box);
    const showPath = g.kind !== 'project';
    const meter = h('i', { style: { background: riskVar(it.risk) } });
    growBar(meter, it.view_only ? 0 : it.size / maxItem);
    const label = it.members ? `${it.name} (${fmtCount(it.members)} files)` : it.name;
    return h('div', { class: `grow item${S.detailId === it.id ? ' focus' : ''}`, 'data-id': it.id },
      h('span', {}),
      box,
      h('div', { class: 'name', title: it.display },
        h('button', { class: 'btn ghost small', style: { padding: '2px 4px', fontWeight: 600, color: 'var(--text)' }, onclick: () => openDetails(it.id), text: label }),
        showPath ? h('span', { class: 'sub', text: it.display }) : null),
      h('span', { class: 'cat-col faint', style: { fontSize: '12.5px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }, text: it.category_name || '' }),
      h('span', {}, h('span', { class: `risk ${it.risk}`, text: it.risk === 'view-only' ? 'view only' : it.risk })),
      h('span', { class: 'meter-col' }, h('div', { class: 'meter' }, meter)),
      h('span', { class: 'size', text: fmtBytes(it.size) }),
      h('span', { class: 'age', text: ago(it.last_activity || it.modified) }),
      h('span', { class: 'acts' },
        h('button', { class: 'btn icon ghost', title: 'Details', 'aria-label': `Details for ${it.name}`, onclick: () => openDetails(it.id) }, icon('info')),
        h('button', { class: 'btn icon ghost', title: revealLabel(), 'aria-label': revealLabel(), onclick: () => reveal(it.id) }, icon('reveal'))));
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
    const sel = selectedItems();
    R.selCount.set(sel.length);
    R.selBytes.set(sel.reduce((s, x) => s + x.size, 0));
    R.reviewBtn.disabled = sel.length === 0 || !S.info.full;
    R.reviewBtn.title = !S.info.full ? `Cleaning is disabled: ${S.info.mode_reason}` : '';
    const vis = new Set(visibleItems().map((i) => i.id));
    const hidden = sel.filter((i) => !vis.has(i.id)).length;
    R.hiddenNote.textContent = hidden ? `${hidden} hidden by filters` : '';
    if (S.detailId != null) renderDrawer();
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

  const px = (v) => `${Math.round(v)}px`;

  function renderTreemap(el, items) {
    if (!el) return;
    const R = S.refs;
    R.tiles = new Map();
    const W = el.clientWidth, H = el.clientHeight;
    el.replaceChildren();
    if (!W || !H) return;
    const groups = groupsOf(items.filter((i) => i.size > 0));
    if (!groups.length) {
      el.append(h('div', { class: 'empty', style: { padding: '120px 0' }, text: 'No space to show for these filters.' }));
      return;
    }
    const nodes = groups.map((g) => ({ value: g.total, g })).sort((a, b) => b.value - a.value);
    let delay = 0;
    for (const gr of squarify(nodes, 0, 0, W, H)) {
      const g = gr.n.g;
      const gEl = h('div', { class: 'tm-group', style: { left: px(gr.x), top: px(gr.y), width: px(gr.w), height: px(gr.h) } });
      const showLabel = gr.h > 46 && gr.w > 70;
      const pad = 2, top = showLabel ? 18 : pad;
      if (showLabel) {
        const short = g.kind === 'project' ? g.label.split('/').slice(-2).join('/') : g.label;
        gEl.append(h('div', { class: 'tm-glabel', title: g.label, text: `${short} · ${fmtBytes(g.total)}` }));
      }
      const iw = gr.w - pad * 2, ih = gr.h - top - pad;
      el.append(gEl);
      if (iw < 3 || ih < 3) continue;
      const area = iw * ih;
      const sorted = [...g.items].sort((a, b) => b.size - a.size);
      const big = [], small = [];
      for (const it of sorted) ((it.size / g.total) * area >= 220 ? big : small).push(it);
      const tnodes = big.map((it) => ({ value: it.size, it }));
      if (small.length) tnodes.push({ value: small.reduce((s, x) => s + x.size, 0), more: small });
      tnodes.sort((a, b) => b.value - a.value);
      for (const r of squarify(tnodes, pad, top, iw, ih)) {
        const it = r.n.it;
        const cls = it ? `tile ${it.risk}${S.sel.has(it.id) ? ' sel' : ''}` : 'tile more';
        const tile = h('div', {
          class: cls, vars: { '--d': `${Math.min(delay, 700)}ms` },
          style: { left: px(r.x), top: px(r.y), width: px(Math.max(1, r.w - 1)), height: px(Math.max(1, r.h - 1)) },
        });
        delay += 14;
        if (r.w > 58 && r.h > 32) {
          tile.append(h('div', { class: 'tl' }, h('b', { text: it ? it.name : `${r.n.more.length} smaller` }), h('span', { text: fmtBytes(r.n.value) })));
        }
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
          tile.addEventListener('mouseleave', hideTooltip);
        } else {
          tile.addEventListener('mousemove', (e) => showTooltip(e, null, r.n.more));
          tile.addEventListener('mouseleave', hideTooltip);
        }
        gEl.append(tile);
      }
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
        h('div', { style: { display: 'flex', gap: '8px', alignItems: 'center' } }, h('b', { text: it.name }), h('span', { class: `risk ${it.risk}`, text: it.risk === 'view-only' ? 'view only' : it.risk })),
        h('div', { class: 'p', text: it.display }),
        h('div', {}, h('b', { text: fmtBytes(it.size) }), h('span', { class: 'dim', text: ` · ${it.category_name || ''}` })),
        h('div', { class: 'faint', style: { marginTop: '4px' }, text: it.view_only ? 'View only. Click for details.' : (S.sel.has(it.id) ? 'Selected. Click to deselect.' : 'Click to select.') }));
    } else {
      mount(tip, h('b', { text: `${more.length} smaller items` }), h('div', { class: 'dim', text: fmtBytes(more.reduce((s, x) => s + x.size, 0)) }),
        h('div', { class: 'faint', text: 'Listed below.' }));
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
    if (it.git) why.push(it.git);
    mount(d, 
      h('header', {},
        h('div', { style: { flex: 1, minWidth: 0 } },
          h('h2', { text: it.name }),
          h('div', { style: { display: 'flex', gap: '8px', alignItems: 'center', flexWrap: 'wrap' } },
            h('span', { class: `risk ${it.risk}`, text: it.risk === 'view-only' ? 'view only' : it.risk }),
            h('span', { class: 'dim', text: it.category_name || '' }))),
        h('button', { class: 'btn icon ghost', 'aria-label': 'Close details', onclick: closeDetails }, icon('x'))),
      h('div', { class: 'body' },
        h('div', {},
          h('div', { class: 'path', text: it.path }),
          h('div', { style: { display: 'flex', gap: '8px', marginTop: '8px' } },
            h('button', { class: 'btn small', onclick: () => reveal(it.id) }, icon('reveal'), revealLabel()),
            h('button', { class: 'btn small', onclick: () => navigator.clipboard?.writeText(it.path).then(() => toast('Path copied'), () => toast('Could not copy', true)) }, icon('copy'), 'Copy path'))),
        it.description ? h('p', { style: { margin: 0 }, text: it.description }) : null,
        h('dl', { class: 'kv' },
          h('dt', { text: 'Size' }), h('dd', { text: `${fmtBytes(it.size)}${it.hardlinked ? ` (+${fmtBytes(it.hardlinked)} shared via hard links, not counted)` : ''}` }),
          h('dt', { text: 'Files' }), h('dd', { text: fmtCount(it.members || it.files) }),
          it.last_activity ? [h('dt', { text: 'Project activity' }), h('dd', { text: ago(it.last_activity) })] : null,
          it.modified ? [h('dt', { text: 'Modified' }), h('dd', { text: new Date(it.modified).toLocaleString() })] : null,
          why.length ? [h('dt', { text: 'Why it matched' }), h('dd', { text: why.join(' · ') })] : null,
          h('dt', { text: 'Rule' }), h('dd', { class: 'mono', text: it.rule_id })),
        it.regenerate && !it.view_only ? h('div', {}, h('h3', { text: 'Rebuild with' }), h('div', { class: 'cmd', text: it.regenerate })) : null,
        it.native?.length ? h('div', {}, h('h3', { text: "Tool's own clean command" }), h('div', { class: 'cmd', text: it.native.join(' ') })) : null,
        (it.notes || []).map((n) => h('div', { class: 'note warn', text: n })),
        it.risk === 'caution' ? h('div', { class: 'note bad', text: 'Caution: this may be expensive or impossible to regenerate. It is never pre-selected and is always confirmed on its own.' }) : null,
        it.view_only ? h('div', { class: 'note info' },
          h('b', { text: 'View only. ' }), 'SmartTrash shows this so you can see where space goes, but never deletes it.',
          it.advice ? h('div', { style: { marginTop: '6px' }, text: it.advice }) : null) : null),
      h('footer', {},
        it.view_only ? null : h('button', {
          class: `btn ${selected ? '' : 'primary'}`,
          onclick: () => { selected ? S.sel.delete(it.id) : S.sel.add(it.id); syncSelection(); },
        }, selected ? 'Deselect' : 'Select for cleaning'),
        h('button', { class: 'btn ghost', title: 'Never show this path again (undo in Settings)', onclick: () => exclude(it) }, icon('ban'), 'Always exclude')),
    );
  }

  async function reveal(id) {
    try { await api('POST', '/api/reveal', { scan_id: S.scan.id, id }); } catch (e) { toast(e.message, true); }
  }

  async function exclude(it) {
    try {
      await api('POST', '/api/exclude', { scan_id: S.scan.id, id: it.id });
      S.items = S.items.filter((x) => x.id !== it.id);
      S.byId.delete(it.id);
      S.sel.delete(it.id);
      closeDetails();
      toast(`Excluded ${it.display} from future scans. You can undo this in Settings.`);
      renderResults();
    } catch (e) { toast(e.message, true); }
  }

  // ------------------------------------------------------------ modals

  function modal({ wide = false, dismissable = true, label = 'Dialog', onClose = null } = {}) {
    const prevFocus = document.activeElement;
    const box = h('div', { class: `modal${wide ? ' wide' : ''}`, role: 'dialog', 'aria-modal': 'true', 'aria-label': label, tabindex: '-1' });
    const back = h('div', { class: 'backdrop' }, box);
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
    $('#modal-root').append(back);
    setTimeout(() => (box.querySelector('[autofocus]') || box).focus(), 30);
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
        typed ? h('div', { style: { marginTop: '12px' } }, h('span', {}, 'Type ', h('b', { class: 'mono', text: typed }), ' to confirm:'), input) : null,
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
      } catch (e) { toast(e.message, true); }
    };
    input.addEventListener('input', () => { ok.disabled = input.value.trim().toLowerCase() !== 'scan system'; });
    input.addEventListener('keydown', (e) => { if (e.key === 'Enter' && !ok.disabled) submit(); });
    ok.addEventListener('click', submit);
    add(box, 
      h('h2', { text: 'Allow deep scans of the entire system?' }),
      reason ? h('div', { class: 'note warn', text: reason }) : null,
      h('p', { class: 'dim', text: 'A deep scan reads every local drive to show OS and app caches, browser caches, old temp files and logs, and the folders taking the most space.' }),
      h('ul', { class: 'promises', style: { margin: '14px 0' } },
        ['Protected system folders are never read or touched.', 'Large folders are shown for information only and are never deleted.', 'Nothing is removed without asking you first.']
          .map((t) => h('li', {}, icon('check'), h('span', { text: t })))),
      h('div', {}, h('span', {}, 'Type ', h('b', { class: 'mono', text: 'scan system' }), ' to allow it. You can revoke this in Settings.'), input),
      h('div', { class: 'actions' }, h('button', { class: 'btn ghost', onclick: close }, 'Cancel'), ok));
  }

  // ------------------------------------------------------------ review

  function openReview() {
    const items = selectedItems();
    if (!items.length) return toast('Select something first', true);
    const cfg = S.info.config;
    let mode = cfg.delete_mode === 'permanent' ? 'permanent' : 'trash';
    let each = cfg.confirm_each;
    const total = items.reduce((s, x) => s + x.size, 0);
    const { box, close } = modal({ wide: true, label: 'Review' });

    const byRisk = { safe: [0, 0], moderate: [0, 0], caution: [0, 0] };
    for (const it of items) { byRisk[it.risk][0]++; byRisk[it.risk][1] += it.size; }
    const riskRows = Object.entries(byRisk).filter(([, v]) => v[0]).map(([r, [n, b]]) => {
      const bar = h('i', { style: { background: riskVar(r) } });
      growBar(bar, b / total);
      return h('div', { class: 'risk-row' }, h('span', { class: `risk ${r}`, text: r }), h('div', { class: 'bar' }, bar),
        h('span', { class: 'dim', style: { textAlign: 'right' }, text: plural(n, 'item') }), h('b', { style: { textAlign: 'right' }, text: fmtBytes(b) }));
    });
    const need = new Map();
    for (const it of items) {
      if (it.risk !== 'safe' && it.regenerate && it.is_dir) {
        const k = it.regenerate.split(/ [·/] /)[0];
        need.set(k, (need.get(k) || 0) + 1);
      }
    }

    const typed = h('input', { type: 'text', placeholder: 'delete', spellcheck: 'false', autocomplete: 'off', 'aria-label': 'Type delete to confirm permanent deletion' });
    const typedWrap = h('div', { class: 'note bad', style: { marginTop: '10px' } },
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
      h('p', { class: 'dim', style: { margin: 0 }, text: 'Nothing has been removed yet.' }),
      h('div', { class: 'risk-rows' }, riskRows),
      need.size ? h('div', { class: 'note info', text: `Afterwards you may need: ${[...need].map(([k, n]) => `${k} ×${n}`).join(', ')}` }) : null,
      h('div', { class: 'option-row', style: { marginTop: '12px' } }, h('div', { class: 'lbl' }, h('b', { text: 'When removing' }), modeNote), modeSeg),
      typedWrap,
      h('div', { class: 'option-row' }, h('div', { class: 'lbl' }, h('b', { text: 'Confirmation' }), h('span', { text: 'Caution items are always confirmed one at a time.' })), eachSeg),
      h('div', { class: 'mini-list' }, items.map((it) => h('div', {},
        h('div', { style: { minWidth: 0 } }, h('span', { class: `risk ${it.risk}`, style: { marginRight: '8px' }, text: it.risk }), h('b', { text: it.name }), h('div', { class: 'p', text: it.display })),
        h('b', { text: fmtBytes(it.size) })))),
      h('div', { class: 'actions' }, h('button', { class: 'btn ghost', onclick: close }, 'Cancel'), start));
  }

  // ------------------------------------------------------------ cleaning

  async function runClean(items, mode, each, typedText) {
    let start;
    try {
      start = await api('POST', '/api/clean/start', { scan_id: S.scan.id, ids: items.map((i) => i.id), mode, confirm_text: typedText });
    } catch (e) { return toast(e.message, true); }
    if (start.warning) toast(start.warning, true);
    S.cleaning = true;
    const C = { id: start.clean_id, items: start.items, idx: 0, mode, each, yesAll: false, stop: false, freed: 0 };
    const trash = S.info.trash_name;
    const { box } = modal({ wide: true, dismissable: false, label: 'Cleaning' });
    const title = h('h2');
    const counterEl = h('span', { class: 'dim' });
    const bar = h('i');
    const stage = h('div');
    const log = h('div', { class: 'log', 'aria-live': 'polite' });
    add(box, h('div', { style: { display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' } }, title, counterEl),
      h('div', { class: 'progress' }, bar), stage, log);
    const progress = () => {
      title.textContent = mode === 'permanent' ? 'Deleting permanently' : `Moving to the ${trash}`;
      counterEl.textContent = `${Math.min(C.idx, C.items.length)} / ${C.items.length}`;
      bar.style.width = `${(C.idx / C.items.length) * 100}%`;
    };
    const addLog = (kind, text) => {
      log.prepend(h('div', { class: kind }, icon(kind === 'ok' ? 'check' : kind === 'bad' ? 'x' : 'dash'), h('span', { text })));
    };
    progress();

    if (!each) {
      const ok = await batchConfirm(stage, C, start.typed_required && mode !== 'permanent');
      if (!ok) C.stop = true;
    }
    while (!C.stop && C.idx < C.items.length) {
      const it = C.items[C.idx];
      const ask = it.risk === 'caution' || (C.each && !C.yesAll);
      if (ask) {
        const choice = await askItem(stage, it, C);
        if (choice === 'stop') { C.stop = true; break; }
        if (choice === 'skip') {
          try { await api('POST', '/api/clean/skip', { clean_id: C.id, id: it.id }); } catch (e) { toast(e.message, true); }
          addLog('skip', `${it.name} · skipped`);
          C.idx++; progress();
          continue;
        }
        if (choice === 'all') C.yesAll = true;
      }
      mount(stage, h('div', { style: { padding: '18px 0', display: 'flex', alignItems: 'center', gap: '10px' } },
        h('span', { class: 'spinner' }),
        h('span', {}, mode === 'permanent' ? 'Deleting ' : `Moving to the ${trash}: `, h('b', { text: it.name })),
        h('span', { class: 'faint mono', style: { overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }, text: it.display }),
        h('button', { class: 'btn small ghost', style: { marginLeft: 'auto' }, onclick: (e) => { C.stop = true; e.currentTarget.disabled = true; e.currentTarget.textContent = 'Stopping after this item'; } }, 'Stop')));
      try {
        const r = await api('POST', '/api/clean/item', { clean_id: C.id, id: it.id });
        C.freed += r.freed;
        for (const x of r.results) {
          if (x.status === 'done') continue;
          addLog(x.status === 'failed' ? 'bad' : 'skip', `${x.display} · ${x.reason || x.status}`);
        }
        if (r.freed > 0) addLog('ok', `${it.name} · ${fmtBytes(r.freed)} ${mode === 'permanent' ? 'deleted' : `moved to the ${trash}`}`);
      } catch (e) {
        addLog('bad', `${it.name} · ${e.message}`);
      }
      C.idx++; progress();
    }

    let sum;
    try {
      sum = await api('POST', '/api/clean/finish', { clean_id: C.id });
    } catch (e) {
      await sleep(400);
      try { sum = await api('POST', '/api/clean/finish', { clean_id: C.id }); } catch (e2) { toast(e2.message, true); }
    }
    S.cleaning = false;
    try { await refreshResults(); } catch { /* shown on next action */ }
    if (S.view === 'results') renderResults();
    renderTopbar();
    if (sum) showSummary(box, sum);
  }

  function batchConfirm(stage, C, typedRequired) {
    return new Promise((resolve) => {
      const total = C.items.reduce((s, x) => s + x.size, 0);
      const cautions = C.items.filter((i) => i.risk === 'caution').length;
      const input = typedRequired ? h('input', { type: 'text', placeholder: 'delete', spellcheck: 'false', autocomplete: 'off', 'aria-label': 'Type delete to confirm' }) : null;
      const ok = h('button', { class: `btn ${C.mode === 'permanent' ? 'danger' : 'grad'}`, disabled: typedRequired }, C.mode === 'permanent' ? 'Delete permanently' : `Move to the ${S.info.trash_name}`);
      if (input) input.addEventListener('input', () => { ok.disabled = input.value.trim().toLowerCase() !== 'delete'; });
      ok.addEventListener('click', () => resolve(true));
      mount(stage, h('div', { class: `confirm-card${C.mode === 'permanent' ? ' permanent' : ''}` },
        h('div', { class: 'nm', text: C.mode === 'permanent'
          ? `Permanently delete ${plural(C.items.length, 'item')} (${fmtBytes(total)})?`
          : `Move ${plural(C.items.length, 'item')} (${fmtBytes(total)}) to the ${S.info.trash_name}?` }),
        cautions ? h('p', { class: 'dim', text: `${plural(cautions, 'caution item')} will still be confirmed one at a time.` }) : null,
        input ? h('div', { style: { marginTop: '10px' } }, h('span', {}, 'This is a large batch. Type ', h('b', { class: 'mono', text: 'delete' }), ' to confirm:'), input) : null,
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
        h('div', { class: 'dim', style: { marginTop: '8px' }, text: `Remove item ${C.idx + 1} of ${C.items.length}?` }),
        h('div', { class: `confirm-card${caution ? ' caution' : ''}${C.mode === 'permanent' ? ' permanent' : ''}` },
          h('div', { class: 'nm' }, h('span', { text: it.members ? `${it.name} (${fmtCount(it.members)} files)` : it.name }), h('span', { class: `risk ${it.risk}`, text: it.risk })),
          h('div', { class: 'mono dim', style: { wordBreak: 'break-all', marginTop: '4px' }, text: it.display }),
          h('div', { class: 'sz', text: fmtBytes(it.size) }),
          h('div', { class: 'dim', text: `${plural(it.members || it.files, 'file')} · ${it.category_name || ''}` }),
          it.regenerate ? h('div', { style: { marginTop: '10px' } }, h('span', { class: 'dim', text: 'Rebuild with: ' }), h('span', { class: 'mono', text: it.regenerate })) : null,
          (it.notes || []).map((n) => h('div', { class: 'note warn', style: { marginTop: '10px' }, text: n })),
          caution ? h('div', { class: 'note bad', style: { marginTop: '10px' }, text: 'Caution: this may be expensive or impossible to regenerate.' }) : null,
          h('div', { style: { marginTop: '12px', fontWeight: 600, color: C.mode === 'permanent' ? 'var(--danger)' : 'var(--ok)' }, text: action })),
        h('div', { class: 'actions' },
          h('button', { class: 'btn ghost left', onclick: () => done('stop') }, 'Stop', h('kbd', { text: 'Esc' })),
          h('button', { class: 'btn', onclick: () => done('skip') }, 'Skip', h('kbd', { text: 'N' })),
          caution ? h('span', { class: 'faint', style: { fontSize: '12px' }, text: 'Caution items are confirmed one at a time.' })
            : h('button', { class: 'btn', onclick: () => done('all') }, 'Yes to all remaining', h('kbd', { text: 'A' })),
          h('button', { class: `btn ${C.mode === 'permanent' ? 'danger' : 'primary'}`, onclick: () => done('yes') }, C.mode === 'permanent' ? 'Delete' : 'Remove', h('kbd', { text: 'Y' }))));
      stage.closest('.modal').focus();
    });
  }

  function showSummary(box, sum) {
    const big = h('div', { class: 'big-number grad-text' });
    const sparks = h('div', { class: 'sparks' });
    if (!reduceMotion && sum.removed) {
      for (let i = 0; i < 26; i++) {
        const a = (Math.PI * 2 * i) / 26 + Math.random() * 0.3;
        const d = 80 + Math.random() * 120;
        sparks.append(h('i', { vars: { '--x': px(Math.cos(a) * d), '--y': px(Math.sin(a) * d * 0.6) }, style: { left: '50%', top: '40%', animationDelay: `${Math.random() * 200}ms` } }));
      }
    }
    const canUndo = sum.mode === 'trash' && sum.removed > 0 && sum.session && S.info.os !== 'windows';
    const actions = h('div', { class: 'actions' });
    const close = () => box.closest('.backdrop')?.remove();
    if (canUndo) {
      actions.append(h('button', {
        class: 'btn left', onclick: async () => {
          const ok = await confirmModal({ title: `Restore ${plural(sum.removed, 'item')}?`, body: `They go back from the ${sum.trash_name} to where they were.`, confirm: 'Restore' });
          if (!ok) return;
          try {
            const r = await api('POST', '/api/history/undo', { id: sum.session });
            toast(r.failed ? `Restored ${r.restored}, ${r.failed} could not be restored` : `Restored ${plural(r.restored, 'item')}`, r.failed > 0);
            close();
            if (S.lastReq) startScan(S.lastReq.scope, S.lastReq.path);
          } catch (e) { toast(e.message, true); }
        },
      }, icon('undo'), 'Undo'));
    }
    actions.append(h('button', { class: 'btn primary', autofocus: true, onclick: () => { close(); if (S.view !== 'results') go('results'); } }, 'Done'));
    mount(box, 
      h('div', { class: 'done-hero' }, sparks, big,
        h('div', { class: 'dim', style: { marginTop: '6px' }, text: sum.mode === 'permanent' ? 'freed' : `moved to the ${sum.trash_name}` })),
      h('p', { style: { textAlign: 'center', margin: '16px 0 4px' } },
        h('b', { text: plural(sum.removed, 'item') }), ' removed · ', `${fmtCount(sum.skipped)} skipped · `,
        h('span', { style: { color: sum.failed.length ? 'var(--caution)' : null }, text: `${fmtCount(sum.failed.length)} failed` })),
      sum.mode === 'trash' && sum.removed ? h('p', { class: 'faint', style: { textAlign: 'center', margin: 0 }, text: `Space is freed when you empty the ${sum.trash_name}, or from History › Purge.` }) : null,
      sum.failed.length ? h('div', { class: 'mini-list' }, sum.failed.map((f) => h('div', {}, h('div', { class: 'p', text: f.display }), h('span', { class: 'dim', text: f.reason })))) : null,
      actions);
    counter(big, fmtBytes).set(sum.bytes);
    setTimeout(() => box.querySelector('[autofocus]')?.focus(), 30);
  }

  // ------------------------------------------------------------ history

  async function renderHistory() {
    const wrap = h('div', { class: 'card', style: { padding: 0, overflow: 'hidden' } }, h('div', { style: { padding: '30px', textAlign: 'center' } }, h('span', { class: 'spinner' })));
    mount($('#view'), h('h1', { text: 'History' }),
      h('p', { class: 'lead', text: 'Every cleanup is recorded here. Items moved to the Trash can be restored, or purged to free the space.' }), wrap);
    let r;
    try { r = await api('GET', '/api/history'); } catch (e) { mount(wrap, h('p', { class: 'empty', text: e.message })); return; }
    if (!r.sessions.length) {
      mount(wrap, h('div', { class: 'empty' }, h('h2', { text: 'No cleanups yet' }), h('p', { text: 'Everything you remove will be listed here, ready to undo.' })));
      return;
    }
    const tbody = h('tbody');
    for (const s of r.sessions) {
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
            h('span', { class: 'mono', style: { overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }, title: it.display, text: it.display + (it.reason ? `  · ${it.reason}` : '') }))));
        } catch (e) { toast(e.message, true); }
      };
      const acts = h('div', { style: { display: 'flex', gap: '6px', justifyContent: 'flex-end' } },
        h('button', { class: 'btn small', 'aria-expanded': 'false', onclick: (e) => toggle(e.currentTarget) }, 'Details'),
        s.restorable && r.can_restore ? h('button', { class: 'btn small', onclick: () => undoSession(s) }, icon('undo'), 'Undo') : null,
        s.restorable ? h('button', { class: 'btn small ghost', onclick: () => purgeSession(s, r.trash_name) }, 'Purge') : null);
      tbody.append(h('tr', {},
        h('td', { text: new Date(s.started).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }) }),
        h('td', {}, h('span', { class: `risk ${s.mode === 'permanent' ? 'caution' : 'safe'}`, text: s.mode })),
        h('td', { class: 'num', text: fmtCount(s.done) }),
        h('td', { class: 'num', text: fmtBytes(s.bytes) }),
        h('td', { class: 'dim', text: s.scope }),
        h('td', {}, status),
        h('td', {}, acts)), sub);
    }
    mount(wrap, h('table', { class: 'table' },
      h('thead', {}, h('tr', {}, ['When', 'Mode', 'Items', 'Size', 'Scope', 'Status', ''].map((t, i) => h('th', { class: i === 2 || i === 3 ? 'num' : null, text: t })))), tbody));
  }

  async function undoSession(s) {
    const ok = await confirmModal({ title: `Restore ${plural(s.restorable, 'item')} (${fmtBytes(s.restorable_bytes)})?`, body: 'They go back to their original folders. If something now exists there, the item is restored next to it.', confirm: 'Restore' });
    if (!ok) return;
    try {
      const r = await api('POST', '/api/history/undo', { id: s.id });
      toast(r.failed ? `Restored ${r.restored}, ${r.failed} could not be restored` : `Restored ${plural(r.restored, 'item')}`, r.failed > 0);
      renderHistory();
    } catch (e) { toast(e.message, true); }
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
    } catch (e) { toast(e.message, true); }
  }

  // ------------------------------------------------------------ settings

  async function renderSettings() {
    mount($('#view'), h('div', { style: { padding: '60px', textAlign: 'center' } }, h('span', { class: 'spinner' })));
    let st;
    try { st = await api('GET', '/api/settings'); } catch (e) { toast(e.message, true); return; }
    const orig = JSON.stringify(formOf(st));
    const F = formOf(st);
    const i = S.info;
    const saveBar = h('div', { class: 'save-bar' }, h('span', { text: st.first_run ? 'Save to finish setup' : 'Unsaved changes' }),
      st.first_run ? null : h('button', { class: 'btn ghost small', onclick: () => renderSettings() }, 'Discard'),
      h('button', { class: 'btn grad', onclick: save }, st.first_run ? 'Save and start' : 'Save settings'));
    const dirty = () => saveBar.classList.toggle('show', st.first_run || JSON.stringify(F) !== orig);

    const field = (label, hint, control) => h('div', { class: 'field' }, h('div', { class: 'lbl' }, h('b', { text: label }), hint ? h('span', { text: hint }) : null), control);
    const seg = (key, options) => {
      const el = h('div', { class: 'seg', role: 'group' });
      const draw = () => mount(el, ...options.map(([v, l, danger]) => h('button', {
        class: danger ? 'danger' : null, 'aria-pressed': F[key] === v ? 'true' : 'false',
        onclick: () => { F[key] = v; draw(); dirty(); },
      }, l)));
      draw();
      return el;
    };
    const select = (key, options) => {
      if (!options.some(([v]) => String(v) === String(F[key]))) options = [...options, [F[key], String(F[key])]];
      const el = h('select', {}, options.map(([v, l]) => h('option', { value: String(v), text: l })));
      el.value = String(F[key]);
      el.addEventListener('change', () => { F[key] = typeof F[key] === 'number' ? Number(el.value) : el.value; dirty(); });
      return el;
    };
    const check = (key, label) => {
      const el = h('input', { type: 'checkbox', checked: F[key] });
      el.addEventListener('change', () => { F[key] = el.checked; dirty(); });
      return h('label', { style: { display: 'flex', gap: '10px', alignItems: 'center', cursor: 'pointer' } }, el, label);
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

    // scope radio cards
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

    const suggestions = h('div', { style: { display: 'flex', gap: '6px', flexWrap: 'wrap', marginTop: '8px' } });
    let rootsList = null;
    const drawSuggestions = () => mount(suggestions, ...(st.suggested_roots || []).filter((p) => !F.roots.includes(p)).map((p) =>
      h('button', { class: 'btn small ghost', title: 'Found automatically: contains git projects', onclick: () => { F.roots.push(p); rootsList.redraw(); dirty(); } }, icon('plus'), p)));
    rootsList = pathList('roots', { placeholder: 'Add a folder, e.g. ~/code', onChange: drawSuggestions });
    const rootsHost = h('div', {}, rootsList, suggestions);

    // consent
    const consent = h('div');
    const drawConsent = () => {
      if (F.system_scan) {
        mount(consent, h('div', { style: { display: 'flex', gap: '10px', alignItems: 'center', flexWrap: 'wrap' } },
          h('span', { class: 'tag ok', text: st.system_scan_granted_at ? `Allowed since ${st.system_scan_granted_at.slice(0, 10)}` : 'Allowed' }),
          h('button', { class: 'btn small', onclick: () => { F.system_scan = false; F.consent_text = ''; if (F.default_scope === 'system') F.default_scope = 'home'; drawConsent(); drawScopes(); dirty(); } }, 'Revoke')));
      } else {
        const input = h('input', { type: 'text', placeholder: 'scan system', spellcheck: 'false', autocomplete: 'off', 'aria-label': 'Type scan system to allow deep scans' });
        const allow = h('button', { class: 'btn small', disabled: true }, 'Allow');
        input.addEventListener('input', () => { allow.disabled = input.value.trim().toLowerCase() !== 'scan system'; });
        allow.addEventListener('click', () => { F.system_scan = true; F.consent_text = input.value.trim(); drawConsent(); drawScopes(); dirty(); });
        mount(consent, h('div', { class: 'add-row' }, input, allow), h('div', { class: 'faint', style: { fontSize: '12px', marginTop: '4px' }, text: 'Type "scan system" to allow deep scans of every local drive.' }));
      }
    };
    drawConsent();

    // categories
    const catGrid = h('div', { class: 'cat-grid' });
    const drawCats = () => mount(catGrid, ...st.categories.map((c) => {
      const box = h('input', { type: 'checkbox', checked: F.categories.includes(c.id) });
      box.addEventListener('change', () => { box.checked ? F.categories.push(c.id) : F.categories.splice(F.categories.indexOf(c.id), 1); dirty(); });
      return h('label', {}, box, h('span', { text: c.name }), c.detected ? h('span', { class: 'tag ok', text: 'detected' }) : null);
    }));
    drawCats();

    async function save() {
      try {
        const res = await api('POST', '/api/settings', F);
        S.info = await api('GET', '/api/info');
        renderTopbar();
        toast('Settings saved');
        if (st.first_run) go('home'); else { Object.assign(st, res); renderSettings(); }
      } catch (e) { toast(e.message, true); }
    }

    mount($('#view'), 
      st.first_run ? h('div', { class: 'welcome' },
        h('h1', { text: 'Welcome to SmartTrash' }),
        h('p', { class: 'dim', style: { margin: '0 0 12px' }, text: `Detected ${i.os_name} (${i.arch}) and loaded ${i.protected.forbidden + i.protected.restricted + i.protected.anchors} protected system paths. Check these settings, then save to start.` }),
        h('ul', { class: 'promises' }, ['System folders such as /, /System, /usr and C:\\Windows can never be deleted.', 'You are asked before every deletion.', `Items go to the ${i.trash_name} by default, so you can undo.`]
          .map((t) => h('li', {}, icon('check'), h('span', { text: t })))))
        : [h('h1', { text: 'Settings' }), h('p', { class: 'lead' }, 'Saved to ', h('span', { class: 'mono', text: st.config_path }), '. The terminal UI uses the same settings.')],
      h('div', { class: 'settings' },
        h('div', { class: 'card' }, h('h2', { text: 'Where to look' }),
          field('Default scan', 'Used by the terminal UI and smarttrash scan', scopes),
          field('Workspace folders', 'Folders that hold your projects', rootsHost),
          field('Deep scan permission', 'Lets SmartTrash read every local drive', consent)),
        h('div', { class: 'card' }, h('h2', { text: 'Removing' }),
          field('When removing', 'The Trash keeps things recoverable', seg('delete_mode', [['trash', `Move to ${i.trash_name}`], ['permanent', 'Delete permanently', true]])),
          field('Ask me', 'Caution items are always confirmed one at a time', seg('confirm_each', [[true, 'Before every item'], [false, 'Once per batch']]))),
        h('div', { class: 'card' }, h('h2', { text: 'What to show' }),
          field('Project counts as stale after', 'Moderate items in active projects are not pre-selected', select('stale_days', [[7, '7 days'], [14, '14 days'], [30, '30 days'], [60, '60 days'], [90, '90 days']])),
          field('Hide items smaller than', null, select('min_size', [['0', 'Show everything'], ['1MB', '1 MB'], ['10MB', '10 MB'], ['50MB', '50 MB'], ['100MB', '100 MB']])),
          field('Large folder threshold', 'Deep scan reports folders at least this big', select('large_folder_size', [['200MB', '200 MB'], ['500MB', '500 MB'], ['1GB', '1 GB'], ['5GB', '5 GB']])),
          field('Drives', null, check('include_removable', 'Include removable drives')),
          field('Terminal UI', null, check('animations', 'Animations'))),
        h('div', { class: 'card' }, h('h2', {}, 'Ecosystems', h('span', { style: { display: 'flex', gap: '6px' } },
          h('button', { class: 'btn small ghost', onclick: () => { F.categories = st.categories.map((c) => c.id); drawCats(); dirty(); } }, 'All'),
          h('button', { class: 'btn small ghost', onclick: () => { F.categories = []; drawCats(); dirty(); } }, 'None'))),
          h('p', { class: 'dim', style: { marginTop: 0 }, text: 'Every rule checks for evidence, such as a package.json next to node_modules, before offering anything.' }),
          catGrid),
        h('div', { class: 'card' }, h('h2', {}, h('span', { style: { display: 'flex', gap: '8px', alignItems: 'center' } }, icon('lock'), 'Your protected folders')),
          h('p', { class: 'dim', style: { marginTop: 0 }, text: 'SmartTrash never touches these or anything inside them. Built-in system protections cannot be removed.' }),
          pathList('protect', { placeholder: 'Folder to protect, e.g. ~/clients' })),
        h('div', { class: 'card' }, h('h2', { text: 'Excluded paths' }),
          h('p', { class: 'dim', style: { marginTop: 0 }, text: 'Paths you chose to always exclude. Remove one to see it in scans again.' }),
          pathList('exclude', { canAdd: false }))),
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

  // ------------------------------------------------------------ keyboard

  document.addEventListener('keydown', (e) => {
    if ($('#modal-root').children.length) return;
    if (e.key === 'Escape' && S.detailId != null) { closeDetails(); return; }
    if (e.key === '/' && S.view === 'results' && !(e.target instanceof HTMLInputElement)) {
      e.preventDefault();
      document.querySelector('.toolbar input[type="search"]')?.focus();
    }
  });

  // ------------------------------------------------------------ boot

  async function boot() {
    if (!token) { showGate(); return; }
    try {
      S.info = await api('GET', '/api/info');
    } catch (e) {
      if (e.kind !== 'auth') showGate(e.message);
      return;
    }
    renderTopbar();
    let r = { active: false };
    try { r = await api('GET', '/api/scan?since=0'); } catch { /* no scan yet */ }
    if (r.active) ingest(r);
    if (S.info.first_run) go('settings');
    else if (r.active && r.running) { go('scanning'); poll(); }
    else if (r.active && S.items.length) go('results');
    else go('home');
  }

  boot();
})();
