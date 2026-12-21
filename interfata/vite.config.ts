import fs from 'node:fs'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig(({ command }) => ({
  devtools: {
    // Remove this `apply` property to enable devtools for build as well
    apply: 'serve',
  },
  plugins: [react()],
  server:
    command === 'serve'
      ? {
          https: {
            cert: fs.readFileSync('../certs/server.crt'),
            key: fs.readFileSync('../certs/server.key'),
          },
        }
      : undefined,
}))