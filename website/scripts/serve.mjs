#!/usr/bin/env node
// Serves dist/ locally the way Vercel does (clean URLs, 404.html).
//   node scripts/serve.mjs [port]
import { createServer } from 'node:http';
import { readFile, stat } from 'node:fs/promises';
import { readFileSync } from 'node:fs';
import { extname, join, normalize, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

const DIST = fileURLToPath(new URL('../dist/', import.meta.url));
const PORT = Number(process.argv[2] || process.env.PORT || 4173);
const TYPES = {
  '.html': 'text/html; charset=utf-8', '.css': 'text/css; charset=utf-8', '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json', '.woff2': 'font/woff2', '.svg': 'image/svg+xml', '.png': 'image/png', '.txt': 'text/plain; charset=utf-8', '.xml': 'application/xml',
  '.ico': 'image/x-icon', '.webmanifest': 'application/manifest+json',
};

// Apply the same headers Vercel would, from vercel.json (CSP included), so
// problems show up locally. Upgrade-insecure-requests is dropped for http.
const rules = JSON.parse(readFileSync(new URL('../vercel.json', import.meta.url), 'utf8')).headers || [];
const matchers = rules.map((r) => ({ re: new RegExp(`^${r.source.replace(/\(\.\*\)/g, '.*')}$`), headers: r.headers }));
function headersFor(path) {
  const out = {};
  for (const m of matchers) if (m.re.test(path)) for (const h of m.headers) out[h.key] = h.value;
  if (out['Content-Security-Policy']) out['Content-Security-Policy'] = out['Content-Security-Policy'].replace(/;\s*upgrade-insecure-requests/, '');
  delete out['Strict-Transport-Security'];
  return out;
}

async function resolve(urlPath) {
  const clean = normalize(decodeURIComponent(urlPath)).replace(/^([/\\])+/, '');
  if (clean.split(sep).includes('..')) return null;
  for (const cand of [clean, `${clean}.html`, join(clean, 'index.html')]) {
    const file = join(DIST, cand);
    try { if ((await stat(file)).isFile()) return file; } catch { /* next */ }
  }
  return null;
}

createServer(async (req, res) => {
  const path = new URL(req.url, 'http://localhost').pathname;
  const file = await resolve(path === '/' ? 'index.html' : path);
  const target = file || join(DIST, '404.html');
  try {
    const body = await readFile(target);
    res.writeHead(file ? 200 : 404, { ...headersFor(path), 'Content-Type': TYPES[extname(target)] || 'application/octet-stream' });
    res.end(body);
  } catch {
    res.writeHead(500).end('build the site first: npm run build');
  }
}).listen(PORT, '127.0.0.1', () => console.log(`SmartTrash website on http://127.0.0.1:${PORT}`));
