// Theme controls. What they show (the icon, the highlighted choice) comes from
// <html data-theme> and <html data-theme-pref> in CSS, so it is right before
// hydration; the ARIA state follows the theme store.
import type { KeyboardEvent } from 'react';
import { Icon } from './Icons';
import { THEME_PREFS, originOf, setThemePref, toggleTheme, useTheme, type ThemePref } from '../theme';

const PREF_ICON = { system: 'monitor', light: 'sun', dark: 'moon' } as const;

/** The header button: switches between light and dark. */
export function ThemeToggle({ className = '' }: { className?: string }) {
  const { theme } = useTheme();
  const label = theme === 'dark' ? 'Switch to the light theme' : 'Switch to the dark theme';
  return (
    <button type="button" className={`icon-btn theme-btn ${className}`} aria-label={label} title={label}
      onClick={(e) => toggleTheme(originOf(e.currentTarget))}>
      <Icon name="moon" className="tb-moon" />
      <Icon name="sun" className="tb-sun" />
    </button>
  );
}

/** The footer switch: System, Light or Dark. */
export function ThemeSwitch() {
  const { pref } = useTheme();
  const onKey = (e: KeyboardEvent<HTMLDivElement>) => {
    const d = e.key === 'ArrowRight' || e.key === 'ArrowDown' ? 1 : e.key === 'ArrowLeft' || e.key === 'ArrowUp' ? -1 : 0;
    if (!d) return;
    e.preventDefault();
    const i = THEME_PREFS.findIndex((p) => p.id === pref);
    const next = THEME_PREFS[(i + d + THEME_PREFS.length) % THEME_PREFS.length].id;
    const btn = e.currentTarget.querySelector<HTMLElement>(`[data-pref="${next}"]`);
    setThemePref(next, btn ? originOf(btn) : undefined);
    btn?.focus();
  };
  return (
    <div className="theme-sw" role="radiogroup" aria-label="Theme" onKeyDown={onKey}>
      <span className="seg-pill ts-pill" aria-hidden="true" />
      {THEME_PREFS.map(({ id, label }: { id: ThemePref; label: string }) => (
        <button key={id} type="button" role="radio" data-pref={id} aria-checked={pref === id} tabIndex={pref === id ? 0 : -1}
          aria-label={`${label} theme`} title={`${label} theme`} onClick={(e) => setThemePref(id, originOf(e.currentTarget))}>
          <Icon name={PREF_ICON[id]} size={15} />
        </button>
      ))}
    </div>
  );
}
