#!/usr/bin/env node
// Renders every route of the built site to static HTML, so each page is fast,
// indexable and readable without JavaScript. React then hydrates it.
//
//   vite build && vite build --ssr src/entry-server.tsx --outDir .ssr && node scripts/prerender.mjs
//   SITE_URL=https://example.com ...   absolute canonical URLs, Open Graph images and a sitemap
//
// On Vercel the production domain (VERCEL_PROJECT_PRODUCTION_URL) is used
// when SITE_URL is not set.

import { execFileSync } from 'node:child_process';
import { mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..');
const DIST = join(ROOT, 'dist');
const SSR = join(ROOT, '.ssr');
const SITE = (process.env.SITE_URL
  || (process.env.VERCEL_PROJECT_PRODUCTION_URL ? `https://${process.env.VERCEL_PROJECT_PRODUCTION_URL}` : '')).replace(/\/+$/, '');
const REPO = 'https://github.com/avik-root/SmartTrash';
const AUTHOR = { '@type': 'Person', '@id': 'https://itsavik.com/#person', name: 'itsavik', url: 'https://itsavik.com' };
const OG_ALT = 'SmartTrash, the safety-first disk cleaner for developers: a terminal scan of rebuildable folders.';
const TODAY = new Date().toISOString().slice(0, 10);

const esc = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
const abs = (path) => (SITE ? SITE + path : path);
const template = readFileSync(join(DIST, 'index.html'), 'utf8');
const { render, routes } = await import(pathToFileURL(join(SSR, 'entry-server.js')).href);

// The last commit that touched a file, for dateModified and <lastmod>.
const gitDates = new Map();
function lastModified(head) {
  if (head.modified) return head.modified;
  const file = head.source;
  if (!file) return null;
  if (!gitDates.has(file)) {
    let d = null;
    try { d = execFileSync('git', ['log', '-1', '--format=%cs', '--', file], { cwd: ROOT, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim() || null; } catch { /* no git */ }
    gitDates.set(file, d);
  }
  return gitDates.get(file);
}

// The two fonts above the fold, preloaded so text renders in its final face.
const assets = readdirSync(join(DIST, 'assets'));
const preloads = ['inter-latin-wght-normal', 'space-grotesk-latin-wght-normal']
  .map((name) => assets.find((f) => f.startsWith(name) && f.endsWith('.woff2')))
  .filter(Boolean)
  .map((f) => `<link rel="preload" href="/assets/${f}" as="font" type="font/woff2" crossorigin>`);

function structuredData(head) {
  const site = { '@type': 'WebSite', '@id': abs('/#website'), name: 'SmartTrash', url: abs('/'), inLanguage: 'en', publisher: { '@id': AUTHOR['@id'] } };
  const graph = [site, AUTHOR];
  const url = head.path ? abs(head.path) : null;
  if (head.kind === 'home') {
    graph.push({
      '@type': 'SoftwareApplication', '@id': abs('/#app'), name: 'SmartTrash', url: abs('/'), description: head.description,
      applicationCategory: 'DeveloperApplication', applicationSubCategory: 'Disk cleaner', operatingSystem: 'macOS, Linux, Windows',
      isAccessibleForFree: true, license: `${REPO}/blob/main/LICENSE`, installUrl: abs('/docs/quick-start'), downloadUrl: REPO,
      softwareHelp: { '@type': 'CreativeWork', url: abs('/docs') }, image: abs('/og.png'), screenshot: abs('/og.png'),
      author: { '@id': AUTHOR['@id'] }, offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' },
    }, {
      '@type': 'SoftwareSourceCode', name: 'SmartTrash', codeRepository: REPO, programmingLanguage: 'Go',
      license: 'https://opensource.org/licenses/MIT', author: { '@id': AUTHOR['@id'] }, targetProduct: { '@id': abs('/#app') },
    });
  } else if (url) {
    const modified = lastModified(head);
    graph.push({
      '@type': head.kind === 'doc' ? 'TechArticle' : 'WebPage', '@id': `${url}#page`, url, name: head.title, headline: head.title.replace(/ · SmartTrash.*$/, ''),
      description: head.description, inLanguage: 'en', isPartOf: { '@id': site['@id'] }, author: { '@id': AUTHOR['@id'] },
      ...(head.section ? { articleSection: head.section } : {}), ...(modified ? { dateModified: modified } : {}),
      breadcrumb: { '@id': `${url}#breadcrumb` },
    }, {
      '@type': 'BreadcrumbList', '@id': `${url}#breadcrumb`,
      itemListElement: [{ name: 'Home', path: '/' }, ...head.crumbs].map((c, i) => ({ '@type': 'ListItem', position: i + 1, name: c.name, item: abs(c.path) })),
    });
  }
  return `<script type="application/ld+json">${JSON.stringify({ '@context': 'https://schema.org', '@graph': graph }).replace(/</g, '\\u003c')}</script>`;
}

function headTags(head) {
  const url = SITE && head.path ? abs(head.path) : '';
  const image = SITE ? `${SITE}/og.png` : '';
  return [
    `<title>${esc(head.title)}</title>`,
    `<meta name="description" content="${esc(head.description)}">`,
    head.path ? '<meta name="robots" content="index, follow, max-image-preview:large, max-snippet:-1">' : '<meta name="robots" content="noindex, follow">',
    url ? `<link rel="canonical" href="${url}">` : '',
    `<meta property="og:type" content="${head.kind === 'doc' ? 'article' : 'website'}">`,
    '<meta property="og:site_name" content="SmartTrash">',
    '<meta property="og:locale" content="en_US">',
    `<meta property="og:title" content="${esc(head.title)}">`,
    `<meta property="og:description" content="${esc(head.description)}">`,
    url ? `<meta property="og:url" content="${url}">` : '',
    image ? `<meta property="og:image" content="${image}">` : '',
    image ? '<meta property="og:image:type" content="image/png">' : '',
    image ? '<meta property="og:image:width" content="1200">' : '',
    image ? '<meta property="og:image:height" content="630">' : '',
    image ? `<meta property="og:image:alt" content="${esc(OG_ALT)}">` : '',
    '<meta name="twitter:card" content="summary_large_image">',
    `<meta name="twitter:title" content="${esc(head.title)}">`,
    `<meta name="twitter:description" content="${esc(head.description)}">`,
    image ? `<meta name="twitter:image" content="${image}">` : '',
    image ? `<meta name="twitter:image:alt" content="${esc(OG_ALT)}">` : '',
    ...preloads,
    structuredData(head),
  ].filter(Boolean).join('\n');
}

let n = 0;
const pages = [];
for (const route of routes) {
  const { html, head } = await render(route);
  const page = template.replace('<!--head-->', headTags(head)).replace('<!--app-->', html);
  const file = route === '/' ? 'index.html' : route === '/404' ? '404.html' : route === '/docs' ? 'docs/index.html' : `${route.slice(1)}.html`;
  mkdirSync(dirname(join(DIST, file)), { recursive: true });
  writeFileSync(join(DIST, file), page);
  if (head.path) pages.push({ path: head.path, modified: lastModified(head) });
  n++;
}

if (SITE) {
  const urls = pages.map((p) => `  <url><loc>${SITE}${p.path}</loc><lastmod>${p.modified || TODAY}</lastmod></url>`);
  writeFileSync(join(DIST, 'sitemap.xml'), `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.join('\n')}\n</urlset>\n`);
}
writeFileSync(join(DIST, 'robots.txt'), `User-agent: *\nAllow: /\nDisallow: /404\n${SITE ? `\nSitemap: ${SITE}/sitemap.xml\n` : ''}`);
rmSync(SSR, { recursive: true, force: true });
console.log(`Prerendered ${n} pages into dist/${SITE ? ` for ${SITE}, with a sitemap of ${pages.length} URLs` : ''}`);
