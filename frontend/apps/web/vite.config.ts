import path from "path"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { defineConfig } from "vite"

// The backend sets HttpOnly cookies and sends no CORS headers, so the app
// must reach it on its own origin. In development that is this proxy.
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },
  // The Go server embeds this directory (pkg/web/web.go).
  build: {
    // emptyOutDir wipes pkg/web/dist; public/.gitkeep is copied back in, which keeps pkg/web/dist/.gitkeep tracked.
    outDir: "../../../pkg/web/dist",
    emptyOutDir: true,
  },
  server: {
    proxy: {
      '/api/': {
        target: process.env.VITE_API_TARGET ?? 'http://127.0.0.1:8000',
        changeOrigin: true,
      },
    },
  },
})
