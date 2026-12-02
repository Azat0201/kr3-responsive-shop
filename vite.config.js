import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  base: '/kr3-responsive-shop/',
  server: {
    host: true,
    port: 5173
  }
});