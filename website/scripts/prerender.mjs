#!/usr/bin/env node
// Renders every route of the built site to static HTML, so each page is fast,
// indexable and readable without JavaScript. React then hydrates it.
//
//   vite build && vite build --ssr src/entry-server.tsx --outDir .ssr && node scripts/prerender.mjs
//   SITE_URL=https://example.com ...   absolute canonical URLs and a sitemap

import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..');
const DIST = join(ROOT, 'dist');
const SSR = join(ROOT, '.ssr');
const SITE = (process.env.SITE_URL
  || (process.env.VERCEL_PROJECT_PRODUCTION_URL ? `https://${process.env.VERCEL_PROJECT_PRODUCTION_URL}` : '')).replace(/\/+$/, '');
const REPO = 'https://github.com/avik-root/SmartTrash';

const esc = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
const template = readFileSync(join(DIST, 'index.html'), 'utf8');
const { render, routes } = await import(pathToFileURL(join(SSR, 'entry-server.js')).href);

function headTags(head, path) {
  const url = SITE ? SITE + (path === '/404' ? '' : path) : '';
  const ld = head.home ? `<script type="application/ld+json">${JSON.stringify({
    '@context': 'https://schema.org', '@type': 'SoftwareApplication', name: 'SmartTrash',
    applicationCategory: 'DeveloperApplication', operatingSystem: 'macOS, Linux, Windows', description: head.description,
    license: 'https://opensource.org/licenses/MIT', codeRepository: REPO,
    author: { '@type': 'Person', name: 'itsavik', url: 'https://itsavik.com' },
    offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' },
  }).replace(/</g, '\\u003c')}</script>` : '';
  return [
    `<title>${esc(head.title)}</title>`,
    `<meta name="description" content="${esc(head.description)}">`,
    url && path !== '/404' ? `<link rel="canonical" href="${url}">` : '',
    path === '/404' ? '<meta name="robots" content="noindex">' : '',
    '<meta property="og:type" content="website">',
    '<meta property="og:site_name" content="SmartTrash">',
    `<meta property="og:title" content="${esc(head.title)}">`,
    `<meta property="og:description" content="${esc(head.description)}">`,
    url ? `<meta property="og:url" content="${url}">` : '',
    `<meta property="og:image" content="${SITE}/og.png">`,
    '<meta property="og:image:width" content="1200">',
    '<meta property="og:image:height" content="630">',
    '<meta name="twitter:card" content="summary_large_image">',
    ld,
  ].filter(Boolean).join('\n');
}

let n = 0;
for (const route of routes) {
  const { html, head } = await render(route);
  const page = template.replace('<!--head-->', headTags(head, route)).replace('<!--app-->', html);
  const file = route === '/' ? 'index.html' : route === '/404' ? '404.html' : route === '/docs' ? 'docs/index.html' : `${route.slice(1)}.html`;
  mkdirSync(dirname(join(DIST, file)), { recursive: true });
  writeFileSync(join(DIST, file), page);
  n++;
}

const pages = routes.filter((r) => r !== '/404');
if (SITE) {
  writeFileSync(join(DIST, 'sitemap.xml'), `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${pages.map((u) => `  <url><loc>${SITE}${u}</loc></url>`).join('\n')}\n</urlset>\n`);
}
writeFileSync(join(DIST, 'robots.txt'), `User-agent: *\nAllow: /\n${SITE ? `Sitemap: ${SITE}/sitemap.xml\n` : ''}`);
rmSync(SSR, { recursive: true, force: true });
console.log(`Prerendered ${n} pages into dist/${SITE ? ` for ${SITE}` : ''}`);
