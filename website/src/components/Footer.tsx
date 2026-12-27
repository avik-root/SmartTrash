import { motion, useScroll, useTransform } from 'motion/react';
import { useRef } from 'react';
import { Link } from '../router';
import { SITE } from '../site';
import { Icon, ItsavikLogo, Logo } from './Icons';
import { ThemeSwitch } from './Theme';

const YEAR = new Date().getFullYear();

export function Footer() {
  const ref = useRef<HTMLElement>(null);
  const { scrollYProgress } = useScroll({ target: ref, offset: ['start end', 'end end'] });
  const y = useTransform(scrollYProgress, [0, 1], ['40%', '0%']);
  const opacity = useTransform(scrollYProgress, [0, 1], [0, 1]);
  return (
    <footer className="site-foot" ref={ref}>
      <div className="wrap foot-grid">
        <div className="foot-brand">
          <Link to="/" className="logo"><Logo /><span>SmartTrash</span></Link>
          <p>The safety-first disk cleaner for developer machines. Open source, offline, and careful by design.</p>
          <a className="foot-dev" href={SITE.authorUrl} target="_blank" rel="noopener noreferrer">
            <ItsavikLogo className="foot-dev-mark" size={34} />
            <span>Designed and developed by <b>{SITE.author}</b><small>{SITE.authorHost}</small></span>
            <Icon name="external" size={14} />
          </a>
        </div>
        <div><h4>Product</h4><Link to="/#features">Features</Link><Link to="/#interfaces">Interfaces</Link><Link to="/#safety">Safety model</Link><Link to="/#download">Download</Link><Link to="/#install">Build from source</Link></div>
        <div><h4>Docs</h4><Link to="/docs/quick-start">Quick start</Link><Link to="/docs/web-ui">Web UI</Link><Link to="/docs/cli">CLI reference</Link><Link to="/docs/troubleshooting">Troubleshooting</Link></div>
        <div><h4>Project</h4><a href={SITE.repo} target="_blank" rel="noopener noreferrer">GitHub</a><a href={`${SITE.repo}/blob/main/LICENSE`} target="_blank" rel="noopener noreferrer">MIT License</a><Link to="/docs/development">Contributing</Link><Link to="/docs/about">About</Link><Link to="/privacy">Privacy</Link><Link to="/terms">Terms</Link><a href={SITE.authorUrl} target="_blank" rel="noopener noreferrer">{SITE.authorHost}</a></div>
      </div>
      <div className="foot-word" aria-hidden="true"><motion.span style={{ y, opacity }}>SmartTrash</motion.span></div>
      <div className="wrap foot-bottom">
        <span>© {YEAR} {SITE.author} · <a href={SITE.authorUrl} target="_blank" rel="noopener noreferrer">{SITE.authorHost}</a>. Released under the MIT License.</span>
        <nav className="foot-legal" aria-label="Legal">
          <span>No tracking, no cookies, no analytics.</span>
          <Link to="/privacy">Privacy Policy</Link>
          <Link to="/terms">Terms and Conditions</Link>
        </nav>
        <ThemeSwitch />
      </div>
    </footer>
  );
}
