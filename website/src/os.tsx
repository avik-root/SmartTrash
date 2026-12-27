// The reader's operating system, shared by every OS switcher on the site, so
// choosing Linux once shows Linux commands everywhere.
//
// /boot.js (public/boot.js) runs before the page paints and sets <html data-os>,
// from a saved choice or from the browser. The stylesheet shows the matching
// variant of every OS-specific block, so a Windows visitor sees Windows
// commands from the first frame. React state mirrors that attribute: the
// prerendered markup holds all three variants, so it never changes during
// hydration.
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type KeyboardEvent, type ReactNode } from 'react';

export type OS = 'macos' | 'linux' | 'windows';
export const OS_LIST: { id: OS; label: string }[] = [
  { id: 'macos', label: 'macOS' }, { id: 'linux', label: 'Linux' }, { id: 'windows', label: 'Windows' },
];
const KEY = 'smarttrash-os';
const isOs = (v: unknown): v is OS => v === 'macos' || v === 'linux' || v === 'windows';

/** The same rules as public/boot.js, for the rare case it did not run. */
function detect(): OS {
  const set = document.documentElement.dataset.os;
  if (isOs(set)) return set;
  try {
    const saved = localStorage.getItem(KEY);
    if (isOs(saved)) return saved;
  } catch { /* storage blocked */ }
  const n = navigator as Navigator & { userAgentData?: { platform?: string } };
  return pickOs(n.userAgent || '') || pickOs(n.userAgentData?.platform || n.platform || '') || 'macos';
}

function pickOs(s: string): OS | null {
  if (/win(dows|32|64)|wow64/i.test(s)) return 'windows';
  if (/mac|iphone|ipad|ipod/i.test(s)) return 'macos';
  if (/linux|x11|cros|android|bsd/i.test(s)) return 'linux';
  return null;
}

const Ctx = createContext<{ os: OS; setOs: (os: OS) => void }>({ os: 'macos', setOs: () => {} });
export const useOs = () => useContext(Ctx);

export function OsProvider({ children }: { children: ReactNode }) {
  const [os, set] = useState<OS>('macos'); // what the prerendered markup assumes
  useEffect(() => {
    const d = detect();
    document.documentElement.dataset.os = d;
    set(d);
  }, []);
  const setOs = useCallback((next: OS) => {
    const root = document.documentElement;
    root.dataset.os = next;
    root.dataset.osSrc = 'saved';
    root.classList.add('os-picked'); // animate the swap from now on
    set(next);
    try { localStorage.setItem(KEY, next); } catch { /* storage blocked */ }
    window.dispatchEvent(new CustomEvent('smarttrash-os', { detail: next }));
  }, []);
  const value = useMemo(() => ({ os, setOs }), [os, setOs]);
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

/** Content for some systems only. Visibility comes from CSS, so it is right before hydration. */
export function OsOnly({ os, block = false, children }: { os: OS | OS[]; block?: boolean; children: ReactNode }) {
  const list = Array.isArray(os) ? os.join(' ') : os;
  return block ? <div data-os-only={list}>{children}</div> : <span data-os-only={list}>{children}</span>;
}

/** The OS switcher. Its pill and highlight follow <html data-os> in CSS, so it shows
 *  the detected system from the first frame; aria-selected follows React state. */
export function OsSwitch({ className = '', note = true }: { className?: string; note?: boolean }) {
  const { os, setOs } = useOs();
  const onKey = (e: KeyboardEvent<HTMLDivElement>) => {
    const d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
    if (!d) return;
    e.preventDefault();
    const i = OS_LIST.findIndex((it) => it.id === os);
    const next = OS_LIST[(i + d + OS_LIST.length) % OS_LIST.length].id;
    setOs(next);
    e.currentTarget.querySelector<HTMLElement>(`[data-id="${next}"]`)?.focus();
  };
  return (
    <div className="os-switch">
      <div className={`seg os-seg ${className}`} role="tablist" aria-label="Operating system" onKeyDown={onKey}>
        <span className="seg-pill os-pill" aria-hidden="true" />
        {OS_LIST.map((it) => {
          const on = it.id === os;
          return (
            <button key={it.id} type="button" role="tab" data-id={it.id} aria-selected={on} tabIndex={on ? 0 : -1} onClick={() => setOs(it.id)}>
              <span className="seg-label">{it.label}</span>
            </button>
          );
        })}
      </div>
      {note && (
        <span className="os-auto" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><path d="m5 12.5 4.5 4.5L19 7.5" /></svg>
          Detected your system
        </span>
      )}
    </div>
  );
}
