// A small client router: the site has a few kinds of page, so the History API
// and a context are all it needs. Pages are prerendered, so every URL also
// works without JavaScript.
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type AnchorHTMLAttributes, type ReactNode } from 'react';
import { docs } from 'virtual:docs-meta';

export interface Loc { path: string; hash: string }
export type Route = { kind: 'home' } | { kind: 'doc'; slug: string } | { kind: 'legal'; page: 'privacy' | 'terms' } | { kind: 'notfound' };

export function normalize(pathname: string): string {
  let p = pathname.replace(/\/index\.html$/, '/').replace(/\.html$/, '');
  if (p.length > 1) p = p.replace(/\/+$/, '');
  return p || '/';
}

const slugs = new Set(docs.map((d) => d.slug));
export function resolve(path: string): Route {
  if (path === '/') return { kind: 'home' };
  if (path === '/docs') return { kind: 'doc', slug: 'index' };
  if (path === '/privacy' || path === '/terms') return { kind: 'legal', page: path.slice(1) as 'privacy' | 'terms' };
  const m = path.match(/^\/docs\/([a-z0-9-]+)$/);
  if (m && m[1] !== 'index' && slugs.has(m[1])) return { kind: 'doc', slug: m[1] };
  return { kind: 'notfound' };
}

export const docUrl = (slug: string) => (slug === 'index' ? '/docs' : `/docs/${slug}`);

// Where to scroll once the next page has rendered.
type PendingScroll = { kind: 'top' } | { kind: 'hash'; id: string } | { kind: 'pos'; y: number } | null;
let pending: PendingScroll = null;
const positions = new Map<string, number>();
let entryKey = 'k0';
let counter = 0;

/** Pages call this once their content is in the DOM. */
export function applyPendingScroll() {
  const p = pending;
  pending = null;
  if (!p || typeof window === 'undefined') return;
  if (p.kind === 'hash') {
    const el = document.getElementById(p.id);
    if (el) { el.scrollIntoView({ block: 'start' }); return; }
  }
  window.scrollTo({ top: p.kind === 'pos' ? p.y : 0, left: 0, behavior: 'instant' as ScrollBehavior });
}

export function scrollToHash(id: string, smooth = true) {
  const el = document.getElementById(id);
  if (!el) return false;
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  el.scrollIntoView({ behavior: smooth && !reduce ? 'smooth' : 'auto', block: 'start' });
  return true;
}

interface RouterValue { loc: Loc; navigate: (to: string, opts?: { replace?: boolean }) => void }
const Ctx = createContext<RouterValue>({ loc: { path: '/', hash: '' }, navigate: () => {} });
export const useRouter = () => useContext(Ctx);

export function currentLoc(): Loc {
  return { path: normalize(window.location.pathname), hash: decodeURIComponent(window.location.hash.slice(1)) };
}

export function Router({ initial, children }: { initial: Loc; children: ReactNode }) {
  const [loc, setLoc] = useState(initial);

  useEffect(() => {
    if ('scrollRestoration' in history) history.scrollRestoration = 'manual';
    const st = history.state as { k?: string } | null;
    if (st?.k) entryKey = st.k; else history.replaceState({ k: entryKey }, '');
    const onPop = (e: PopStateEvent) => {
      positions.set(entryKey, window.scrollY);
      const next = currentLoc();
      entryKey = (e.state as { k?: string } | null)?.k || entryKey;
      setLoc((prev) => {
        if (prev.path === next.path) {
          if (next.hash) scrollToHash(next.hash);
          return next;
        }
        pending = { kind: 'pos', y: positions.get(entryKey) ?? 0 };
        return next;
      });
    };
    const onLeave = () => positions.set(entryKey, window.scrollY);
    window.addEventListener('popstate', onPop);
    window.addEventListener('pagehide', onLeave);
    return () => { window.removeEventListener('popstate', onPop); window.removeEventListener('pagehide', onLeave); };
  }, []);

  const navigate = useCallback((to: string, opts?: { replace?: boolean }) => {
    const u = new URL(to, window.location.href);
    if (u.origin !== window.location.origin) { window.location.assign(u.href); return; }
    const next: Loc = { path: normalize(u.pathname), hash: decodeURIComponent(u.hash.slice(1)) };
    const url = next.path + u.search + u.hash;
    const samePath = next.path === normalize(window.location.pathname);
    positions.set(entryKey, window.scrollY);
    if (opts?.replace) history.replaceState({ k: entryKey }, '', url);
    else { entryKey = `k${++counter}-${Date.now().toString(36)}`; history.pushState({ k: entryKey }, '', url); }
    if (samePath) {
      if (next.hash) scrollToHash(next.hash); else window.scrollTo({ top: 0, behavior: 'smooth' });
      setLoc(next);
      return;
    }
    pending = next.hash ? { kind: 'hash', id: next.hash } : { kind: 'top' };
    setLoc(next);
  }, []);

  const value = useMemo(() => ({ loc, navigate }), [loc, navigate]);
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

type LinkProps = AnchorHTMLAttributes<HTMLAnchorElement> & { to: string };

/** An anchor that navigates in place, and behaves normally with modifier keys. */
export function Link({ to, onClick, target, ...rest }: LinkProps) {
  const { navigate } = useRouter();
  const external = /^https?:\/\//.test(to);
  return (
    <a
      href={to}
      target={target}
      rel={external ? 'noopener noreferrer' : rest.rel}
      {...rest}
      onClick={(e) => {
        onClick?.(e);
        if (external || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || target) return;
        e.preventDefault();
        navigate(to);
      }}
    />
  );
}
