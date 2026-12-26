import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { docsPlugin } from './build/docs-plugin.ts';

const root = fileURLToPath(new URL('.', import.meta.url));

export default defineConfig({
  plugins: [react(), docsPlugin(root)],
  build: {
    target: 'es2022',
    cssCodeSplit: true,
    assetsInlineLimit: 0, // fonts and images stay files, which the CSP prefers
  },
  server: { port: 5173, host: '127.0.0.1' },
});
