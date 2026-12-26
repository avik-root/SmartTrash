import { AnimatePresence, motion, useInView, useReducedMotion } from 'motion/react';
import { useEffect, useRef, useState } from 'react';
import { Icon, type IconName } from '../components/Icons';
import { EASE_OUT, Reveal, SectionHead } from '../components/ui';

const STEPS: { icon: IconName; title: string; text: string; ph: string }[] = [
  { icon: 'key', title: 'Your password', text: 'Your computer account password, checked by the operating system and never stored.', ph: 'Account password' },
  { icon: 'type', title: 'Type the name', text: 'The exact name of the item, so a confirmation cannot happen on autopilot.', ph: 'Type: Archives' },
  { icon: 'calc', title: 'Solve the check', text: 'A short arithmetic question. A wrong answer gets a new one; three misses start over.', ph: '7 × 8 + 13 = ?' },
];
const FILL = ['••••••••••', 'Archives', '69'];

export function ThreeChecks() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref, { once: true, margin: '0px 0px -20% 0px' });
  const reduce = useReducedMotion();
  const [step, setStep] = useState(-1); // the step being typed; 3 means all passed
  const [typed, setTyped] = useState(0);
  const [run, setRun] = useState(0);

  useEffect(() => {
    if (!inView) return;
    if (reduce) { setStep(3); return; }
    let dead = false;
    const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));
    (async () => {
      setStep(-1); setTyped(0);
      await sleep(400);
      for (let s = 0; s < 3 && !dead; s++) {
        setStep(s); setTyped(0);
        for (let i = 1; i <= FILL[s].length && !dead; i++) { setTyped(i); await sleep(s === 0 ? 70 : 110); }
        await sleep(550);
      }
      if (!dead) setStep(3);
    })();
    return () => { dead = true; };
  }, [inView, run, reduce]);

  return (
    <section className="section" id="confirm">
      <div className="wrap">
        <SectionHead eyebrow="High-risk items" title={<>Three checks before anything<br />irreplaceable goes.</>}
          lead="Items rated caution, such as Xcode archives or old installers, can be costly to get back. Each one needs three separate confirmations, in the terminal UI and in the web UI, where the server checks all of them." />
        <div className="c3-wrap" ref={ref}>
          <div className="c3-line" aria-hidden="true"><motion.i animate={{ scaleX: Math.max(0, Math.min(3, step)) / 3 }} transition={{ duration: 0.6, ease: EASE_OUT }} /></div>
          <div className="confirm3">
            {STEPS.map((s, i) => {
              const state = step > i ? 'done' : step === i ? 'active' : 'idle';
              const text = step > i ? FILL[i] : step === i ? FILL[i].slice(0, typed) : '';
              return (
                <Reveal key={s.title} delay={i * 0.1} className={`c3 ${state}`}>
                  <div className="c3-top">
                    <span className="c3-ic"><Icon name={s.icon} size={20} /></span>
                    <span className="num">Step {i + 1}</span>
                    <AnimatePresence>{state === 'done' && (
                      <motion.span className="ok" initial={{ scale: 0, rotate: -45 }} animate={{ scale: 1, rotate: 0 }} exit={{ scale: 0 }} transition={{ type: 'spring', stiffness: 400, damping: 16 }}>
                        <Icon name="check" size={14} strokeWidth={3} />
                      </motion.span>
                    )}</AnimatePresence>
                  </div>
                  <h3>{s.title}</h3>
                  <p>{s.text}</p>
                  <div className="field" aria-hidden="true">
                    {text ? <span className="val">{i === 2 ? <><span className="ph-q">7 × 8 + 13 = </span>{text}</> : text}</span> : <span className="ph">{s.ph}</span>}
                    {state === 'active' && <span className="caret" />}
                  </div>
                </Reveal>
              );
            })}
          </div>
          <div className="c3-result" aria-live="polite">
            <AnimatePresence>{step === 3 && (
              <motion.div className="c3-done" initial={{ opacity: 0, y: 12, scale: 0.96 }} animate={{ opacity: 1, y: 0, scale: 1 }} exit={{ opacity: 0 }} transition={{ duration: 0.45, ease: EASE_OUT }}>
                <Icon name="trash" size={16} /><span>All three checks passed. <b>Archives</b> moved to the Trash.</span>
                <button type="button" className="replay" onClick={() => setRun((r) => r + 1)}><Icon name="undo" size={14} />Replay</button>
              </motion.div>
            )}</AnimatePresence>
          </div>
        </div>
      </div>
    </section>
  );
}
