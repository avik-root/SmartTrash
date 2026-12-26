import { motion } from 'motion/react';
import { useEffect, useLayoutEffect, useState } from 'react';
import { Icon } from '../components/Icons';
import { EASE_OUT, Item, Stagger, Spotlight } from '../components/ui';
import { LEGAL, LEGAL_UPDATED, LEGAL_UPDATED_LABEL, type LegalPage } from '../legal';
import { Link, applyPendingScroll, scrollToHash } from '../router';
import { SITE } from '../site';

const useIsoLayoutEffect = typeof window === 'undefined' ? () => {} : useLayoutEffect;

/** The section nearest the top of the viewport, for the table of contents. */
function useActiveSection(ids: string[]) {
  const [active, setActive] = useState(ids[0]);
  useEffect(() => {
    const seen = new Map<string, boolean>();
    const io = new IntersectionObserver((entries) => {
      for (const e of entries) seen.set(e.target.id, e.isIntersecting);
      const first = ids.find((id) => seen.get(id));
      if (first) setActive(first);
    }, { rootMargin: '-90px 0px -60% 0px' });
    ids.forEach((id) => { const el = document.getElementById(id); if (el) io.observe(el); });
    return () => io.disconnect();
  }, [ids]);
  return active;
}

export default function Legal({ page }: { page: LegalPage }) {
  const doc = LEGAL[page];
  const other = LEGAL[page === 'privacy' ? 'terms' : 'privacy'];
  const [ids] = useState(() => doc.sections.map((s) => s.id));
  const active = useActiveSection(ids);
  useIsoLayoutEffect(() => { applyPendingScroll(); }, []);

  const jump = (e: React.MouseEvent<HTMLAnchorElement>, id: string) => {
    if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    history.replaceState(history.state, '', `#${id}`);
    scrollToHash(id);
  };

  return (
    <main id="main" className="legal">
      <div className="legal-bg" aria-hidden="true" data-anim=""><i /><i /></div>

      <header className="wrap legal-hero">
        <motion.nav className="crumbs" aria-label="Breadcrumb" initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.5, ease: EASE_OUT }}>
          <ol>
            <li><Link to="/">Home</Link></li>
            <li><span>Legal</span></li>
            <li><span aria-current="page">{doc.title}</span></li>
          </ol>
        </motion.nav>
        <motion.h1 initial={{ opacity: 0, y: 18 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.7, delay: 0.05, ease: EASE_OUT }}>
          <span className="silver">{doc.title}</span>
        </motion.h1>
        <motion.p className="legal-lead" initial={{ opacity: 0, y: 14 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.7, delay: 0.12, ease: EASE_OUT }}>
          {doc.lead}
        </motion.p>
        <motion.div className="legal-meta" initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.6, delay: 0.2, ease: EASE_OUT }}>
          <span className="legal-date"><Icon name="file" size={15} />Effective and last updated <time dateTime={LEGAL_UPDATED}>{LEGAL_UPDATED_LABEL}</time></span>
          <div className="legal-switch" role="navigation" aria-label="Legal pages">
            <Link to="/privacy" className={page === 'privacy' ? 'on' : ''} aria-current={page === 'privacy' ? 'page' : undefined}>Privacy</Link>
            <Link to="/terms" className={page === 'terms' ? 'on' : ''} aria-current={page === 'terms' ? 'page' : undefined}>Terms</Link>
          </div>
        </motion.div>
      </header>

      <section className="wrap" aria-labelledby="glance-h">
        <h2 id="glance-h" className="sr-only">At a glance</h2>
        <Stagger className="legal-glance" stagger={0.07} delay={0.15}>
          {doc.glance.map((g) => (
            <Item key={g.title}>
              <Spotlight className="card glance-card">
                <span className="glance-ic"><Icon name={g.icon} size={18} /></span>
                <h3>{g.title}</h3>
                <p>{g.text}</p>
              </Spotlight>
            </Item>
          ))}
        </Stagger>
      </section>

      <div className="wrap legal-layout">
        <aside className="legal-aside">
          <nav className="legal-toc" aria-label="On this page">
            <p className="legal-toc-h">On this page</p>
            <ol>
              {doc.sections.map((s, i) => (
                <li key={s.id}>
                  <a href={`#${s.id}`} className={active === s.id ? 'on' : ''} aria-current={active === s.id ? 'location' : undefined} onClick={(e) => jump(e, s.id)}>
                    <span className="n">{String(i + 1).padStart(2, '0')}</span>{s.title}
                  </a>
                </li>
              ))}
            </ol>
          </nav>
          <Link to={other.path} className="card legal-other">
            <span>Also read</span><b>{other.title}</b><Icon name="arrow" size={16} />
          </Link>
        </aside>

        <article className="prose legal-body">
          {doc.sections.map((s, i) => (
            <section key={s.id} id={s.id} className="legal-sec">
              <h2>
                <a className="anchor" href={`#${s.id}`} aria-label={`Link to ${s.title}`} onClick={(e) => jump(e, s.id)}>#</a>
                <span className="legal-n" aria-hidden="true">{String(i + 1).padStart(2, '0')}</span>{s.title}
              </h2>
              {s.body}
            </section>
          ))}
          <div className="card legal-cta">
            <div>
              <h2>Questions?</h2>
              <p>Open an issue on GitHub or reach the developer through {SITE.authorHost}. The source code is public, so you can check every statement on this page.</p>
            </div>
            <div className="legal-cta-actions">
              <a className="btn btn-primary" href={`${SITE.repo}/issues`} target="_blank" rel="noopener noreferrer"><Icon name="github" size={16} />Open an issue</a>
              <a className="btn btn-ghost" href={SITE.authorUrl} target="_blank" rel="noopener noreferrer">{SITE.authorHost}<Icon name="external" size={14} /></a>
            </div>
          </div>
        </article>
      </div>
    </main>
  );
}
