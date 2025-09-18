// vite.config.js (root)
import { svelte } from '@sveltejs/vite-plugin-svelte'
export default {
  plugins: [svelte()],
  server: {
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        changeOrigin: true
      },
      '^/ws': {
        target: 'ws://localhost:8080',
        ws: true
      }
    }
  }
}
