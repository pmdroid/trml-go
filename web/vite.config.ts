import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The SPA is served from the Go server via //go:embed, so we use a relative
// base URL so hashed assets resolve correctly no matter what host or prefix
// serves the index. During `bun run dev` Vite proxies API calls through to
// the Go server on :2300.
export default defineConfig({
  plugins: [react()],
  base: "./",
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
  server: {
    port: 5173,
    proxy: {
      "/api": "http://localhost:2300",
      "/image": "http://localhost:2300",
    },
  },
});
