import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      '/products': 'http://localhost:8080',
      '/orders': 'http://localhost:8080',
      '/customers': 'http://localhost:8080',
    },
  },
})
