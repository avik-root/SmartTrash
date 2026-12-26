import { AnimatePresence, motion } from 'motion/react';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { Icon, ItsavikLogo } from '../components/Icons';
import { useSearch } from '../components/Search';
import { EASE_OUT } from '../components/ui';
import { cachedDoc, docMeta, docs, loadDoc, sections, type DocContent, type TocEntry } from '../docs';
import { OsOnly, useOs, type OS } from '../os';
import { Link, applyPendingScroll, docUrl, scrollToHash, useRouter } from '../router';
import { SITE } from '../site';

const useIsoLayoutEffect = typeof window === 'undefined' ? useEffect : useLayoutEffect;

function Sidebar({ slug, onPick }: { slug: string; onPick?: () => void }) {
  return (
    <nav className="docs-nav-inner" aria-label="Documentation">
      {sections.map((sec) => (
        <div className="dn-sec" key={sec.title}>
          <h5>{sec.title}</h5>
          <ul>
            {sec.pages.map((p) => {
              const d = docMeta(p)!;
              const on = p === slug;
              return (
                <li key={p}>
                  <Link to={docUrl(p)} aria-current={on ? 'page' : undefined} className={on ? 'on' : ''} onClick={onPick}>
                    {on && <motion.span layoutId={onPick ? 'dn-active-m' : 'dn-active'} className="dn-active" transition={{ type: 'spring', bounce: 0.15, duration: 0.45 }} />}
                    <span className="dn-label">{d.nav}</span>
                  </Link>
                </li>
              );
            })}
          </ul>
        </div>
      ))}
      <a className="dn-dev" href={SITE.authorUrl} target="_blank" rel="noopener noreferrer"><ItsavikLogo className="dn-dev-mark" size={22} /><span>Built by <b>{SITE.author}</b> · {SITE.authorHost}</span></a>
    </nav>
  );
}

function syncTabs(root: HTMLElement, os: OS) {
  root.querySelectorAll<HTMLElement>('[data-tabs]').forEach((g) => {
    const tabs = [...g.querySelectorAll<HTMLElement>('[data-tab]')];
    const want = g.dataset.sync === 'os' && tabs.some((t) => t.dataset.tab === os) ? os : (g.dataset.current || tabs[0]?.dataset.tab);
    g.dataset.current = want;
    tabs.forEach((t) => { const on = t.dataset.tab === want; t.setAttribute('aria-selected', String(on)); t.tabIndex = on ? 0 : -1; });
    g.querySelectorAll<HTMLElement>('[data-panel]').forEach((p) => { p.hidden = p.dataset.panel !== want; });
  });
}

function Toc({ toc, root }: { toc: TocEntry[]; root: HTMLElement }) {
  const [active, setActive] = useState<string | null>(null);
  useEffect(() => {
    const heads = [...root.querySelectorAll<HTMLElement>('h2[id], h3[id]')];
    const seen = new Map<string, boolean>();
    const io = new IntersectionObserver((entries) => {
      for (const e of entries) seen.set(e.target.id, e.isIntersecting);
      const first = heads.find((h) => seen.get(h.id));
      if (first) setActive(first.id);
      else {
        const above = heads.filter((h) => h.getBoundingClientRect().top < 120).pop();
        if (above) setActive(above.id);
      }
    }, { rootMargin: '-80px 0px -60% 0px' });
    heads.forEach((h) => io.observe(h));
    return () => io.disconnect();
  }, [toc, root]);
  const items = toc.filter((t) => t.lvl <= 3);
  if (!items.length) return null;
  return (
    <>
      <h5>On this page</h5>
      <ul>
        {items.map((t) => (
          <li key={t.id} className={`l${t.lvl} ${active === t.id ? 'on' : ''}`}>
            {active === t.id && <motion.span layoutId="toc-active" className="toc-active" transition={{ type: 'spring', bounce: 0.15, duration: 0.4 }} />}
            <a href={`#${t.id}`} onClick={(e) => { e.preventDefault(); history.replaceState(history.state, '', `#${t.id}`); scrollToHash(t.id); setActive(t.id); }}>{t.text}</a>
          </li>
        ))}
      </ul>
    </>
  );
}

/** One page's HTML. It mounts fresh for each page, so its handlers always
 *  belong to the content on screen. */
function DocBody({ doc, onEl }: { doc: DocContent; onEl: (el: HTMLElement | null) => void }) {
  const ref = useRef<HTMLDivElement>(null);
  const { navigate } = useRouter();
  const { os, setOs } = useOs();
  const osRef = useRef(os);
  osRef.current = os;

  useIsoLayoutEffect(() => {
    onEl(ref.current);
    applyPendingScroll();
    return () => onEl(null);
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => { if (ref.current) syncTabs(ref.current, os); }, [os]);

  useEffect(() => {
    const root = ref.current;
    if (!root) return;
    const onClick = (e: MouseEvent) => {
      const t = e.target as HTMLElement;
      const copy = t.closest<HTMLButtonElement>('button.copy');
      if (copy) {
        const text = copy.closest('.code')?.querySelector('pre')?.innerText ?? '';
        void navigator.clipboard?.writeText(text).then(() => {
          copy.classList.add('done');
          const label = copy.querySelector('span');
          if (label) label.textContent = 'Copied';
          setTimeout(() => { copy.classList.remove('done'); if (label) label.textContent = 'Copy'; }, 1600);
        });
        return;
      }
      const tab = t.closest<HTMLElement>('[data-tab]');
      if (tab) {
        const g = tab.closest<HTMLElement>('[data-tabs]');
        if (g?.dataset.sync === 'os') setOs(tab.dataset.tab as OS);
        else if (g) { g.dataset.current = tab.dataset.tab; syncTabs(root, osRef.current); }
        return;
      }
      const a = t.closest('a');
      const href = a?.getAttribute('href');
      if (!a || !href || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
      if (href.startsWith('#')) { e.preventDefault(); history.replaceState(history.state, '', href); scrollToHash(href.slice(1)); }
      else if (href.startsWith('/')) { e.preventDefault(); navigate(href); }
    };
    const onKey = (e: KeyboardEvent) => {
      const tab = (e.target as HTMLElement).closest<HTMLElement>('[role="tab"][data-tab]');
      if (!tab || (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft')) return;
      const tabs = [...(tab.parentElement?.querySelectorAll<HTMLElement>('[data-tab]') ?? [])];
      const n = tabs[(tabs.indexOf(tab) + (e.key === 'ArrowRight' ? 1 : -1) + tabs.length) % tabs.length];
      n.click(); n.focus(); e.preventDefault();
    };
    root.addEventListener('click', onClick);
    root.addEventListener('keydown', onKey);
    return () => { root.removeEventListener('click', onClick); root.removeEventListener('keydown', onKey); };
  }, [navigate, setOs]);

  return <div ref={ref} className="prose-body" dangerouslySetInnerHTML={{ __html: doc.html }} />;
}

export default function DocsPage({ slug }: { slug: string }) {
  const meta = docMeta(slug)!;
  const [, bump] = useState(0);
  const doc = cachedDoc(slug);
  const [bodyEl, setBodyEl] = useState<HTMLElement | null>(null);
  const [drawer, setDrawer] = useState(false);
  const { open: openSearch } = useSearch();
  const order = docs.map((d) => d.slug);
  const idx = order.indexOf(slug);
  const prev = idx > 0 ? docMeta(order[idx - 1]) : undefined;
  const next = idx < order.length - 1 ? docMeta(order[idx + 1]) : undefined;

  useEffect(() => {
    setDrawer(false);
    if (doc) return;
    let live = true;
    void loadDoc(slug).then(() => { if (live) bump((n) => n + 1); });
    return () => { live = false; };
  }, [slug, doc]);

  useEffect(() => {
    document.body.classList.toggle('drawer-open', drawer);
    if (!drawer) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') setDrawer(false); };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [drawer]);

  return (
    <div className="docs">
      <div className="docs-glow" aria-hidden="true" />
      <div className="docs-bar wrap">
        <button className="btn btn-ghost btn-sm" type="button" onClick={() => setDrawer(true)} aria-expanded={drawer} aria-controls="docs-drawer"><Icon name="menu" size={16} />Menu</button>
        <span className="docs-bar-title">{meta.section} / {meta.nav}</span>
      </div>
      <div className="docs-shell wrap">
        <aside className="docs-nav">
          <button type="button" className="docs-search" onClick={openSearch}><Icon name="search" size={15} /><span>Search</span><kbd><OsOnly os="macos">⌘</OsOnly><OsOnly os={['linux', 'windows']}>Ctrl</OsOnly> K</kbd></button>
          <Sidebar slug={slug} />
        </aside>
        <main className="docs-main" id="main">
          <AnimatePresence mode="wait" initial={false}>
            <motion.div key={slug} initial={{ opacity: 0, y: 14 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -8 }} transition={{ duration: 0.28, ease: EASE_OUT }}>
              <nav className="crumbs" aria-label="Breadcrumb"><Link to="/docs">Docs</Link><Icon name="chevronRight" size={13} /><span>{meta.section}</span></nav>
              <article className="prose">
                <h1>{meta.title}</h1>
                {meta.description && <p className="lede">{meta.description}</p>}
                {doc ? <DocBody doc={doc} onEl={setBodyEl} /> : <div className="prose-loading" aria-busy="true" aria-label="Loading"><i /><i /><i /><i /></div>}
              </article>
              <div className="page-meta">
                <a href={`${SITE.repo}/blob/main/website/content/docs/${slug}.html`} target="_blank" rel="noopener noreferrer"><Icon name="edit" size={15} />Edit this page on GitHub</a>
              </div>
              <nav className="pager" aria-label="Pages">
                {prev ? <Link className="prev" to={docUrl(prev.slug)}><span><Icon name="left" size={14} />Previous</span><b>{prev.nav}</b></Link> : <span />}
                {next ? <Link className="next" to={docUrl(next.slug)}><span>Next<Icon name="arrow" size={14} /></span><b>{next.nav}</b></Link> : <span />}
              </nav>
            </motion.div>
          </AnimatePresence>
        </main>
        <aside className="toc" aria-label="On this page">
          {doc && bodyEl && <Toc key={slug} toc={doc.toc} root={bodyEl} />}
          <a className="toc-dev" href={SITE.authorUrl} target="_blank" rel="noopener noreferrer">
            <ItsavikLogo className="toc-dev-mark" size={30} />
            <span>SmartTrash is built by <b>{SITE.author}</b><small>{SITE.authorHost}</small></span>
          </a>
        </aside>
      </div>
      <AnimatePresence>
        {drawer && (
          <>
            <motion.div key="scrim" className="drawer-scrim" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} onClick={() => setDrawer(false)} />
            <motion.aside key="drawer" id="docs-drawer" className="docs-drawer" role="dialog" aria-modal="true" aria-label="Documentation"
              initial={{ x: '-100%' }} animate={{ x: 0 }} exit={{ x: '-100%' }} transition={{ duration: 0.32, ease: EASE_OUT }}>
              <div className="drawer-head"><b>Documentation</b><button type="button" className="icon-btn" onClick={() => setDrawer(false)} aria-label="Close menu"><Icon name="close" /></button></div>
              <Sidebar slug={slug} onPick={() => setDrawer(false)} />
            </motion.aside>
          </>
        )}
      </AnimatePresence>
    </div>
  );
}
