import { renderToString } from 'react-dom/server';
import App from './App';
import { docUrl, normalize, resolve } from './router';
import { docs, loadDoc } from './docs';
import { headFor } from './head';

export const routes = ['/', ...docs.map((d) => docUrl(d.slug)), '/privacy', '/terms', '/404'];

export async function render(url: string) {
  const path = normalize(url);
  const route = resolve(path);
  if (route.kind === 'doc') await loadDoc(route.slug);
  const html = renderToString(<App initial={{ path, hash: '' }} />);
  return { html, head: headFor(route), status: route.kind === 'notfound' ? 404 : 200 };
}
