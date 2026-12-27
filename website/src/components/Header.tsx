import { AnimatePresence, motion, useMotionValueEvent, useScroll, useSpring } from 'motion/react';
import { useEffect, useState } from 'react';
import { Link, useRouter, type Route } from '../router';
import { SITE } from '../site';
import { Icon, Logo } from './Icons';
import { OsOnly } from '../os';
import { useSearch } from './Search';
import { ThemeToggle } from './Theme';
import { EASE_OUT, Magnetic } from './ui';

const NAV = [
  { to: '/#features', label: 'Features', id: 'features' },
  { to: '/#how', label: 'How it works', id: 'how' },
  { to: '/#safety', label: 'Safety', id: 'safety' },
  { to: '/#download', label: 'Download', id: 'download' },
  { to: '/docs', label: 'Docs', id: 'docs' },
];

export function Header({ route }: { route: Route }) {
  const { scrollY, scrollYProgress } = useScroll();
  const progress = useSpring(scrollYProgress, { stiffness: 220, damping: 32, mass: 0.3 });
  const [hidden, setHidden] = useState(false);
  const [scrolled, setScrolled] = useState(false);
  const [open, setOpen] = useState(false);
  const [hover, setHover] = useState<string | null>(null);
  const [active, setActive] = useState<string | null>(null);
  const { open: openSearch } = useSearch();
  const { loc } = useRouter();

  // Motion reads the scroll position once per frame; reading window.scrollY in a
  // scroll listener would force a style and layout pass in the middle of a frame.
  useMotionValueEvent(scrollY, 'change', (y) => {
    const prev = scrollY.getPrevious() ?? 0;
    setScrolled(y > 8);
    setHidden(!open && y > 320 && y > prev + 2);
    if (y < prev - 2) setHidden(false);
    if (route.kind === 'home' && y < 300) setActive(null);
  });

  useEffect(() => { setOpen(false); }, [loc.path, loc.hash]);
  useEffect(() => {
    document.body.classList.toggle('menu-open', open);
    if (!open) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') setOpen(false); };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open]);

  // Highlight the home section in view.
  useEffect(() => {
    if (route.kind !== 'home') { setActive(route.kind === 'doc' ? 'docs' : null); return; }
    const ids = NAV.filter((n) => n.id !== 'docs').map((n) => n.id);
    const els = ids.map((id) => document.getElementById(id)).filter(Boolean) as HTMLElement[];
    const io = new IntersectionObserver((entries) => {
      for (const e of entries) if (e.isIntersecting) setActive(e.target.id);
    }, { rootMargin: '-45% 0px -50% 0px' });
    els.forEach((el) => io.observe(el));
    return () => io.disconnect();
  }, [route.kind]);

  return (
    <>
      <motion.div className="scroll-progress" style={{ scaleX: progress }} aria-hidden="true" />
      <motion.header className={`site-head ${scrolled ? 'scrolled' : ''} ${open ? 'open' : ''}`}
        animate={{ y: hidden ? '-110%' : '0%' }} transition={{ duration: 0.32, ease: EASE_OUT }}>
        <div className="wrap head-inner">
          <Link to="/" className="logo" aria-label="SmartTrash home"><Logo /><span>SmartTrash</span></Link>
          <nav className="head-nav" aria-label="Main" onPointerLeave={() => setHover(null)}>
            {NAV.map((n) => (
              <Link key={n.id} to={n.to} className={active === n.id ? 'on' : ''} aria-current={active === n.id && n.id === 'docs' ? 'page' : undefined}
                onPointerEnter={() => setHover(n.id)} onFocus={() => setHover(n.id)} onBlur={() => setHover(null)}>
                {hover === n.id && <motion.span layoutId="nav-hover" className="nav-hover" transition={{ type: 'spring', bounce: 0.15, duration: 0.4 }} />}
                {active === n.id && <motion.span layoutId="nav-active" className="nav-active" transition={{ type: 'spring', bounce: 0.2, duration: 0.5 }} />}
                <span className="nav-label">{n.label}</span>
              </Link>
            ))}
          </nav>
          <div className="head-actions">
            <button className="search-btn" type="button" onClick={openSearch} aria-label="Search the documentation">
              <Icon name="search" size={16} /><span>Search docs</span><kbd><OsOnly os="macos">⌘</OsOnly><OsOnly os={['linux', 'windows']}>Ctrl</OsOnly> K</kbd>
            </button>
            <ThemeToggle />
            <a className="icon-btn hide-sm" href={SITE.repo} target="_blank" rel="noopener noreferrer" aria-label="SmartTrash on GitHub"><Icon name="github" /></a>
            <Magnetic className="hide-xs"><Link to="/docs/quick-start" className="btn btn-primary btn-sm">Get started<Icon name="arrow" size={15} /></Link></Magnetic>
            <button className="icon-btn menu-btn" type="button" aria-expanded={open} aria-controls="mobile-nav"
              aria-label={open ? 'Close menu' : 'Open menu'} onClick={() => setOpen((v) => !v)}>
              <span className={`burger ${open ? 'x' : ''}`}><i /><i /><i /></span>
            </button>
          </div>
        </div>
      </motion.header>
      <AnimatePresence>
        {open && (
          <motion.div id="mobile-nav" className="mobile-nav" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} transition={{ duration: 0.2 }}>
            <motion.nav aria-label="Mobile" initial="hidden" animate="show" exit="hidden"
              variants={{ hidden: {}, show: { transition: { staggerChildren: 0.05, delayChildren: 0.05 } } }}>
              {[...NAV, { to: SITE.repo, label: 'GitHub', id: 'gh' }, { to: SITE.authorUrl, label: `Developer · ${SITE.authorHost}`, id: 'dev' }].map((n) => (
                <motion.div key={n.id} variants={{ hidden: { opacity: 0, y: 18 }, show: { opacity: 1, y: 0, transition: { duration: 0.4, ease: EASE_OUT } } }}>
                  <Link to={n.to} onClick={() => setOpen(false)}>{n.label}<Icon name={n.to.startsWith('http') ? 'external' : 'arrow'} size={18} /></Link>
                </motion.div>
              ))}
              <motion.div variants={{ hidden: { opacity: 0, y: 18 }, show: { opacity: 1, y: 0 } }}>
                <button type="button" className="btn btn-ghost mobile-search" onClick={() => { setOpen(false); openSearch(); }}><Icon name="search" size={16} />Search the docs</button>
              </motion.div>
            </motion.nav>
          </motion.div>
        )}
      </AnimatePresence>
    </>
  );
}
