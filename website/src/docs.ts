import { docs, sections, type DocMeta } from 'virtual:docs-meta';

export interface TocEntry { lvl: number; id: string; text: string }
export interface DocContent { html: string; toc: TocEntry[] }
export type { DocMeta };
export { docs, sections };

const loaders = import.meta.glob<DocContent>('../content/docs/*.html', { query: '?doc', import: 'default' });
const bySlug = new Map(Object.entries(loaders).map(([file, load]) => [file.replace(/^.*\/(.+)\.html$/, '$1'), load]));
const cache = new Map<string, DocContent>();

export const docMeta = (slug: string) => docs.find((d) => d.slug === slug);
export const cachedDoc = (slug: string) => cache.get(slug);

export async function loadDoc(slug: string): Promise<DocContent> {
  const hit = cache.get(slug);
  if (hit) return hit;
  const load = bySlug.get(slug);
  if (!load) throw new Error(`no such doc: ${slug}`);
  const doc = await load();
  cache.set(slug, doc);
  return doc;
}
