import { motion } from 'motion/react';
import { useLayoutEffect } from 'react';
import { Icon } from '../components/Icons';
import { useSearch } from '../components/Search';
import { EASE_OUT } from '../components/ui';
import { Link, applyPendingScroll } from '../router';

const useIsoLayoutEffect = typeof window === 'undefined' ? () => {} : useLayoutEffect;

export default function NotFound() {
  const { open } = useSearch();
  useIsoLayoutEffect(() => { applyPendingScroll(); }, []);
  return (
    <main id="main" className="nf">
      <div className="nf-bg" aria-hidden="true" data-anim=""><i /><i /></div>
      <motion.div className="nf-card" initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.6, ease: EASE_OUT }}>
        <div className="nf-bin" aria-hidden="true" data-anim=""><span className="lid" /><span className="can"><Icon name="trash" size={56} strokeWidth={1.4} /></span></div>
        <h1><span className="silver">404</span></h1>
        <p className="nf-title">This page is not here.</p>
        <p>It was never in the Trash either: SmartTrash only removes what can be rebuilt. Try the docs or search for what you need.</p>
        <div className="hero-cta">
          <Link to="/" className="btn btn-primary"><Icon name="left" size={16} />Back to home</Link>
          <Link to="/docs" className="btn btn-ghost"><Icon name="book" size={16} />Documentation</Link>
          <button type="button" className="btn btn-ghost" onClick={open}><Icon name="search" size={16} />Search</button>
        </div>
      </motion.div>
    </main>
  );
}
