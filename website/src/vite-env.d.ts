/// <reference types="vite/client" />

declare module 'virtual:docs-meta' {
  export interface DocMeta { slug: string; title: string; nav: string; description: string; section: string }
  export const sections: { title: string; pages: string[] }[];
  export const docs: DocMeta[];
}
