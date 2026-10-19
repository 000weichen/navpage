import { defineConfig, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import { writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

// 构建产物输出到 Go 的 embed 目录
const outDir = fileURLToPath(new URL('../internal/webui/dist', import.meta.url))

// 构建后补回占位文件，保证未构建前端时 go:embed 也能编译
function keepFile(): Plugin {
  return {
    name: 'navpage-keep-file',
    apply: 'build',
    closeBundle() {
      writeFileSync(`${outDir}/.keep`, '占位文件：保证未构建前端时 go:embed 也能编译。\n')
    },
  }
}

const backend = 'http://127.0.0.1:3000'

export default defineConfig({
  plugins: [vue(), keepFile()],
  build: {
    outDir,
    emptyOutDir: true,
    target: 'es2020',
    chunkSizeWarningLimit: 800,
  },
  server: {
    port: 5173,
    proxy: {
      '/api': backend,
      '/icons': backend,
      '/uploads': backend,
    },
  },
})
