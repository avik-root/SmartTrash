// Line icons drawn on a 24px grid. No emoji anywhere on the site.
import { useId, type SVGProps } from 'react';

const P: Record<string, string> = {
  arrow: 'M5 12h14|m13 6 6 6-6 6',
  left: 'M19 12H5|m11 6-6 6 6 6',
  search: 'M11 4a7 7 0 1 0 0 14 7 7 0 1 0 0-14z|M20.5 20.5 16 16',
  menu: 'M4 7h16|M4 12h16|M4 17h16',
  close: 'M6 6l12 12|M18 6 6 18',
  copy: 'M9 9h10v11H9z|M5 15V4h10',
  check: 'm5 12.5 4.5 4.5L19 7.5',
  x: 'M7 7l10 10|M17 7 7 17',
  minus: 'M6 12h12',
  plus: 'M12 5v14|M5 12h14',
  terminal: 'M4 5h16v14H4z|m8 10 3 2.5L8 15|M13 15h3',
  shield: 'M12 3 5 6v5.5c0 4.4 3 8.3 7 9.5 4-1.2 7-5.1 7-9.5V6z|m9 12 2.2 2.2L15.5 10',
  lock: 'M6 11h12v9H6z|M8.5 11V8a3.5 3.5 0 0 1 7 0v3|M12 15v2',
  trash: 'M4 7h16|M10 11v6|M14 11v6|M6 7l1 13h10l1-13|M9 7V4h6v3',
  undo: 'M9 14 4 9l5-5|M4 9h10.5a5.5 5.5 0 0 1 0 11H11',
  radar: 'M12 12 19 5|M12 3a9 9 0 1 0 9 9|M12 7a5 5 0 1 0 5 5|M12 11a1 1 0 1 0 0 2 1 1 0 0 0 0-2',
  git: 'M6 3v12|M18 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6z|M6 21a3 3 0 1 0 0-6 3 3 0 0 0 0 6z|M18 9a9 9 0 0 1-9 9',
  wifiOff: 'M2 2l20 20|M8.5 16.5a5 5 0 0 1 7 0|M5 13a10 10 0 0 1 5.2-2.8|M19 13a10 10 0 0 0-2-1.5|M2 8.8a15 15 0 0 1 4.2-2.6|M22 8.8A15 15 0 0 0 10.7 5|M12 20h.01',
  cpu: 'M7 7h10v10H7z|M10 10h4v4h-4z|M10 3v4|M14 3v4|M10 17v4|M14 17v4|M3 10h4|M3 14h4|M17 10h4|M17 14h4',
  layers: 'm12 3 9 5-9 5-9-5z|m3 13 9 5 9-5|m3 17.5 9 5 9-5',
  folder: 'M3 6h6l2 2h10v11H3z',
  file: 'M6 3h8l4 4v14H6z|M14 3v4h4',
  sparkles: 'M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8z|M19 16l.7 2 2 .7-2 .7-.7 2-.7-2-2-.7 2-.7z',
  globe: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z|M3.5 9h17|M3.5 15h17|M12 3c-2.5 2.6-3.5 5.6-3.5 9s1 6.4 3.5 9c2.5-2.6 3.5-5.6 3.5-9s-1-6.4-3.5-9z',
  keyboard: 'M3 6h18v12H3z|M7 10h.01|M11 10h.01|M15 10h.01|M7 14h10',
  zap: 'M13 3 5 13h6l-1 8 8-10h-6z',
  eye: 'M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z|M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6z',
  alert: 'M12 4 2.5 20h19z|M12 10v4|M12 17h.01',
  external: 'M14 4h6v6|M20 4l-9 9|M18 14v6H4V6h6',
  download: 'M12 4v11|m7 10.5 5 4.5 5-4.5|M5 20h14',
  package: 'm12 3 8 4.5v9L12 21l-8-4.5v-9z|m4 7.5 8 4.5 8-4.5|M12 12v9',
  chevron: 'm6 9 6 6 6-6',
  chevronRight: 'm9 6 6 6-6 6',
  book: 'M4 5a2 2 0 0 1 2-2h13v16H6a2 2 0 0 0-2 2z|M4 19V5|M8 7h7',
  code: 'm8 7-5 5 5 5|m16 7 5 5-5 5|m13.5 4-3 16',
  command: 'M9 6a3 3 0 1 0-3 3h12a3 3 0 1 0-3-3v12a3 3 0 1 0 3-3H6a3 3 0 1 0 3 3z',
  hash: 'M5 9h14|M5 15h14|M10 4 8 20|M16 4l-2 16',
  edit: 'M4 20h4L19 9l-4-4L4 16z|m13.5 6.5 4 4',
  activity: 'M3 12h4l3-8 4 16 3-8h4',
  drive: 'M3 13 6 5h12l3 8|M3 13h18v6H3z|M7 16h.01|M11 16h.01',
  scan: 'M4 8V4h4|M16 4h4v4|M20 16v4h-4|M8 20H4v-4|M8 12h8',
  user: 'M12 4a4 4 0 1 0 0 8 4 4 0 0 0 0-8z|M4 21a8 8 0 0 1 16 0',
  star: 'm12 3 2.8 5.7 6.2.9-4.5 4.4 1 6.2L12 17.3 6.5 20.2l1-6.2L3 9.6l6.2-.9z',
  mouse: 'M12 3a6 6 0 0 1 6 6v6a6 6 0 0 1-12 0V9a6 6 0 0 1 6-6z|M12 7v3',
  calc: 'M6 3h12v18H6z|M9 7h6|M9 12h.01|M12 12h.01|M15 12h.01|M9 16h.01|M12 16h.01|M15 16h.01',
  type: 'M5 6V4h14v2|M12 4v16|M9 20h6',
  sun: 'M12 7.5a4.5 4.5 0 1 0 0 9 4.5 4.5 0 0 0 0-9z|M12 2.5v1.8|M12 19.7v1.8|m5.3 5.3 1.3 1.3|m17.4 17.4 1.3 1.3|M2.5 12h1.8|M19.7 12h1.8|m5.3 18.7 1.3-1.3|m17.4 6.6 1.3-1.3',
  moon: 'M20 14.2A8.2 8.2 0 1 1 9.8 4a6.6 6.6 0 0 0 10.2 10.2z',
  monitor: 'M3.5 4.5h17v11.5h-17z|M8.5 20h7|M12 16v4',
  key: 'M14.5 4a5.5 5.5 0 1 0 0 11 5.5 5.5 0 0 0 0-11z|M10.6 13.4 3 21|M6 18l2 2|M8.5 15.5l2 2',
};

export type IconName = keyof typeof P | 'github';

export function Icon({ name, size = 18, className = '', strokeWidth = 1.8, ...rest }: { name: IconName; size?: number; strokeWidth?: number } & SVGProps<SVGSVGElement>) {
  if (name === 'github') {
    return (
      <svg className={`ic ${className}`} width={size} height={size} viewBox="0 0 24 24" aria-hidden="true" {...rest}>
        <path fill="currentColor" d="M12 2.5a9.5 9.5 0 0 0-3 18.5c.5.1.7-.2.7-.5v-1.7c-2.7.6-3.3-1.2-3.3-1.2-.4-1.1-1.1-1.4-1.1-1.4-.9-.6.1-.6.1-.6 1 .1 1.5 1 1.5 1 .9 1.5 2.3 1.1 2.9.8.1-.6.3-1.1.6-1.3-2.2-.3-4.4-1.1-4.4-4.8 0-1.1.4-1.9 1-2.6-.1-.3-.4-1.3.1-2.6 0 0 .8-.3 2.6 1a9 9 0 0 1 4.8 0c1.8-1.3 2.6-1 2.6-1 .5 1.3.2 2.3.1 2.6.6.7 1 1.5 1 2.6 0 3.7-2.3 4.5-4.4 4.8.3.3.6.9.6 1.8v2.6c0 .3.2.6.7.5A9.5 9.5 0 0 0 12 2.5z" />
      </svg>
    );
  }
  return (
    <svg className={`ic ${className}`} width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor"
      strokeWidth={strokeWidth} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" {...rest}>
      {P[name].split('|').map((d) => <path key={d} d={d} />)}
    </svg>
  );
}

// The SmartTrash mark: a bin of three layers with the middle one pulled out,
// because SmartTrash takes out only the layer that is safe to remove. The same
// geometry as public/favicon.svg. Its colors come from --logo-a, --logo-b and
// --logo-ink, so it follows the theme; the attributes are the dark fallback.
const MARK_S1 = 'M15.5 25.5H48.5L47.3 32.2H16.7Z';
const MARK_S2 = 'M17.3 36.2H46.7L45.5 43H18.5Z';
const MARK_S3 = 'M19.1 47H44.9L43.8 53.8H20.2Z';

export function Logo({ size = 30, className = '' }: { size?: number; className?: string }) {
  const g = `lm${useId().replace(/[^a-zA-Z0-9]/g, '')}`;
  const fill = `url(#${g})`;
  return (
    <svg className={`logo-mark ${className}`} width={size} height={size} viewBox="0 0 64 64" aria-hidden="true" focusable="false">
      <defs>
        <linearGradient id={g} x1="10" y1="6" x2="54" y2="58" gradientUnits="userSpaceOnUse">
          <stop className="lm-a" stopColor="#c9c1ff" /><stop className="lm-b" offset="1" stopColor="#86d0f4" />
        </linearGradient>
      </defs>
      <g transform="translate(0 1.5)">
        <g className="lm-lid" fill={fill}>
          <g transform="rotate(-10 12 20)"><rect x="25" y="9" width="14" height="6.5" rx="3" /><rect x="10" y="14.5" width="44" height="6" rx="3" /></g>
        </g>
        <path fill={fill} stroke={fill} strokeWidth="3.2" strokeLinejoin="round" d={MARK_S1 + MARK_S3} />
        <g className="lm-pull"><path className="lm-ink" fill="#fff" stroke="#fff" strokeWidth="3.2" strokeLinejoin="round" transform="translate(6 0)" d={MARK_S2} /></g>
      </g>
    </svg>
  );
}

/** The developer's logo, drawn exactly as https://itsavik.com/favicon.svg: a Geist Mono "/" on a dark tile. */
export function ItsavikLogo({ size = 32, className }: { size?: number; className?: string }) {
  return (
    <svg className={className} width={size} height={size} viewBox="0 0 64 64" aria-hidden="true" focusable="false">
      <rect width="64" height="64" rx="14" fill="#09090b" />
      <rect x="1" y="1" width="62" height="62" rx="13" fill="none" stroke="#27272a" strokeWidth="2" />
      <path d="M20.57 55 36.58 9H43.43L27.42 55Z" fill="#fafafa" />
    </svg>
  );
}
