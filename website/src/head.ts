// Title, description and structured-data facts for each page. The prerender
// script turns this into <head> tags (canonical, Open Graph, Twitter, JSON-LD);
// App.tsx updates the title, description and canonical on client navigation.
import { HOME_DESCRIPTION, HOME_TITLE } from './site';
import { docMeta } from './docs';
import { LEGAL, LEGAL_UPDATED } from './legal';
import { docUrl, type Route } from './router';

export interface Crumb { name: string; path: string }
export interface HeadInfo {
  title: string;
  description: string;
  home: boolean;
  kind: Route['kind'];
  /** Canonical path, or null for pages that should not be indexed. */
  path: string | null;
  crumbs: Crumb[];
  /** Docs section, for articles. */
  section?: string;
  /** Source file, for the last-modified date. */
  source?: string;
  /** A fixed last-modified date (YYYY-MM-DD). */
  modified?: string;
}

export function headFor(route: Route): HeadInfo {
  if (route.kind === 'home') {
    return { title: HOME_TITLE, description: HOME_DESCRIPTION, home: true, kind: 'home', path: '/', crumbs: [] };
  }
  if (route.kind === 'doc') {
    const d = docMeta(route.slug);
    const path = docUrl(route.slug);
    const crumbs: Crumb[] = [{ name: 'Docs', path: '/docs' }];
    if (route.slug !== 'index') crumbs.push({ name: d?.title ?? 'Docs', path });
    return {
      title: route.slug === 'index' ? 'Documentation · SmartTrash' : `${d?.title ?? 'Docs'} · SmartTrash docs`,
      description: d?.description || HOME_DESCRIPTION,
      home: false, kind: 'doc', path, crumbs, section: d?.section,
      source: `content/docs/${route.slug}.html`,
    };
  }
  if (route.kind === 'legal') {
    const l = LEGAL[route.page];
    return {
      title: `${l.title} · SmartTrash`, description: l.description, home: false, kind: 'legal', path: l.path,
      crumbs: [{ name: l.title, path: l.path }], modified: LEGAL_UPDATED,
    };
  }
  return {
    title: 'Page not found · SmartTrash',
    description: 'This page does not exist. Find what you need in the SmartTrash documentation.',
    home: false, kind: 'notfound', path: null, crumbs: [],
  };
}

