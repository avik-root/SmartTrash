// The colour theme: the reader's system setting, or light or dark when they pick one.
//
// /boot.js (public/boot.js) runs before the page paints and sets
// <html data-theme> (light or dark, what is shown) and <html data-theme-pref>
// (system, light or dark, what was chosen), so the first frame is already in
// the right theme. The theme controls read those attributes in CSS, so they are
// right before hydration too; this store mirrors them for React, follows the
// system setting while the choice is "system", and keeps other tabs in step.
import { useSyncExternalStore } from 'react';

export type ThemePref = 'system' | 'light' | 'dark';
export type Theme = 'light' | 'dark';
export interface ThemeState { pref: ThemePref; theme: Theme }

export const THEME_PREFS: { id: ThemePref; label: string }[] = [
  { id: 'system', label: 'System' }, { id: 'light', label: 'Light' }, { id: 'dark', label: 'Dark' },
];

const KEY = 'smarttrash-theme';
/** Browser chrome colours (<meta name="theme-color">), the --bg of each theme. */
const CHROME: Record<Theme, string> = { light: '#f3f4f8', dark: '#07080b' };
/** What the prerendered markup assumes. */
const SERVER: ThemeState = { pref: 'system', theme: 'dark' };

const isPref = (v: unknown): v is ThemePref => v === 'system' || v === 'light' || v === 'dark';
const lightQuery = () => window.matchMedia('(prefers-color-scheme: light)');
const systemTheme = (): Theme => (lightQuery().matches ? 'light' : 'dark');
const resolve = (pref: ThemePref): ThemeState => ({ pref, theme: pref === 'system' ? systemTheme() : pref });

let state: ThemeState = SERVER;
let started = false;
const subs = new Set<() => void>();

function readPref(): ThemePref {
  const set = document.documentElement.dataset.themePref;
  if (isPref(set)) return set;
  try {
    const saved = localStorage.getItem(KEY);
    if (saved === 'light' || saved === 'dark') return saved;
  } catch { /* storage blocked */ }
  return 'system';
}

/** Applies a theme to the page and tells subscribers. */
function commit(next: ThemeState) {
  const root = document.documentElement;
  root.dataset.theme = next.theme;
  root.dataset.themePref = next.pref;
  // Each theme-color tag has a media query for the system setting; a chosen
  // theme overrides both.
  document.querySelectorAll<HTMLMetaElement>('meta[name="theme-color"]').forEach((m) => {
    const own: Theme = m.media.includes('light') ? 'light' : 'dark';
    m.content = CHROME[next.pref === 'system' ? own : next.theme];
  });
  if (next.pref === state.pref && next.theme === state.theme) return;
  state = next;
  subs.forEach((f) => f());
}

function start() {
  if (started) return;
  started = true;
  commit(resolve(readPref()));
  lightQuery().addEventListener('change', () => { if (state.pref === 'system') commit(resolve('system')); });
  window.addEventListener('storage', (e) => {
    if (e.key !== KEY && e.key !== null) return;
    const v = e.newValue;
    commit(resolve(v === 'light' || v === 'dark' ? v : 'system'));
  });
}

function subscribe(f: () => void) {
  subs.add(f);
  start();
  return () => { subs.delete(f); };
}

export function useTheme(): ThemeState {
  return useSyncExternalStore(subscribe, () => state, () => SERVER);
}

/** A point on screen, such as the centre of the control that was used. */
export interface Origin { x: number; y: number }
export const originOf = (el: Element): Origin => {
  const r = el.getBoundingClientRect();
  return { x: r.left + r.width / 2, y: r.top + r.height / 2 };
};

/** Swaps the theme, growing the new one as a circle from `origin` where the
 *  browser supports view transitions and the reader allows motion. */
function reveal(change: () => void, origin?: Origin) {
  const root = document.documentElement;
  if (!document.startViewTransition || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    change();
    return;
  }
  const x = origin?.x ?? window.innerWidth / 2;
  const y = origin?.y ?? 0;
  root.classList.add('theme-vt');
  const vt = document.startViewTransition(change);
  vt.ready.then(() => {
    const r = Math.hypot(Math.max(x, window.innerWidth - x), Math.max(y, window.innerHeight - y));
    root.animate(
      { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${r}px at ${x}px ${y}px)`] },
      { duration: 680, easing: 'cubic-bezier(.16, 1, .3, 1)', pseudoElement: '::view-transition-new(root)' },
    );
  }, () => { /* skipped: the change has still been applied */ });
  vt.finished.finally(() => root.classList.remove('theme-vt'));
}

export function setThemePref(pref: ThemePref, origin?: Origin) {
  start();
  try {
    if (pref === 'system') localStorage.removeItem(KEY);
    else localStorage.setItem(KEY, pref);
  } catch { /* storage blocked: the choice lasts for this page */ }
  const next = resolve(pref);
  if (next.theme === state.theme) commit(next);
  else reveal(() => commit(next), origin);
}

/** Switches between light and dark; the result is saved as the reader's choice. */
export function toggleTheme(origin?: Origin) {
  start();
  setThemePref(state.theme === 'dark' ? 'light' : 'dark', origin);
}
