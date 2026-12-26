import { AnimatePresence, animate, motion, useMotionValue, useReducedMotion, useScroll, useSpring, useTransform } from 'motion/react';
import { Fragment, useEffect, useRef, useState } from 'react';
import { Icon } from '../components/Icons';
import { Code, Magnetic, Segmented, Tween } from '../components/ui';
import { Link } from '../router';
import { OS_LIST, useOs, type OS } from '../os';
import { SITE } from '../site';

const QUICK: Record<OS, { lang: string; code: string }> = {
  macos: { lang: 'sh', code: 'git clone https://github.com/avik-root/SmartTrash.git && cd SmartTrash\ngo build -o ~/.local/bin/smarttrash ./cmd/smarttrash && smarttrash' },
  linux: { lang: 'sh', code: 'git clone https://github.com/avik-root/SmartTrash.git && cd SmartTrash\nCGO_ENABLED=0 go build -o ~/.local/bin/smarttrash ./cmd/smarttrash && smarttrash' },
  windows: { lang: 'powershell', code: 'git clone https://github.com/avik-root/SmartTrash.git; cd SmartTrash\ngo build -o "$env:LOCALAPPDATA\\Programs\\smarttrash\\smarttrash.exe" .\\cmd\\smarttrash' },
};

const ROTATE = ['node_modules', '.venv', 'target/', 'DerivedData', '.gradle', '__pycache__', '.next', 'go-build'];

function Words({ text, start = 0, className = '' }: { text: string; start?: number; className?: string }) {
  return (
    <span className={className}>
      {text.split(' ').map((w, i) => (
        <Fragment key={i}><span className="word" style={{ '--i': start + i } as React.CSSProperties}>{w}</span>{' '}</Fragment>
      ))}
    </span>
  );
}

function Rotator() {
  const [i, setI] = useState(0);
  const reduce = useReducedMotion();
  useEffect(() => {
    if (reduce) return;
    const t = setInterval(() => setI((v) => (v + 1) % ROTATE.length), 2200);
    return () => clearInterval(t);
  }, [reduce]);
  return (
    <span className="rotator" aria-live="off">
      <AnimatePresence mode="popLayout" initial={false}>
        <motion.code key={ROTATE[i]} initial={{ y: '100%', opacity: 0, filter: 'blur(4px)' }} animate={{ y: '0%', opacity: 1, filter: 'blur(0px)' }}
          exit={{ y: '-100%', opacity: 0, filter: 'blur(4px)' }} transition={{ duration: 0.45, ease: [0.16, 1, 0.3, 1] }}>
          {ROTATE[i]}
        </motion.code>
      </AnimatePresence>
    </span>
  );
}

export function Hero() {
  const { os, setOs } = useOs();
  const ref = useRef<HTMLElement>(null);
  const { scrollYProgress } = useScroll({ target: ref, offset: ['start start', 'end start'] });
  const yCopy = useTransform(scrollYProgress, [0, 1], ['0%', '18%']);
  const fade = useTransform(scrollYProgress, [0, 0.8], [1, 0]);
  const yCard1 = useTransform(scrollYProgress, [0, 1], [0, -120]);
  const yCard2 = useTransform(scrollYProgress, [0, 1], [0, -60]);
  const yCard3 = useTransform(scrollYProgress, [0, 1], [0, -180]);

  return (
    <section className="hero" ref={ref}
      onPointerMove={(e) => {
        const el = ref.current;
        if (!el || e.pointerType !== 'mouse') return;
        const r = el.getBoundingClientRect();
        el.style.setProperty('--hx', `${e.clientX - r.left}px`);
        el.style.setProperty('--hy', `${e.clientY - r.top}px`);
      }}>
      <div className="hero-bg" aria-hidden="true" data-anim="">
        <div className="aurora"><i className="a1" /><i className="a2" /><i className="a3" /><i className="a4" /></div>
        <div className="grid-bg" />
        <div className="beams"><i /><i /><i /><i /><i /></div>
        <div className="hero-spot" />
        <div className="noise" />
      </div>

      <div className="wrap hero-inner">
        <motion.div className="hero-copy" style={{ y: yCopy, opacity: fade }}>
          <a className="pill in-1" href={SITE.repo} target="_blank" rel="noopener noreferrer">
            <span className="pill-tag">Open source</span>Free, MIT licensed, built by {SITE.author}<Icon name="arrow" size={14} />
          </a>
          <h1 className="hero-title">
            <Words text="Reclaim gigabytes." />
            <br />
            <Words text="Never lose a file." start={2} className="grad-text" />
          </h1>
          <p className="hero-rotate in-3">Safely cleans <Rotator /> and over 120 other kinds of rebuildable junk.</p>
          <p className="hero-sub in-4">
            SmartTrash finds the disk space your tools can rebuild, explains every item and asks before it removes anything.
            Removal goes to the Trash, so you can always undo it.
          </p>
          <div className="hero-cta in-5">
            <Magnetic><Link to="/docs/quick-start" className="btn btn-grad btn-lg">Get started<Icon name="arrow" size={17} /></Link></Magnetic>
            <Magnetic><a className="btn btn-ghost btn-lg" href={SITE.repo} target="_blank" rel="noopener noreferrer"><Icon name="github" />View on GitHub</a></Magnetic>
          </div>
          <div className="quick in-6">
            <Segmented label="Operating system" items={OS_LIST} value={os} onChange={setOs} className="seg-sm" />
            <AnimatePresence mode="wait" initial={false}>
              <motion.div key={os} initial={{ opacity: 0, y: 6 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -6 }} transition={{ duration: 0.2 }}>
                <Code code={QUICK[os].code} lang={QUICK[os].lang} bare />
              </motion.div>
            </AnimatePresence>
          </div>
          <ul className="hero-points in-7">
            <li><Icon name="check" size={15} />Asks before every deletion</li>
            <li><Icon name="check" size={15} />Undo from the Trash</li>
            <li><Icon name="check" size={15} />No network, no telemetry</li>
          </ul>
        </motion.div>

        <div className="hero-visual in-4">
          <Tilt><HeroTerminal /></Tilt>
          <motion.div className="float-card fc1" style={{ y: yCard1 }} aria-hidden="true">
            <span className="fc-ic"><Icon name="undo" size={16} /></span>
            <div><b>Undo any session</b><small><code>smarttrash undo</code></small></div>
          </motion.div>
          <motion.div className="float-card fc2" style={{ y: yCard2 }} aria-hidden="true">
            <div><b>Risk levels</b><small className="chips"><span className="chip safe">safe</span><span className="chip moderate">moderate</span><span className="chip caution">caution</span></small></div>
          </motion.div>
          <motion.div className="float-card fc3" style={{ y: yCard3 }} aria-hidden="true">
            <svg className="gauge" viewBox="0 0 44 44"><circle cx="22" cy="22" r="18" className="ring-track" /><circle cx="22" cy="22" r="18" className="ring-arc" /></svg>
            <div><b>31.2 GB</b><small>you can clean</small></div>
          </motion.div>
        </div>
      </div>

      <a className="scroll-cue in-7" href="#features" aria-label="Scroll to features"><span className="mouse"><i /></span></a>
    </section>
  );
}

/** Tilts its child toward the pointer in 3D. */
function Tilt({ children }: { children: React.ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  const rx = useSpring(useMotionValue(0), { stiffness: 150, damping: 18 });
  const ry = useSpring(useMotionValue(0), { stiffness: 150, damping: 18 });
  const reduce = useReducedMotion();
  return (
    <div className="tilt-wrap" ref={ref}
      onPointerMove={(e) => {
        if (reduce || e.pointerType !== 'mouse' || !ref.current) return;
        const r = ref.current.getBoundingClientRect();
        ry.set(((e.clientX - r.left) / r.width - 0.5) * 10);
        rx.set(-((e.clientY - r.top) / r.height - 0.5) * 8);
      }}
      onPointerLeave={() => { rx.set(0); ry.set(0); }}>
      <motion.div className="tilt" style={{ rotateX: rx, rotateY: ry }}>{children}</motion.div>
    </div>
  );
}

// ------------------------------------------------------------ the live terminal

interface Row { k: 'g' | 'i'; name: string; eco?: string; risk?: 'safe' | 'moderate' | 'caution' | 'view'; size: string; gb?: number; mark?: 'all' | 'some' | 'view'; age?: string; on?: boolean }
const ROWS: Row[] = [
  { k: 'g', name: '~/code/shop-api', size: '2.4 GB', mark: 'some', age: '3mo ago' },
  { k: 'i', name: 'dist', eco: 'JavaScript', risk: 'safe', size: '310 MB', on: true },
  { k: 'i', name: 'node_modules', eco: 'JavaScript', risk: 'moderate', size: '1.9 GB', gb: 1.9 },
  { k: 'g', name: 'Developer caches', size: '14.1 GB', mark: 'all' },
  { k: 'i', name: '~/.npm/_cacache', eco: 'Cache', risk: 'safe', size: '11.7 GB', on: true },
  { k: 'i', name: 'go-build cache', eco: 'Go', risk: 'safe', size: '1.8 GB', on: true },
  { k: 'g', name: 'High-storage folders', size: '74.1 GB', mark: 'view' },
  { k: 'i', name: 'CoreSimulator/Devices', eco: 'view only', risk: 'view', size: '11.2 GB' },
];
const CMD = 'smarttrash';

type Phase = 'type' | 'boot' | 'scan' | 'results' | 'confirm' | 'moved';
interface TState { typed: number; phase: Phase; progress: number; shown: number; cursor: number; nm: boolean; answer: boolean }
const START: TState = { typed: 0, phase: 'type', progress: 0, shown: 0, cursor: -1, nm: false, answer: false };
const FINAL: TState = { typed: CMD.length, phase: 'results', progress: 1, shown: ROWS.length, cursor: -1, nm: false, answer: false };

function HeroTerminal() {
  const [s, setS] = useState<TState>(START);
  const ref = useRef<HTMLDivElement>(null);
  const visible = useRef(true);
  const reduce = useReducedMotion();

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const io = new IntersectionObserver(([e]) => { visible.current = e.isIntersecting; });
    io.observe(el);
    return () => io.disconnect();
  }, []);

  useEffect(() => {
    if (reduce) { setS(FINAL); return; }
    let dead = false;
    const wait = (ms: number) => new Promise<void>((res) => {
      let left = ms;
      const tick = () => {
        if (dead) return;
        if (visible.current && !document.hidden) left -= 50;
        if (left <= 0) res(); else setTimeout(tick, 50);
      };
      setTimeout(tick, 50);
    });
    const set = (p: Partial<TState>) => { if (!dead) setS((v) => ({ ...v, ...p })); };
    (async () => {
      await wait(900);
      while (!dead) {
        set(START);
        await wait(400);
        for (let i = 1; i <= CMD.length; i++) { set({ typed: i }); await wait(65 + Math.random() * 45); }
        await wait(350); set({ phase: 'boot' });
        await wait(550); set({ phase: 'scan' });
        await new Promise<void>((res) => {
          const c = animate(0, 1, { duration: 1.9, ease: [0.4, 0, 0.2, 1], onUpdate: (p) => set({ progress: p }), onComplete: res });
          const stop = setInterval(() => { if (dead) { c.stop(); clearInterval(stop); res(); } }, 200);
          void c.then(() => clearInterval(stop));
        });
        set({ phase: 'results' });
        for (let i = 1; i <= ROWS.length; i++) { set({ shown: i }); await wait(85); }
        await wait(900); set({ cursor: 1 });
        await wait(420); set({ cursor: 2 });
        await wait(520); set({ nm: true });
        await wait(1100); set({ phase: 'confirm' });
        await wait(1000); set({ answer: true });
        await wait(450); set({ phase: 'moved' });
        await wait(3600);
      }
    })();
    return () => { dead = true; };
  }, [reduce]);

  const selCount = 41 + (s.nm ? 1 : 0);
  const selGb = 22.9 + (s.nm ? 1.9 : 0);
  const scanned = Math.round(s.progress * 12480);
  const found = s.progress * 31.2;
  const pastScan = s.phase === 'results' || s.phase === 'confirm' || s.phase === 'moved';

  return (
    <div className="term hero-term" ref={ref} role="img" aria-label="SmartTrash terminal UI: a scan finds 97 items worth 31.2 GB, you select node_modules and confirm, and it moves to the Trash">
      <div className="term-bar"><i /><i /><i /><span>smarttrash · ~/code</span><em className="live"><b />live</em></div>
      <div className="term-body" aria-hidden="true">
        <div className="ln"><span className="t-prompt">~/code</span><span className="t-dim"> › </span>{CMD.slice(0, s.typed)}{s.phase === 'type' && <span className="caret" />}</div>
        {s.phase !== 'type' && (
          <motion.div className="ln" initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
            <span className="t-grad">SmartTrash</span><span className="t-dim"> 1.0 · macOS · arm64 · asks before every deletion</span>
          </motion.div>
        )}
        {s.phase === 'scan' && (
          <div className="ln scanline">
            <span className="spin" /> Scanning <span className="t-b">~/code</span>
            <span className="bar"><i style={{ width: `${s.progress * 100}%` }} /></span>
            <span className="t-dim">{scanned.toLocaleString('en-US')} files · </span><span className="t-b">{found.toFixed(1)} GB</span>
          </div>
        )}
        {pastScan && (
          <motion.div className="ln" initial={{ opacity: 0, y: 4 }} animate={{ opacity: 1, y: 0 }}>
            <span className="t-safe">✓ Scan complete</span><span className="t-dim"> · 97 items · </span><span className="t-b">31.2 GB</span><span className="t-dim"> you can clean</span>
          </motion.div>
        )}
        <div className="rows">
          {pastScan && ROWS.slice(0, s.shown).map((r, i) => {
            const on = r.on || (r.name === 'node_modules' && s.nm);
            const mark = r.k === 'g' ? (r.mark === 'view' ? '-' : r.mark === 'all' ? '✓' : (s.nm ? '✓' : '■')) : r.risk === 'view' ? '-' : on ? '✓' : ' ';
            return (
              <motion.div key={r.name} className={`row ${r.k === 'g' ? 'grp' : 'item'} ${s.cursor === i ? 'cur' : ''}`}
                initial={{ opacity: 0, x: -8 }} animate={{ opacity: 1, x: 0 }} transition={{ duration: 0.25 }}>
                {r.k === 'g' && <span className="t-dim tw">▾</span>}
                <span className={`cb ${mark === '✓' ? 'on' : ''} ${mark === '■' ? 'part' : ''}`}>[{mark}]</span>
                <span className={`nm ${r.k === 'g' ? 't-b' : ''}`}>{r.name}{r.mark === 'view' && <span className="t-faint"> (view only)</span>}</span>
                {r.eco && <span className="eco t-dim">{r.eco}</span>}
                {r.risk && r.risk !== 'view' && <span className={`rk t-${r.risk}`}>{r.risk}</span>}
                <span className="sz">{r.size}</span>
                {r.age && <span className="age t-faint">{r.age}</span>}
              </motion.div>
            );
          })}
        </div>
        {pastScan && s.shown === ROWS.length && (
          <motion.div className="ln foot" initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
            <span className="t-b">Selected <Tween value={selCount} format={(v) => String(Math.round(v))} /> · <Tween value={selGb} format={(v) => `${v.toFixed(1)} GB`} /></span>
            <span className="t-faint hints">space select · / filter · enter clean</span>
          </motion.div>
        )}
        <AnimatePresence>
          {(s.phase === 'confirm' || s.phase === 'moved') && (
            <motion.div className="confirm" initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0 }} transition={{ duration: 0.25 }}>
              <div className="ln">Move <span className="t-b">node_modules</span> <span className="t-dim">(1.9 GB)</span> to the Trash? <span className="t-acc">[y/n]</span> {s.answer ? <span className="t-b">y</span> : <span className="caret" />}</div>
              {s.phase === 'moved' && (
                <motion.div className="ln" initial={{ opacity: 0, x: -6 }} animate={{ opacity: 1, x: 0 }}>
                  <span className="t-safe">✓ Moved to Trash</span><span className="t-dim"> · journaled · </span><span className="t-cyan">smarttrash undo</span><span className="t-dim"> restores it</span>
                </motion.div>
              )}
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </div>
  );
}
