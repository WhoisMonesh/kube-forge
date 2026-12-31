import { expect, test } from "@playwright/test";

test("WASM site serves the app, manifest, and engine", async ({ page, request }) => {
  await page.goto("./", { waitUntil: "domcontentloaded" });
  await expect(page).toHaveTitle(/kube-forge/i);
  await expect(page.locator("#root")).not.toBeEmpty({ timeout: 30_000 });

  const manifest = await request.get("version.json");
  expect(manifest.ok()).toBeTruthy();
  const json = await manifest.json();
  expect(json.commit).toBeTruthy();
  expect(json.assets.wasm).toBe("wasm/kf-engine.wasm");
  expect(json.assets.wasmSha256).toMatch(/^[a-f0-9]{64}$/i);

  const wasm = await request.get(json.assets.wasm);
  expect(wasm.ok()).toBeTruthy();
  const bytes = await wasm.body();
  expect(bytes.subarray(0, 4).toString("hex")).toBe("0061736d");
});
