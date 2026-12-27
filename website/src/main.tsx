import { hydrateRoot, createRoot } from 'react-dom/client';
import { preloadFeatures } from 'motion/react';
import App from './App';
import { currentLoc, resolve } from './router';
import { loadDoc } from './docs';
import './styles/base.css';
import './styles/home.css';
import './styles/docs.css';
import './styles/legal.css';
import './styles/light.css';

document.documentElement.classList.replace('no-js', 'js');

const initial = currentLoc();
const route = resolve(initial.path);
// The prerendered doc page already shows its content; load the same module
// before hydrating, so the first client render matches it.
if (route.kind === 'doc') await loadDoc(route.slug).catch(() => undefined);

const root = document.getElementById('root')!;
if (root.firstElementChild) hydrateRoot(root, <App initial={initial} />);
else createRoot(root).render(<App initial={initial} />);

void preloadFeatures();
