import { defineConfig } from 'vite';

const proxy = {
  '^/api/v1(?:/|$)': {
    target: process.env.RADISHFORGE_API_ORIGIN ?? 'http://127.0.0.1:8080',
    changeOrigin: false,
  },
};

export default defineConfig({
  server: { host: '127.0.0.1', strictPort: true, proxy },
  preview: { host: '127.0.0.1', strictPort: true, proxy },
});
