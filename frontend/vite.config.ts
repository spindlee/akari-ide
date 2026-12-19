import path from 'node:path'
import {defineConfig, type Plugin} from 'vite'
import react from '@vitejs/plugin-react'

// The full Monaco package ships the TypeScript language service (~12 MB) and
// its LSP bridge, which are unnecessary here: TypeScript/JavaScript
// highlighting comes from Monaco's Monarch definitions and real diagnostics
// come from AKARI's BuildFile compiler pipeline. Stubbing these keeps the
// offline bundle smaller and builds fast on ARM.
function lightweightMonaco(): Plugin {
  const stubs = [
    /\/monaco-editor\/esm\/vs\/languages\/features\/typescript\/register\.js$/,
    /\/monaco-editor\/esm\/external\/monaco-lsp-client\/out\/index\.js$/,
  ]
  return {
    name: 'akari-lightweight-monaco',
    enforce: 'pre',
    resolveId(source, importer) {
      let target = source
      if (source.startsWith('.') && importer) {
        target = path.resolve(path.dirname(importer.split('?')[0]), source)
      }
      target = target.replace(/\\/g, '/')
      if (stubs.some(pattern => pattern.test(target))) {
        return '\0akari-empty-monaco-feature'
      }
      return null
    },
    load(id) {
      if (id === '\0akari-empty-monaco-feature') {
        return 'export default {};'
      }
      return null
    },
  }
}

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [lightweightMonaco(), react()],
  build: {
    // The frontend targets modern WebView2 and Android WebView (minSdk 26)
    // and bundles Monaco locally for offline use. Skipping downlevel
    // transforms keeps builds fast on ARM and in CI.
    target: 'esnext',
    minify: false,
    chunkSizeWarningLimit: 50000,
  },
})
