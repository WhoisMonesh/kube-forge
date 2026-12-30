// Optional Playwright E2E smoke test for kube-forge UI.
// Usage: KF_URL=http://localhost:8090 node scripts/ui_smoke.mjs
const url = process.env.KF_URL || "https://whoismonesh.github.io/kube-forge/";

async function main() {
  let playwright;
  try {
    playwright = await import("playwright");
  } catch {
    console.log("Playwright not installed — skipping browser E2E smoke test.");
    return;
  }
  const browser = await playwright.chromium.launch({ headless: true });
  const page = await browser.newPage();
  const errors = [];
  page.on("console", (msg) => {
    if (msg.type() === "error") errors.push(msg.text());
  });
  page.on("pageerror", (err) => errors.push(String(err)));

  await page.goto(url, { waitUntil: "networkidle", timeout: 45000 });
  const title = await page.title();
  console.log(`Loaded: ${url} (${title})`);
  if (errors.length > 0) {
    console.error("Console/Page errors:", errors);
    process.exitCode = 1;
  } else {
    console.log("UI SMOKE OK: 0 console errors");
  }
  await browser.close();
}

main();
