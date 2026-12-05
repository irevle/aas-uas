import { defineConfig } from 'vite';
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  publicDir: false,
  build: {
    outDir: 'public/build',
    emptyOutDir: true,

    rollupOptions: {
      input: 'src/view/js/index.js',
      output: {
        entryFileNames: 'js/app.js',
        assetFileNames: 'css/style.[ext]',
      },
    }
  },
  plugins: [
    tailwindcss(),
  ],
})