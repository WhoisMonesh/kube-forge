// kube-forge WASM OTA Service Worker
// Network-first for index.html, version.json, and wasm/* so stale caches never pin an old build.
// Never clears localStorage or Tabernetes OPFS/IndexedDB cluster storage.

const CACHE_NAME = "kf-ota-v1";

self.addEventListener("install", (event) => {
  self.skipWaiting();
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(keys.filter((k) => k !== CACHE_NAME && k.startsWith("kf-ota-")).map((k) => caches.delete(k)))
    ).then(() => self.clients.claim())
  );
});

self.addEventListener("message", (event) => {
  const msg = event.data || {};
  if (msg.type === "KF_SKIP_WAITING") {
    self.skipWaiting();
  }
  if (msg.type === "KF_PURGE_OTA_CACHE") {
    event.waitUntil(
      caches.keys().then((keys) =>
        Promise.all(keys.filter((k) => k.startsWith("kf-ota-")).map((k) => caches.delete(k)))
      ).then(() => {
        if (event.ports && event.ports[0]) {
          event.ports[0].postMessage({ ok: true });
        }
      })
    );
  }
});

self.addEventListener("fetch", (event) => {
  const req = event.request;
  if (req.method !== "GET") return;
  const url = new URL(req.url);
  if (url.origin !== self.location.origin) return;

  // Always bypass cache for version manifest checks.
  if (url.pathname.endsWith("/version.json")) {
    event.respondWith(fetch(req, { cache: "no-store" }));
    return;
  }

  // Network-first with offline fallback for navigation & kube-forge WASM/bank assets.
  if (
    req.mode === "navigate" ||
    url.pathname.includes("/wasm/") ||
    url.pathname.endsWith("/index.html")
  ) {
    event.respondWith(
      fetch(req, { cache: "no-cache" })
        .then((res) => {
          if (res && res.ok) {
            const copy = res.clone();
            caches.open(CACHE_NAME).then((c) => c.put(req, copy)).catch(() => {});
          }
          return res;
        })
        .catch(() => caches.match(req))
    );
  }
});
