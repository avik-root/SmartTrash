import { AnimatePresence, MotionConfig, motion } from 'motion/react';
import { useEffect } from 'react';
import { Header } from './components/Header';
import { Footer } from './components/Footer';
import { SearchProvider } from './components/Search';
import { EASE_OUT } from './components/ui';
import { OsProvider } from './os';
import { Router, resolve, useRouter, type Loc } from './router';
import { headFor } from './head';
import Home from './pages/Home';
import DocsPage from './pages/DocsPage';
import NotFound from './pages/NotFound';
import Legal from './pages/Legal';

function Shell() {
  const { loc } = useRouter();
  const route = resolve(loc.path);

  // Keep the head in step on client navigation (crawlers get the prerendered head).
  useEffect(() => {
    const h = headFor(route);
    const meta = (sel: string, v: string) => document.querySelector(sel)?.setAttribute('content', v);
    document.title = h.title;
    meta('meta[name="description"]', h.description);
    meta('meta[property="og:title"]', h.title);
    meta('meta[property="og:description"]', h.description);
    meta('meta[name="twitter:title"]', h.title);
    meta('meta[name="twitter:description"]', h.description);
    const canonical = document.querySelector<HTMLLinkElement>('link[rel="canonical"]');
    if (canonical && h.path) {
      const url = new URL(h.path, canonical.href).href;
      canonical.href = url;
      meta('meta[property="og:url"]', url);
    }
  }, [loc.path]); // eslint-disable-line react-hooks/exhaustive-deps

  // Pause CSS loops that are off screen: every section, plus anything marked data-anim.
  useEffect(() => {
    const io = new IntersectionObserver((entries) => {
      for (const e of entries) e.target.toggleAttribute('data-paused', !e.isIntersecting);
    }, { rootMargin: '120px' });
    const scan = () => document.querySelectorAll('[data-anim], main section').forEach((el) => io.observe(el));
    scan();
    const t = setTimeout(scan, 450); // after the page transition
    return () => { io.disconnect(); clearTimeout(t); };
  }, [loc.path]);

  const key = route.kind === 'doc' ? 'docs' : route.kind === 'legal' ? `legal-${route.page}` : route.kind;
  return (
    <>
      <a className="skip" href="#main">Skip to content</a>
      <Header route={route} />
      <AnimatePresence mode="wait" initial={false}>
        <motion.div key={key} className="page" initial={{ opacity: 0, y: 12 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -8 }}
          transition={{ duration: 0.28, ease: EASE_OUT }}>
          {route.kind === 'home' ? <Home /> : route.kind === 'doc' ? <DocsPage slug={route.slug} />
            : route.kind === 'legal' ? <Legal page={route.page} /> : <NotFound />}
          <Footer />
        </motion.div>
      </AnimatePresence>
    </>
  );
}

export default function App({ initial }: { initial: Loc }) {
  return (
    <MotionConfig reducedMotion="user">
      <Router initial={initial}>
        <OsProvider>
          <SearchProvider>
            <Shell />
          </SearchProvider>
        </OsProvider>
      </Router>
    </MotionConfig>
  );
}
