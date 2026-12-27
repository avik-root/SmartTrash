// Shared motion primitives. Timings follow the UI UX Pro Max motion table:
// hover 150-300ms, scroll reveals 400-600ms with an 8-16px rise, list
// staggers of 20-40ms, page transitions 200-300ms.
import {
  AnimatePresence, animate, motion, useInView, useMotionValue, useReducedMotion, useSpring,
  type HTMLMotionProps, type Variants,
} from 'motion/react';
import { useEffect, useId, useRef, useState, type CSSProperties, type KeyboardEvent, type ReactNode } from 'react';
import { codeBlockHTML, highlight, LANG_LABEL } from '../lib/highlight';
import { Icon } from './Icons';

export const EASE = [0.2, 0.8, 0.2, 1] as const;
export const EASE_OUT = [0.16, 1, 0.3, 1] as const;

const VIEW = { once: true, margin: '0px 0px -10% 0px' } as const;

type RevealProps = HTMLMotionProps<'div'> & { delay?: number; y?: number; as?: 'div' | 'section' | 'article' | 'li' | 'p' | 'h2' | 'span' };

/** Fades content up the first time it scrolls into view. */
export function Reveal({ delay = 0, y = 16, as = 'div', children, ...rest }: RevealProps) {
  const M = motion[as] as typeof motion.div;
  return (
    <M data-reveal="" initial={{ opacity: 0, y }} whileInView={{ opacity: 1, y: 0 }} viewport={VIEW}
      transition={{ duration: 0.6, delay, ease: EASE_OUT }} {...rest}>
      {children}
    </M>
  );
}

export const staggerParent = (stagger = 0.06, delay = 0): Variants => ({
  hidden: {},
  show: { transition: { staggerChildren: stagger, delayChildren: delay } },
});
export const staggerChild: Variants = {
  hidden: { opacity: 0, y: 14 },
  show: { opacity: 1, y: 0, transition: { duration: 0.5, ease: EASE_OUT } },
};

export function Stagger({ children, stagger = 0.06, delay = 0, className, as = 'div', ...rest }: HTMLMotionProps<'div'> & { stagger?: number; delay?: number; as?: 'div' | 'ul' | 'ol' | 'tbody' }) {
  const M = motion[as] as typeof motion.div;
  return (
    <M data-reveal="" className={className} variants={staggerParent(stagger, delay)} initial="hidden" whileInView="show" viewport={VIEW} {...rest}>
      {children}
    </M>
  );
}

export function Item({ children, as = 'div', ...rest }: HTMLMotionProps<'div'> & { as?: 'div' | 'li' | 'tr' | 'span' | 'article' }) {
  const M = motion[as] as typeof motion.div;
  return <M data-reveal="" variants={staggerChild} {...rest}>{children}</M>;
}

/** Pulls its content toward the pointer, then springs back. Fine pointers only. */
export function Magnetic({ children, strength = 0.28, className = '' }: { children: ReactNode; strength?: number; className?: string }) {
  const ref = useRef<HTMLSpanElement>(null);
  const x = useSpring(useMotionValue(0), { stiffness: 260, damping: 18, mass: 0.4 });
  const y = useSpring(useMotionValue(0), { stiffness: 260, damping: 18, mass: 0.4 });
  const reduce = useReducedMotion();
  return (
    <motion.span ref={ref} className={`magnetic ${className}`} style={{ x, y }}
      onPointerMove={(e) => {
        if (reduce || e.pointerType !== 'mouse' || !ref.current) return;
        const r = ref.current.getBoundingClientRect();
        x.set(Math.max(-14, Math.min(14, (e.clientX - (r.left + r.width / 2)) * strength)));
        y.set(Math.max(-10, Math.min(10, (e.clientY - (r.top + r.height / 2)) * strength)));
      }}
      onPointerLeave={() => { x.set(0); y.set(0); }}>
      {children}
    </motion.span>
  );
}

/** A card whose border and surface light up under the pointer. */
export function Spotlight({ children, className = '', as = 'div', style }: { children: ReactNode; className?: string; as?: 'div' | 'article'; style?: CSSProperties }) {
  const ref = useRef<HTMLDivElement>(null);
  const Tag = as;
  return (
    <Tag ref={ref} className={`spot ${className}`} style={style}
      onPointerMove={(e) => {
        const el = ref.current;
        if (!el || e.pointerType !== 'mouse') return;
        const r = el.getBoundingClientRect();
        el.style.setProperty('--mx', `${e.clientX - r.left}px`);
        el.style.setProperty('--my', `${e.clientY - r.top}px`);
      }}>
      {children}
    </Tag>
  );
}

const fmtInt = (n: number) => Math.round(n).toLocaleString('en-US');

/** Counts up to `to` the first time it is seen. Prerendered with the final value. */
export function Counter({ to, suffix = '', decimals = 0, duration = 1.8, className }: { to: number; suffix?: string; decimals?: number; duration?: number; className?: string }) {
  const ref = useRef<HTMLSpanElement>(null);
  const inView = useInView(ref, { once: true, margin: '0px 0px -10% 0px' });
  const reduce = useReducedMotion();
  const fmt = (v: number) => (decimals ? v.toFixed(decimals) : fmtInt(v)) + suffix;
  useEffect(() => {
    const el = ref.current;
    if (!el || reduce) return;
    if (!inView) { el.textContent = fmt(0); return; }
    const c = animate(0, to, { duration, ease: EASE_OUT, onUpdate: (v) => { el.textContent = fmt(v); } });
    return () => c.stop();
  }, [inView, to, reduce]); // eslint-disable-line react-hooks/exhaustive-deps
  return <span ref={ref} className={className}>{fmt(to)}</span>;
}

/** A number that glides to each new value. */
export function Tween({ value, format }: { value: number; format: (v: number) => string }) {
  const ref = useRef<HTMLSpanElement>(null);
  const prev = useRef(value);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const c = animate(prev.current, value, { duration: 0.6, ease: EASE_OUT, onUpdate: (v) => { el.textContent = format(v); } });
    prev.current = value;
    return () => c.stop();
  }, [value]); // eslint-disable-line react-hooks/exhaustive-deps
  return <span ref={ref}>{format(value)}</span>;
}

export function CopyButton({ text, label = 'Copy', className = '' }: { text: string; label?: string; className?: string }) {
  const [done, setDone] = useState(false);
  useEffect(() => { if (!done) return; const t = setTimeout(() => setDone(false), 1600); return () => clearTimeout(t); }, [done]);
  return (
    <button type="button" className={`copy ${done ? 'done' : ''} ${className}`} aria-label={done ? 'Copied' : 'Copy to clipboard'}
      onClick={() => { void navigator.clipboard?.writeText(text).then(() => setDone(true), () => setDone(false)); }}>
      <AnimatePresence mode="wait" initial={false}>
        <motion.span key={done ? 'y' : 'n'} className="copy-in" initial={{ opacity: 0, y: 6, scale: 0.8 }} animate={{ opacity: 1, y: 0, scale: 1 }}
          exit={{ opacity: 0, y: -6, scale: 0.8 }} transition={{ duration: 0.16 }}>
          <Icon name={done ? 'check' : 'copy'} size={14} />
          <span>{done ? 'Copied' : label}</span>
        </motion.span>
      </AnimatePresence>
    </button>
  );
}

/** A highlighted code block with a copy button (same look as the docs). */
export function Code({ code, lang = 'sh', bare = false }: { code: string; lang?: string; bare?: boolean }) {
  const text = code.replace(/^\n+/, '').replace(/\s+$/, '');
  return (
    <div className={`code ${bare ? 'bare' : ''}`} data-lang={lang}>
      {!bare && <div className="code-head"><span className="code-lang">{LANG_LABEL[lang] || lang}</span><CopyButton text={text} /></div>}
      <pre><code dangerouslySetInnerHTML={{ __html: highlight(lang, text) }} /></pre>
      {bare && <CopyButton text={text} className="copy-float" />}
    </div>
  );
}
export { codeBlockHTML };

/** Segmented tabs with a sliding indicator and arrow-key support. */
export function Segmented<T extends string>({ items, value, onChange, label, className = '' }: {
  items: { id: T; label: ReactNode }[]; value: T; onChange: (v: T) => void; label: string; className?: string;
}) {
  const id = useId();
  const onKey = (e: KeyboardEvent) => {
    const i = items.findIndex((it) => it.id === value);
    const d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
    if (!d) return;
    e.preventDefault();
    const next = items[(i + d + items.length) % items.length];
    onChange(next.id);
    (e.currentTarget.querySelector(`[data-id="${next.id}"]`) as HTMLElement | null)?.focus();
  };
  return (
    <div className={`seg ${className}`} role="tablist" aria-label={label} onKeyDown={onKey}>
      {items.map((it) => {
        const on = it.id === value;
        return (
          <button key={it.id} type="button" role="tab" data-id={it.id} aria-selected={on} tabIndex={on ? 0 : -1}
            className={on ? 'on' : ''} onClick={() => onChange(it.id)}>
            {on && <motion.span layoutId={`seg-${id}`} className="seg-pill" transition={{ type: 'spring', bounce: 0.18, duration: 0.5 }} />}
            <span className="seg-label">{it.label}</span>
          </button>
        );
      })}
    </div>
  );
}

/** The eyebrow + heading + lead used by every home section. */
export function SectionHead({ eyebrow, title, lead, center = true }: { eyebrow: string; title: ReactNode; lead?: ReactNode; center?: boolean }) {
  return (
    <Stagger className={`section-head ${center ? 'center' : ''}`} stagger={0.08}>
      <Item as="span"><span className="eyebrow"><i />{eyebrow}</span></Item>
      <Item><h2>{title}</h2></Item>
      {lead && <Item><p className="lead">{lead}</p></Item>}
    </Stagger>
  );
}

/** Calls back while the element is on screen; used to pause loops off screen. */
export function useVisible<T extends Element>(margin = '0px') {
  const ref = useRef<T>(null);
  const visible = useInView(ref, { margin: margin as `${number}px` });
  return [ref, visible] as const;
}
