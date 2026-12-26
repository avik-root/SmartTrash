import { HOME_DESCRIPTION } from './site';
import { docMeta } from './docs';
import type { Route } from './router';

export interface HeadInfo { title: string; description: string; home: boolean }

export function headFor(route: Route): HeadInfo {
  if (route.kind === 'home') return { title: 'SmartTrash: the safety-first disk cleaner for developers', description: HOME_DESCRIPTION, home: true };
  if (route.kind === 'doc') {
    const d = docMeta(route.slug);
    return { title: `${d?.title ?? 'Docs'} · SmartTrash docs`, description: d?.description || HOME_DESCRIPTION, home: false };
  }
  return { title: 'Page not found · SmartTrash', description: 'This page does not exist. Find what you need in the SmartTrash documentation.', home: false };
}
