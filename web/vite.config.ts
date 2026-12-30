import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// During work on the page: "marginalia serve --port 8768" beside "pnpm dev"
export default defineConfig({
  plugins: [react()],
  server: {
    host: '127.0.0.1',
    port: 5174,
    proxy: {
      '/api': 'http://127.0.0.1:8768',
      '/picture': 'http://127.0.0.1:8768',
      '/gallery': 'http://127.0.0.1:8768',
    },
  },
  // the library that draws diagrams is large, and is loaded with the first diagram
  build: { chunkSizeWarningLimit: 3000 },
});
