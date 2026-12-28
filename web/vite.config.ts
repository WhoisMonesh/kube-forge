import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

const buildId = process.env.GITHUB_SHA?.slice(0, 8) || String(Date.now());

export default defineConfig({
  base: process.env.VITE_BASE || "/",
  define: {
    __BUILD_ID__: JSON.stringify(buildId),
  },
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/api": { target: "http://127.0.0.1:8090", ws: true },
    },
  },
  build: {
    target: "esnext",
    outDir: "dist",
    emptyOutDir: true,
  },
});
