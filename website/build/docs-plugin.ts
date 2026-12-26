// Vite plugin for the documentation.
//
// content/docs/<slug>.html files start with an HTML comment of "key: value"
// lines (title, nav, description). The plugin serves:
//
//   virtual:docs-meta           the navigation and page metadata (small, every page)
//   content/docs/x.html?doc     one page: processed HTML and its table of contents
//   /search-index.json          the full-text search index (dev server and build)

import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Plugin } from 'vite';
import { codeBlockHTML } from '../src/lib/highlight.ts';

export const DOCS_NAV = [
  { title: 'Getting started', pages: ['index', 'quick-start', 'install-macos', 'install-linux', 'install-windows'] },
  { title: 'Using SmartTrash', pages: ['terminal-ui', 'web-ui', 'cli', 'cleaning'] },
  { title: 'How it works', pages: ['detection', 'safety', 'security'] },
  { title: 'Reference', pages: ['configuration', 'troubleshooting', 'faq'] },
  { title: 'Project', pages: ['development', 'about'] },
];

export interface TocEntry { lvl: number; id: string; text: string }

const strip = (s: string) => s.replace(/<[^>]+>/g, ' ').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"')
  .replace(/&#39;/g, "'").replace(/&nbsp;/g, ' ').replace(/&amp;/g, '&').replace(/\s+/g, ' ').trim();
const slugify = (s: string) => s.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '') || 'section';
export const docUrl = (slug: string) => (slug === 'index' ? '/docs' : `/docs/${slug}`);

function parse(file: string) {
  const raw = readFileSync(file, 'utf8');
  const m = raw.match(/^<!--([\s\S]*?)-->\s*/);
  const meta: Record<string, string> = {};
  if (m) {
    for (const line of m[1].split('\n')) {
      const i = line.indexOf(':');
      if (i > 0) meta[line.slice(0, i).trim()] = line.slice(i + 1).trim();
    }
  }
  return { meta, body: m ? raw.slice(m[0].length) : raw };
}

function processBody(src: string) {
  const toc: TocEntry[] = [];
  const used = new Set<string>();
  let html = src.replace(/<pre><code(?: class="lang-([\w-]+)")?>([\s\S]*?)<\/code><\/pre>/g,
    (_m, lang, code) => codeBlockHTML(lang || 'text', code.replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&amp;/g, '&')));
  html = html.replace(/<table>/g, '<div class="table-wrap"><table>').replace(/<\/table>/g, '</table></div>');
  html = html.replace(/<h([23])(?: id="([^"]+)")?>([\s\S]*?)<\/h\1>/g, (_m, lvl, id, inner) => {
    const base = id || slugify(strip(inner));
    let slug = base;
    let n = 2;
    while (used.has(slug)) slug = `${base}-${n++}`;
    used.add(slug);
    toc.push({ lvl: Number(lvl), id: slug, text: strip(inner) });
    return `<h${lvl} id="${slug}"><a class="anchor" href="#${slug}" aria-label="Link to this section">#</a>${inner}</h${lvl}>`;
  });
  return { html, toc };
}

export function docsPlugin(root: string): Plugin {
  const dir = join(root, 'content', 'docs');
  const META = '\0virtual:docs-meta';

  const meta = () => DOCS_NAV.flatMap((sec) => sec.pages.map((slug) => {
    const { meta: m } = parse(join(dir, `${slug}.html`));
    if (!m.title) throw new Error(`content/docs/${slug}.html has no title`);
    return { slug, title: m.title, nav: m.nav || m.title, description: m.description || '', section: sec.title };
  }));

  const searchIndex = () => JSON.stringify(meta().map((d) => {
    const { html, toc } = processBody(parse(join(dir, `${d.slug}.html`)).body);
    const text = strip(html.replace(/<a class="anchor"[^>]*>#<\/a>/g, '').replace(/<div class="code-head">[\s\S]*?<\/div>/g, ''));
    return { u: docUrl(d.slug), t: d.title, s: d.section, h: toc.map((t) => [t.id, t.text]), x: text.slice(0, 6000) };
  }));

  return {
    name: 'smarttrash-docs',
    enforce: 'pre',
    resolveId(id) {
      if (id === 'virtual:docs-meta') return META;
      return null;
    },
    load(id) {
      if (id === META) {
        for (const sec of DOCS_NAV) for (const slug of sec.pages) this.addWatchFile(join(dir, `${slug}.html`));
        return `export const sections = ${JSON.stringify(DOCS_NAV)};\nexport const docs = ${JSON.stringify(meta())};\n`;
      }
      if (id.endsWith('.html?doc')) {
        const file = id.slice(0, -'?doc'.length);
        this.addWatchFile(file);
        return `export default ${JSON.stringify(processBody(parse(file).body))};\n`;
      }
      return null;
    },
    configureServer(server) {
      server.middlewares.use('/search-index.json', (_req, res) => {
        res.setHeader('Content-Type', 'application/json');
        res.end(searchIndex());
      });
    },
    generateBundle() {
      if (this.environment && this.environment.name !== 'client') return;
      this.emitFile({ type: 'asset', fileName: 'search-index.json', source: searchIndex() });
    },
  };
}
