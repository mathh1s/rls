import { defineConfig } from 'vite'

export default defineConfig({
  server: { proxy: { '/play': { target: 'ws://localhost:8080', ws: true } } },
})
