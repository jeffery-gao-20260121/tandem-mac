import tailwindcss from '@tailwindcss/vite'
import { tanstackRouter } from '@tanstack/router-plugin/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [tailwindcss(), tanstackRouter({ target: 'vue', autoCodeSplitting: true }), vue()],
  define: {
    __VUE_I18N_FULL_INSTALL__: false,
    __VUE_I18N_LEGACY_API__: false,
  },
  build: {
    rolldownOptions: { treeshake: { manualPureFunctions: ['zod'] } },
  },
  server: {
    proxy: { '/api': 'http://localhost:39300' },
  },
})
