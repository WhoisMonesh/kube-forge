import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "./e2e",
  timeout: 60_000,
  fullyParallel: true,
  reporter: "line",
  use: {
    baseURL: "http://127.0.0.1:4173/kube-forge/",
    trace: "retain-on-failure",
    ...devices["Desktop Chrome"],
  },
  webServer: {
    command: "mkdir -p dist/kube-forge && cp -f dist/index.html dist/version.json dist/sw.js dist/kube-forge/ 2>/dev/null || true; cp -R dist/assets dist/wasm dist/tabernetes dist/kube-forge/ 2>/dev/null || true; npm run preview -- --host 127.0.0.1 --port 4173",
    url: "http://127.0.0.1:4173/kube-forge/",
    reuseExistingServer: !process.env.CI,
    timeout: 30_000,
  },
});
