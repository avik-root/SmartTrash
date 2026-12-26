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

function Shell() {
  const { loc } = useRouter();
  const route = resolve(loc.path);

  useEffect(() => {
    const h = headFor(route);
    document.title = h.title;
    document.querySelector('meta[name="description"]')?.setAttribute('content', h.description);
  }, [loc.path]); // eslint-disable-line react-hooks/exhaustive-deps

  // Pause CSS loops that are off screen.
  useEffect(() => {
    const io = new IntersectionObserver((entries) => {
      for (const e of entries) e.target.toggleAttribute('data-paused', !e.isIntersecting);
    }, { rootMargin: '120px' });
    const scan = () => document.querySelectorAll('[data-anim]').forEach((el) => io.observe(el));
    scan();
    const t = setTimeout(scan, 450); // after the page transition
    return () => { io.disconnect(); clearTimeout(t); };
  }, [loc.path]);

  const key = route.kind === 'doc' ? 'docs' : route.kind;
  return (
    <>
      <a className="skip" href="#main">Skip to content</a>
      <Header route={route} />
      <AnimatePresence mode="wait" initial={false}>
        <motion.div key={key} className="page" initial={{ opacity: 0, y: 12 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -8 }}
          transition={{ duration: 0.28, ease: EASE_OUT }}>
          {route.kind === 'home' ? <Home /> : route.kind === 'doc' ? <DocsPage slug={route.slug} /> : <NotFound />}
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
