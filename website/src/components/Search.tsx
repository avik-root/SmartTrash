// The documentation search palette (Cmd/Ctrl+K). The index is a static JSON
// file fetched the first time the palette opens.
import { AnimatePresence, motion } from 'motion/react';
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { useRouter } from '../router';
import { docs } from '../docs';
import { Icon } from './Icons';
import { EASE_OUT } from './ui';

interface Entry { u: string; t: string; s: string; h: [string, string][]; x: string }
interface Hit { url: string; title: string; section: string; heading?: string; snippet?: string; score: number }

const Ctx = createContext<{ open: () => void; mod: string }>({ open: () => {}, mod: 'Ctrl' });
export const useSearch = () => useContext(Ctx);

let indexPromise: Promise<Entry[]> | null = null;
const loadIndex = () => (indexPromise ??= fetch('/search-index.json').then((r) => (r.ok ? r.json() : [])).catch(() => { indexPromise = null; return []; }));

function search(index: Entry[], q: string): Hit[] {
  const terms = q.toLowerCase().split(/\s+/).filter(Boolean);
  if (!terms.length) return [];
  const hits: Hit[] = [];
  for (const e of index) {
    const t = e.t.toLowerCase();
    const x = e.x.toLowerCase();
    if (!terms.every((w) => t.includes(w) || x.includes(w) || e.h.some(([, h]) => h.toLowerCase().includes(w)))) continue;
    let score = 0;
    for (const w of terms) { if (t.includes(w)) score += t.startsWith(w) ? 12 : 8; if (x.includes(w)) score += 1; }
    const i = x.indexOf(terms[0]);
    const snippet = i >= 0 ? `${i > 40 ? '…' : ''}${e.x.slice(Math.max(0, i - 40), i + 90)}…` : e.x.slice(0, 110);
    hits.push({ url: e.u, title: e.t, section: e.s, snippet, score });
    for (const [id, h] of e.h) {
      const hl = h.toLowerCase();
      if (terms.every((w) => hl.includes(w) || t.includes(w))) {
        hits.push({ url: `${e.u}#${id}`, title: h, section: `${e.s} · ${e.t}`, heading: h, score: score + terms.filter((w) => hl.includes(w)).length * 6 });
      }
    }
  }
  return hits.sort((a, b) => b.score - a.score).slice(0, 12);
}

function Mark({ text, q }: { text: string; q: string }) {
  const terms = q.toLowerCase().split(/\s+/).filter(Boolean);
  if (!terms.length) return <>{text}</>;
  const re = new RegExp(`(${terms.map((t) => t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|')})`, 'ig');
  return <>{text.split(re).map((p, i) => (i % 2 ? <mark key={i}>{p}</mark> : p))}</>;
}

export function SearchProvider({ children }: { children: ReactNode }) {
  const [isOpen, setOpen] = useState(false);
  const [mod, setMod] = useState('Ctrl');
  const open = useCallback(() => setOpen(true), []);
  useEffect(() => {
    if (/Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent)) setMod('⌘');
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); setOpen((v) => !v); }
      else if (e.key === '/' && !isTyping(e.target)) { e.preventDefault(); setOpen(true); }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);
  const value = useMemo(() => ({ open, mod }), [open, mod]);
  return (
    <Ctx.Provider value={value}>
      {children}
      <AnimatePresence>{isOpen && <Palette onClose={() => setOpen(false)} />}</AnimatePresence>
    </Ctx.Provider>
  );
}

const isTyping = (t: EventTarget | null) => t instanceof HTMLElement && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName));

const SUGGESTED = ['quick-start', 'web-ui', 'safety', 'cli', 'troubleshooting'];

function Palette({ onClose }: { onClose: () => void }) {
  const { navigate } = useRouter();
  const [q, setQ] = useState('');
  const [index, setIndex] = useState<Entry[] | null>(null);
  const [sel, setSel] = useState(0);
  const input = useRef<HTMLInputElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const returnTo = useRef<Element | null>(null);

  useEffect(() => {
    returnTo.current = document.activeElement;
    input.current?.focus();
    void loadIndex().then(setIndex);
    document.body.classList.add('modal-open');
    return () => { document.body.classList.remove('modal-open'); (returnTo.current as HTMLElement | null)?.focus?.(); };
  }, []);

  const hits: Hit[] = useMemo(() => {
    if (q.trim()) return index ? search(index, q) : [];
    return SUGGESTED.map((slug) => docs.find((d) => d.slug === slug)!).filter(Boolean)
      .map((d) => ({ url: `/docs/${d.slug}`, title: d.title, section: d.section, snippet: d.description, score: 0 }));
  }, [q, index]);
  useEffect(() => setSel(0), [q]);
  useEffect(() => { list.current?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' }); }, [sel]);

  const go = (h: Hit | undefined) => { if (!h) return; onClose(); navigate(h.url); };

  return (
    <motion.div className="palette-scrim" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} transition={{ duration: 0.18 }}
      onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}>
      <motion.div className="palette" role="dialog" aria-modal="true" aria-label="Search the documentation"
        initial={{ opacity: 0, y: -16, scale: 0.97 }} animate={{ opacity: 1, y: 0, scale: 1 }} exit={{ opacity: 0, y: -10, scale: 0.98 }}
        transition={{ duration: 0.24, ease: EASE_OUT }}
        onKeyDown={(e) => {
          if (e.key === 'Escape') { e.preventDefault(); onClose(); }
          else if (e.key === 'ArrowDown') { e.preventDefault(); setSel((s) => Math.min(hits.length - 1, s + 1)); }
          else if (e.key === 'ArrowUp') { e.preventDefault(); setSel((s) => Math.max(0, s - 1)); }
          else if (e.key === 'Enter') { e.preventDefault(); go(hits[sel]); }
          else if (e.key === 'Tab') { e.preventDefault(); input.current?.focus(); }
        }}>
        <div className="palette-input">
          <Icon name="search" size={18} />
          <input ref={input} value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search the docs, e.g. undo, sign-in, --json"
            aria-label="Search" aria-controls="palette-list" aria-activedescendant={hits[sel] ? `hit-${sel}` : undefined} role="combobox" aria-expanded="true" autoComplete="off" spellCheck={false} />
          <kbd>esc</kbd>
        </div>
        <div className="palette-list" id="palette-list" role="listbox" ref={list}>
          {!q.trim() && <div className="palette-group">Suggested</div>}
          {q.trim() && index && !hits.length && <div className="palette-empty">No results for “{q}”. Try a command name such as <code>undo</code> or <code>scan</code>.</div>}
          {q.trim() && !index && <div className="palette-empty">Loading the index…</div>}
          {hits.map((h, i) => (
            <motion.div key={h.url + i} id={`hit-${i}`} role="option" aria-selected={i === sel} className={`hit ${i === sel ? 'on' : ''}`}
              initial={{ opacity: 0, x: -6 }} animate={{ opacity: 1, x: 0 }} transition={{ duration: 0.2, delay: Math.min(i, 8) * 0.02 }}
              onMouseMove={() => setSel(i)} onClick={() => go(h)}>
              <span className="hit-ic"><Icon name={h.heading ? 'hash' : 'book'} size={16} /></span>
              <span className="hit-body">
                <b><Mark text={h.title} q={q} /></b>
                <small>{h.section}</small>
                {h.snippet && <span className="hit-snip"><Mark text={h.snippet} q={q} /></span>}
              </span>
              <Icon name="arrow" size={15} className="hit-go" />
            </motion.div>
          ))}
        </div>
        <div className="palette-foot"><span><kbd>↑</kbd><kbd>↓</kbd> move</span><span><kbd>enter</kbd> open</span><span><kbd>esc</kbd> close</span></div>
      </motion.div>
    </motion.div>
  );
}
