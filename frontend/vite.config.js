
import { readFileSync } from 'node:fs'
import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig(({ command, mode }) => {
  const plugins = [vue(), tailwindcss()]
  if (command === 'build') return { plugins }

  // Load local development configuration.
  // Existing environment variables take precedence.
  const env = loadEnv(mode, process.cwd(), 'DEV_TLS_')

  const { DEV_TLS_CERT, DEV_TLS_KEY } = env

  if (!DEV_TLS_CERT || !DEV_TLS_KEY) {
    throw new Error(
      'Isi DEV_TLS_CERT dan DEV_TLS_KEY pada .env.local atau environment variable sebelum menjalankan npm run dev.',
    )
  }

  return {
    plugins,
    server: {
      host: 'localhost',
      port: 8443,
      strictPort: true,
      https: {
        cert: readFileSync(DEV_TLS_CERT),
        key: readFileSync(DEV_TLS_KEY),
      },
      proxy: {
        '/api/v1': 'http://127.0.0.1:8080',
      },
    },
  }
})
