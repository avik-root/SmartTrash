import { AnimatePresence, motion, useInView, useScroll, useSpring } from 'motion/react';
import { useEffect, useRef, useState } from 'react';
import { Icon, type IconName } from '../components/Icons';
import { EASE_OUT, SectionHead } from '../components/ui';

const STEPS: { title: string; icon: IconName; text: string }[] = [
  { title: 'Identify', icon: 'cpu', text: 'SmartTrash detects your OS, version, drives and mount points, then loads the protection tables for that exact system.' },
  { title: 'Scan', icon: 'scan', text: 'A concurrent walker checks your workspace against the rules. It accounts for hard links and overlaps and streams results as it goes.' },
  { title: 'Review', icon: 'eye', text: 'Results are grouped by project or ecosystem, with size, risk level, last activity and the command that rebuilds each item.' },
  { title: 'Confirm', icon: 'check', text: 'You approve each item. The guard runs again just before each one is moved to the Trash, and the session is journaled for undo.' },
];

const list = { hidden: {}, show: { transition: { staggerChildren: 0.12, delayChildren: 0.1 } } };
const li = { hidden: { opacity: 0, x: -10 }, show: { opacity: 1, x: 0, transition: { duration: 0.4, ease: EASE_OUT } } };

function Identify() {
  return (
    <motion.ul className="vis-kv" variants={list} initial="hidden" animate="show">
      {[['System', 'macOS 15.2 (24C101)'], ['Architecture', 'arm64'], ['Volumes', '2 · APFS'], ['Protection', 'forbidden, restricted, anchors'], ['Mode', 'removal enabled']].map(([k, v], i) => (
        <motion.li key={k} variants={li}><span>{k}</span><b className={i === 4 ? 't-safe' : ''}>{v}</b>{i === 4 && <Icon name="check" size={14} className="t-safe" />}</motion.li>
      ))}
    </motion.ul>
  );
}

function Scan() {
  const finds = [['node_modules', '1.9 GB', 'moderate'], ['.next/cache', '1.1 GB', 'safe'], ['target', '2.1 GB', 'safe'], ['.venv', '530 MB', 'moderate'], ['__pycache__', '48 MB', 'safe']];
  return (
    <div className="vis-scan">
      <div className="vs-head"><span className="spin" />Scanning <b>~/code</b><span className="vs-n">12,480 files</span></div>
      <div className="vs-bar"><i /></div>
      <motion.ul variants={list} initial="hidden" animate="show">
        {finds.map(([n, s, r]) => <motion.li key={n} variants={li}><span className={`dot ${r}`} />{n}<b>{s}</b></motion.li>)}
      </motion.ul>
    </div>
  );
}

function Review() {
  return (
    <motion.div className="vis-review" variants={list} initial="hidden" animate="show">
      <motion.div variants={li} className="vr-group"><Icon name="folder" size={14} /><b>~/code/storefront</b><span>3 items · 1.6 GB</span></motion.div>
      {[['.next', 'safe', '1.1 GB', 'npm run build'], ['node_modules', 'moderate', '478 MB', 'npm install'], ['coverage', 'safe', '22 MB', 'npm test']].map(([n, r, s, cmd]) => (
        <motion.div key={n} variants={li} className="vr-row"><span className={`risk ${r}`}>{r}</span><b>{n}</b><span className="vr-cmd">rebuild: <code>{cmd}</code></span><span className="vr-s">{s}</span></motion.div>
      ))}
    </motion.div>
  );
}

function Confirm() {
  return (
    <motion.div className="vis-confirm" variants={list} initial="hidden" animate="show">
      <motion.div variants={li} className="vc-q">Move <b>.next</b> (1.1 GB) to the Trash? <kbd>y</kbd></motion.div>
      <motion.div variants={li} className="vc-step"><Icon name="shield" size={14} />Guard re-checked: same inode, not a symlink, markers present</motion.div>
      <motion.div variants={li} className="vc-step ok"><Icon name="trash" size={14} />Moved to Trash · journal entry written</motion.div>
      <motion.div variants={li} className="vc-undo"><code>smarttrash undo</code> restores the whole session</motion.div>
    </motion.div>
  );
}

const VIS = [Identify, Scan, Review, Confirm];

function Step({ i, active, onActive }: { i: number; active: boolean; onActive: (i: number) => void }) {
  const ref = useRef<HTMLLIElement>(null);
  const inView = useInView(ref, { margin: '-45% 0px -45% 0px' });
  useEffect(() => { if (inView) onActive(i); }, [inView, i, onActive]);
  const s = STEPS[i];
  const V = VIS[i];
  return (
    <li ref={ref} className={`how-step ${active ? 'on' : ''}`}>
      <span className="how-n"><Icon name={s.icon} size={18} /></span>
      <div>
        <span className="how-k">Step {i + 1}</span>
        <h3>{s.title}</h3>
        <p>{s.text}</p>
        <div className="how-vis-inline" aria-hidden="true">{active && <V />}</div>
      </div>
    </li>
  );
}

export function HowItWorks() {
  const [active, setActive] = useState(0);
  const ref = useRef<HTMLOListElement>(null);
  const { scrollYProgress } = useScroll({ target: ref, offset: ['start 60%', 'end 50%'] });
  const fill = useSpring(scrollYProgress, { stiffness: 120, damping: 24 });
  const V = VIS[active];
  return (
    <section className="section" id="how">
      <div className="wrap">
        <SectionHead eyebrow="How it works" title={<>From full disk to free space<br />in four deliberate steps.</>}
          lead="No one-click “clean everything” button. You see what each item is and why it matched before you decide." />
        <div className="how">
          <ol className="how-steps" ref={ref}>
            <span className="how-rail" aria-hidden="true"><motion.i style={{ scaleY: fill }} /></span>
            {STEPS.map((_, i) => <Step key={i} i={i} active={active === i} onActive={setActive} />)}
          </ol>
          <div className="how-sticky" aria-hidden="true">
            <div className="how-panel">
              <div className="how-panel-bar"><i /><i /><i /><span>{STEPS[active].title.toLowerCase()}</span>
                <span className="how-dots">{STEPS.map((_, i) => <b key={i} className={i <= active ? 'on' : ''} />)}</span></div>
              <AnimatePresence mode="wait">
                <motion.div key={active} className="how-panel-body" initial={{ opacity: 0, y: 14, filter: 'blur(4px)' }} animate={{ opacity: 1, y: 0, filter: 'blur(0px)' }}
                  exit={{ opacity: 0, y: -10, filter: 'blur(4px)' }} transition={{ duration: 0.35, ease: EASE_OUT }}>
                  <V />
                </motion.div>
              </AnimatePresence>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
