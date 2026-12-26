// The reader's operating system, shared by every OS switcher on the site, so
// choosing Linux once shows Linux commands everywhere.
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';

export type OS = 'macos' | 'linux' | 'windows';
export const OS_LIST: { id: OS; label: string }[] = [
  { id: 'macos', label: 'macOS' }, { id: 'linux', label: 'Linux' }, { id: 'windows', label: 'Windows' },
];
const KEY = 'smarttrash-os';

function detect(): OS {
  try {
    const saved = localStorage.getItem(KEY);
    if (saved === 'macos' || saved === 'linux' || saved === 'windows') return saved;
  } catch { /* storage blocked */ }
  const p = `${navigator.platform} ${navigator.userAgent}`.toLowerCase();
  if (p.includes('win')) return 'windows';
  if (p.includes('linux') || p.includes('x11') || p.includes('cros')) return 'linux';
  return 'macos';
}

const Ctx = createContext<{ os: OS; setOs: (os: OS) => void }>({ os: 'macos', setOs: () => {} });
export const useOs = () => useContext(Ctx);

export function OsProvider({ children }: { children: ReactNode }) {
  const [os, set] = useState<OS>('macos'); // the prerendered pages show macOS
  useEffect(() => { set(detect()); }, []);
  const setOs = useCallback((next: OS) => {
    set(next);
    try { localStorage.setItem(KEY, next); } catch { /* storage blocked */ }
    window.dispatchEvent(new CustomEvent('smarttrash-os', { detail: next }));
  }, []);
  const value = useMemo(() => ({ os, setOs }), [os, setOs]);
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}
