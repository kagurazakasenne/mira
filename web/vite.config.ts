import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

// During `npm run dev` the API (including the /api/wall/live WebSocket) is
// proxied to a running Mira instance. Override with MIRA_API when needed.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, '.', 'MIRA_');
  const apiTarget = env.MIRA_API || 'http://127.0.0.1:8686';
  return {
    plugins: [react()],
    server: {
      port: 5173,
      proxy: {
        '/api': {
          target: apiTarget,
          changeOrigin: false,
          ws: true,
        },
      },
    },
    build: {
      target: 'es2022',
      sourcemap: false,
      cssCodeSplit: false,
      chunkSizeWarningLimit: 700,
    },
  };
});
