import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'

/**
 * Plugin to skip esbuild transpile for specific output formats.
 * Workaround for Vite 6 esbuild issues with large JSON data (e.g., Shiki language files)
 * that cause "Expected ';' but found '.'" errors during UMD transpilation.
 */
function skipEsbuildForUmd(): Plugin {
  return {
    name: 'skip-esbuild-for-umd',
    enforce: 'post',
    renderChunk: {
      order: 'pre',
      handler(code, chunk, opts) {
        // Skip esbuild transpile for UMD format
        if (opts.format === 'umd') {
          // @ts-expect-error - Vite internal flag to skip esbuild
          opts.__vite_skip_esbuild__ = true
        }
        return null
      },
    },
  }
}

export default defineConfig({
  plugins: [react(), skipEsbuildForUmd()],
  css: {
    modules: {
      generateScopedName: 'ccc_[name]__[local]___[hash:base64:5]',
    },
  },
  build: {
    lib: {
      entry: 'src/index.ts',
      name: 'ControlClaudeCodeUI',
      formats: ['es', 'cjs', 'umd'],
      fileName: (format) => {
        switch (format) {
          case 'es':
            return 'index.js'
          case 'cjs':
            return 'index.cjs'
          case 'umd':
            return 'index.umd.js'
          default:
            return `index.${format}.js`
        }
      },
    },
    rollupOptions: {
      external: ['react', 'react-dom', '@control-claude-code/core'],
      output: {
        globals: {
          react: 'React',
          'react-dom': 'ReactDOM',
          '@control-claude-code/core': 'ControlClaudeCodeCore',
        },
        assetFileNames: 'styles.[ext]',
      },
    },
    outDir: '../../dist/ui',
    emptyOutDir: true,
    sourcemap: true,
    minify: false,
  },
})
