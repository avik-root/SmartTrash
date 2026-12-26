import { motion, useInView, useMotionValueEvent, useScroll } from 'motion/react';
import { useRef, useState } from 'react';
import { Icon } from '../components/Icons';
import { EASE_OUT, Reveal, SectionHead } from '../components/ui';

const LAYERS = [
  ['Platform identification', 'OS, version, architecture and mount points are detected first. An unverifiable system runs read-only.'],
  ['Compiled-in protected paths', 'Forbidden, restricted and anchor tiers for each OS. Configuration can add protections but cannot remove them.'],
  ['Structural rules', 'Mount points, drive roots, shallow paths and version-control folders are never deletable.'],
  ['Evidence and git state', 'Marker files must exist, and git ls-files keeps tracked files out of every list.'],
  ['Per-folder opt-out', 'Drop a .smarttrashkeep file in any folder to exclude it and everything inside.'],
  ['Consent', 'Whole-system scans need a typed grant. Every removal is confirmed, and high-risk items need three checks.'],
  ['Revalidation before removal', 'The path must not have become a symlink, must be the same filesystem object, and must still match its rule.'],
  ['Reversible removal and journal', 'Items go to the native Trash. An append-only journal keeps undo and purge accurate, even after a crash.'],
];

const PROTECTED = [
  ['/System, /usr, /bin', 'forbidden', 't0'], ['C:\\Windows, Program Files', 'forbidden', 't0'], ['~/.ssh, keychains, cloud drives', 'forbidden', 't0'],
  ['~/Library, AppData, /tmp', 'restricted', 't1'], ['~, Desktop, Documents', 'anchor', 't2'],
];

function Layer({ i, lit }: { i: number; lit: boolean }) {
  const ref = useRef<HTMLLIElement>(null);
  const seen = useInView(ref, { once: true, margin: '0px 0px -10% 0px' });
  return (
    <motion.li ref={ref} className={`layer ${lit ? 'lit' : ''}`} initial={{ opacity: 0, x: -16 }} animate={seen ? { opacity: 1, x: 0 } : undefined} transition={{ duration: 0.5, ease: EASE_OUT }}>
      <span className="n">{String(i + 1).padStart(2, '0')}</span>
      <div><b>{LAYERS[i][0]}</b><p>{LAYERS[i][1]}</p></div>
      <span className="layer-ok"><Icon name="check" size={14} strokeWidth={2.6} /></span>
    </motion.li>
  );
}

export function Safety() {
  const ref = useRef<HTMLOListElement>(null);
  const [passed, setPassed] = useState(0);
  const { scrollYProgress } = useScroll({ target: ref, offset: ['start 70%', 'end 55%'] });
  useMotionValueEvent(scrollYProgress, 'change', (p) => setPassed(Math.max(0, Math.min(8, Math.round(p * 8)))));
  const done = passed >= 8;
  return (
    <section className="section" id="safety">
      <div className="wrap">
        <SectionHead eyebrow="Safety model" title={<>Eight layers between you<br />and a bad day.</>}
          lead="An item must pass every layer twice: once when it is found, and again just before it is removed." />
        <div className="safety-grid">
          <ol className="layers" ref={ref}>{LAYERS.map((_, i) => <Layer key={i} i={i} lit={i < passed} />)}</ol>
          <div className="safety-side">
            <div className="shield-vis" aria-hidden="true">
              <svg viewBox="0 0 360 360">
                {LAYERS.map((_, i) => {
                  const r = 168 - i * 17;
                  return <circle key={i} cx="180" cy="180" r={r} className={`ring ${i < passed ? 'on' : ''}`} style={{ '--i': i } as React.CSSProperties} />;
                })}
                <circle cx="180" cy="180" r="168" className="ring-scan" />
              </svg>
              <div className={`shield-core ${done ? 'done' : ''}`}>
                <Icon name={done ? 'check' : 'shield'} size={30} />
                <b>{done ? 'Cleared' : `${passed} / 8`}</b>
                <small>{done ? 'moved to Trash' : 'layers passed'}</small>
              </div>
              <span className="shield-item"><Icon name="folder" size={13} />~/code/shop-api/node_modules</span>
            </div>
            <Reveal className="card protected">
              <span className="f-icon"><Icon name="lock" size={20} /></span>
              <h3>Never touched, on any setting</h3>
              <p>A few examples from the built-in tables. Run <code>smarttrash protect list</code> for the full list on your OS.</p>
              <ul className="prot-list">
                {PROTECTED.map(([p, t, c]) => <li key={p}><span>{p}</span><span className={`tier ${c}`}>{t}</span></li>)}
              </ul>
            </Reveal>
          </div>
        </div>
      </div>
    </section>
  );
}
