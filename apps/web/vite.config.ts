import { fileURLToPath, URL } from 'node:url'
import tailwindcss from '@tailwindcss/vite'
import { tanstackRouter } from '@tanstack/router-plugin/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig, normalizePath } from 'vite'

const packages = normalizePath(fileURLToPath(new URL('../../packages', import.meta.url)))

export default defineConfig({
  plugins: [tailwindcss(), tanstackRouter({ target: 'vue', autoCodeSplitting: true }), vue()],
  define: {
    __VUE_I18N_FULL_INSTALL__: false,
    __VUE_I18N_LEGACY_API__: false,
  },
  resolve: {
    alias: [
      { find: /^@tandem\/shadcn\/(.*)$/, replacement: `${packages}/shadcn/src/$1` },
      { find: /^@tandem\/(\w+)$/, replacement: `${packages}/$1/src/index.ts` },
    ],
    dedupe: ['vue', 'vue-i18n', 'vue-sonner', '@tanstack/vue-router'],
  },
})
