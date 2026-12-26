import { AnimatePresence, motion } from 'motion/react';
import { useMemo, useState } from 'react';
import { Icon, Logo } from '../components/Icons';
import { EASE_OUT, Reveal, SectionHead, Segmented, Tween } from '../components/ui';

type Tab = 'web' | 'tui' | 'cli';
type Risk = 'safe' | 'moderate' | 'caution' | 'view';
interface Tile { name: string; path: string; gb: number; risk: Risk; area: string }

// A 12 x 6 grid, laid out by hand to read like a squarified treemap.
const TILES: Tile[] = [
  { name: '_cacache', path: '~/.npm/_cacache', gb: 11.7, risk: 'safe', area: '1 / 1 / 5 / 6' },
  { name: 'DerivedData', path: '~/Library/Developer/Xcode/DerivedData', gb: 6.2, risk: 'safe', area: '1 / 6 / 4 / 10' },
  { name: 'Simulators', path: '~/Library/Developer/CoreSimulator', gb: 11.2, risk: 'view', area: '1 / 10 / 5 / 13' },
  { name: 'go-build', path: '~/Library/Caches/go-build', gb: 1.8, risk: 'safe', area: '4 / 6 / 5 / 8' },
  { name: '.gradle', path: '~/.gradle/caches', gb: 0.9, risk: 'safe', area: '4 / 8 / 5 / 10' },
  { name: 'Xcode_16.dmg', path: '~/Downloads/Xcode_16.dmg', gb: 2.4, risk: 'caution', area: '5 / 1 / 7 / 4' },
  { name: 'target', path: '~/code/engine/target', gb: 2.1, risk: 'safe', area: '5 / 4 / 7 / 7' },
  { name: 'node_modules', path: '~/code/shop-api/node_modules', gb: 1.9, risk: 'moderate', area: '5 / 7 / 7 / 10' },
  { name: '.venv', path: '~/code/ml-notebooks/.venv', gb: 1.2, risk: 'moderate', area: '5 / 10 / 6 / 13' },
  { name: 'Pods', path: '~/code/ios-app/Pods', gb: 0.7, risk: 'moderate', area: '6 / 10 / 7 / 13' },
];
const START = new Set(['_cacache', 'DerivedData', 'go-build', '.gradle']);
const ECO = [['JavaScript', 15.3], ['Swift / Xcode', 6.9], ['Rust', 2.1], ['Go', 1.8], ['Python', 1.2]] as const;

function WebMock() {
  const [sel, setSel] = useState<Set<string>>(START);
  const [hover, setHover] = useState<string | null>(null);
  const picked = TILES.filter((t) => sel.has(t.name));
  const gb = picked.reduce((a, t) => a + t.gb, 0);
  const toggle = (t: Tile) => {
    if (t.risk === 'view') return;
    setSel((s) => { const n = new Set(s); if (n.has(t.name)) n.delete(t.name); else n.add(t.name); return n; });
  };
  const rows = useMemo(() => [...TILES].filter((t) => t.risk !== 'view').sort((a, b) => b.gb - a.gb).slice(0, 5), []);
  return (
    <div className="browser">
      <div className="browser-bar"><i /><i /><i /><span className="url"><Icon name="lock" size={12} />127.0.0.1:47811 · SmartTrash</span></div>
      <div className="app-mock">
        <aside className="app-side" aria-hidden="true">
          <div className="brand"><Logo size={20} />SmartTrash</div>
          <span className="nv">Overview</span>
          <span className="nv on">Results <b>97</b></span>
          <span className="nv">History</span>
          <span className="nv">Settings</span>
          <span className="side-k">System</span>
          <span className="st"><i />macOS 15 · arm64</span>
          <span className="st"><i />Signed in</span>
          <span className="credit">Built by <b>itsavik</b></span>
        </aside>
        <div className="app-main">
          <div className="app-sum">
            <div><small>Reclaimable</small><span className="big">31.2 GB</span></div>
            <div><small>Items</small><span className="big">97</span></div>
            <div className="selv"><small>Selection</small><span><Tween value={picked.length} format={(v) => String(Math.round(v))} /> selected · <Tween value={gb} format={(v) => `${v.toFixed(1)} GB`} /></span></div>
            <span className="go">Review and clean<Icon name="arrow" size={13} /></span>
          </div>
          <div className="app-viz">
            <div className="tm" role="group" aria-label="Treemap of reclaimable space. Select tiles to change the selection.">
              {TILES.map((t, i) => (
                <motion.button type="button" key={t.name} className={`tile ${t.risk} ${sel.has(t.name) ? 'on' : ''} ${hover === t.name ? 'hov' : ''}`}
                  style={{ gridArea: t.area }} aria-pressed={t.risk === 'view' ? undefined : sel.has(t.name)} disabled={t.risk === 'view'}
                  title={`${t.path} · ${t.gb} GB${t.risk === 'view' ? ' · view only' : ''}`}
                  initial={{ opacity: 0, scale: 0.85 }} whileInView={{ opacity: 1, scale: 1 }} viewport={{ once: true }}
                  transition={{ duration: 0.5, delay: 0.05 * i, ease: EASE_OUT }} whileHover={{ scale: t.risk === 'view' ? 1 : 1.02 }} whileTap={{ scale: 0.97 }}
                  onClick={() => toggle(t)} onPointerEnter={() => setHover(t.name)} onPointerLeave={() => setHover(null)}>
                  <b>{t.name}</b><span>{t.risk === 'view' ? 'view only' : `${t.gb} GB`}</span>
                  {sel.has(t.name) && <motion.i className="tick" initial={{ scale: 0 }} animate={{ scale: 1 }}><Icon name="check" size={11} strokeWidth={3} /></motion.i>}
                </motion.button>
              ))}
            </div>
            <div className="app-bars">
              <span className="k">By ecosystem</span>
              {ECO.map(([n, v], i) => (
                <div key={n}>{n}<b>{v} GB</b>
                  <motion.u initial={{ scaleX: 0 }} whileInView={{ scaleX: v / 15.3 }} viewport={{ once: true }} transition={{ duration: 0.9, delay: 0.3 + i * 0.08, ease: EASE_OUT }} />
                </div>
              ))}
            </div>
          </div>
          <div className="app-rows">
            {rows.map((t) => (
              <button type="button" key={t.name} className={`${hover === t.name ? 'hov' : ''}`} onClick={() => toggle(t)}
                onPointerEnter={() => setHover(t.name)} onPointerLeave={() => setHover(null)} aria-pressed={sel.has(t.name)}>
                <span className={`cb ${sel.has(t.name) ? 'on' : ''}`}>{sel.has(t.name) && <Icon name="check" size={11} strokeWidth={3} />}</span>
                <span className="p"><b>{t.name}</b>{t.path}</span>
                <span className="rk"><span className={`risk ${t.risk}`}>{t.risk}</span></span>
                <span className="sz">{t.gb} GB</span>
              </button>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

function TuiMock() {
  return (
    <div className="term wide" role="img" aria-label="SmartTrash terminal UI results screen">
      <div className="term-bar"><i /><i /><i /><span>smarttrash</span></div>
      <div className="term-body tui" aria-hidden="true" data-anim="">
        <div className="ln head"><span><span className="t-grad">SmartTrash</span> <span className="t-dim">›</span> Results</span><span className="t-dim">97 items · 31.2 GB</span></div>
        {[
          ['g', '■', '~/code/shop-api (3)', '', '', '2.4 GB', 14],
          ['i', '✓', 'dist', 'JavaScript', 'safe', '310 MB', 2],
          ['i', ' ', 'node_modules', 'JavaScript', 'moderate', '1.9 GB', 12],
          ['g', '✓', 'Developer caches (6)', '', '', '14.1 GB', 16],
          ['i', '✓', '~/.npm/_cacache', 'Cache', 'safe', '11.7 GB', 13],
          ['i', '✓', 'go-build cache', 'Go', 'safe', '1.8 GB', 3],
          ['g', '-', 'High-storage folders (view only)', '', '', '74.1 GB', 0],
        ].map(([k, m, n, e, r, s, w], i) => (
          <div key={i} className={`ln trow ${k === 'g' ? 'grp' : ''}`} style={{ '--row': i } as React.CSSProperties}>
            <span className="cbx">{k === 'g' && <span className="t-dim">▾ </span>}[<span className={m === '✓' ? 't-safe' : m === '■' ? 't-acc' : ''}>{m}</span>]</span>
            <span className={k === 'g' ? 't-b nm' : 'nm'}>{n}</span>
            <span className="t-dim eco">{e}</span>
            <span className={`t-${r} rk`}>{r}</span>
            <span className="sz">{s}</span>
            <span className="t-acc barc">{'█'.repeat(Number(w))}</span>
          </div>
        ))}
        <div className="ln detail"><span className="t-dim">dist · JavaScript build output · git-ignored · rebuild with</span> <span className="t-cyan">npm run build</span></div>
        <div className="ln"><span className="t-b">Selected 41 · 22.9 GB</span>   <span className="t-faint">space select · / filter · s sort · tab group · enter clean</span></div>
      </div>
    </div>
  );
}

function CliMock() {
  const lines: [string, React.ReactNode][] = [
    ['cmd', 'smarttrash scan ~/code'],
    ['out', 'SmartTrash · Folder (~/code)'],
    ['out', <><span className="t-safe">safe    </span>    1.1 GB  .next          ~/code/storefront/.next</>],
    ['out', <><span className="t-moderate">moderate</span>    530 MB  .venv          ~/code/ml-notebooks/.venv</>],
    ['out', <><span className="t-moderate">moderate</span>    478 MB  node_modules   ~/code/storefront/node_modules</>],
    ['gap', ''],
    ['cmd', <>smarttrash scan ~/code --json | jq <span className="t-moderate">'.totals'</span></>],
    ['out', <>{'{ '}<span className="t-cyan">"items"</span>: 26, <span className="t-cyan">"reclaimable_bytes"</span>: 4043038720 {'}'}</>],
    ['gap', ''],
    ['cmd', 'smarttrash protect check /usr/bin'],
    ['out', <>Verdict:   <span className="t-caution">PROTECTED</span>  inside forbidden zone: macOS system</>],
  ];
  return (
    <div className="term wide" role="img" aria-label="SmartTrash command line examples">
      <div className="term-bar"><i /><i /><i /><span>zsh</span></div>
      <motion.div className="term-body cli" aria-hidden="true" initial="hidden" animate="show" variants={{ hidden: {}, show: { transition: { staggerChildren: 0.09 } } }}>
        {lines.map(([k, t], i) => (
          <motion.div key={i} className={`ln ${k}`} variants={{ hidden: { opacity: 0, x: -6 }, show: { opacity: 1, x: 0 } }}>
            {k === 'cmd' && <><span className="t-prompt">~/code</span><span className="t-dim"> › </span></>}{t}
          </motion.div>
        ))}
      </motion.div>
    </div>
  );
}

const TABS: { id: Tab; label: React.ReactNode }[] = [
  { id: 'web', label: <><Icon name="globe" size={15} />Web UI</> },
  { id: 'tui', label: <><Icon name="terminal" size={15} />Terminal UI</> },
  { id: 'cli', label: <><Icon name="code" size={15} />CLI and JSON</> },
];

export function Interfaces() {
  const [tab, setTab] = useState<Tab>('web');
  return (
    <section className="section" id="interfaces">
      <div className="wrap">
        <SectionHead eyebrow="Interfaces" title="Work the way you like."
          lead="Use the keyboard in the terminal, explore visually in the browser, or script it. Every interface asks before it deletes." />
        <Reveal className="showcase">
          <div className="center"><Segmented label="Interface" items={TABS} value={tab} onChange={setTab} /></div>
          <div className="showcase-stage">
            <div className="stage-glow" aria-hidden="true" />
            <AnimatePresence mode="wait" initial={false}>
              <motion.div key={tab} role="tabpanel" initial={{ opacity: 0, y: 18, scale: 0.985 }} animate={{ opacity: 1, y: 0, scale: 1 }}
                exit={{ opacity: 0, y: -12, scale: 0.985 }} transition={{ duration: 0.35, ease: EASE_OUT }}>
                {tab === 'web' ? <WebMock /> : tab === 'tui' ? <TuiMock /> : <CliMock />}
              </motion.div>
            </AnimatePresence>
          </div>
          {tab === 'web' && <p className="showcase-hint">Click the tiles: the selection updates like the real web UI.</p>}
        </Reveal>
      </div>
    </section>
  );
}
