import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import fs from "node:fs";
import path from "node:path";

const rawSha = process.env.GITHUB_SHA || "";
const buildId = rawSha.slice(0, 8) || String(Date.now());
const commit = rawSha.slice(0, 7) || process.env.KF_COMMIT || "";
let version = "0.5.0";
try {
  version = fs.readFileSync(path.resolve(__dirname, "../VERSION"), "utf8").trim() || "0.5.0";
} catch {
  // fallback
}

export default defineConfig({
  base: process.env.VITE_BASE || "/",
  define: {
    __BUILD_ID__: JSON.stringify(buildId),
    __KF_VERSION__: JSON.stringify(version),
    __KF_COMMIT__: JSON.stringify(commit),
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
