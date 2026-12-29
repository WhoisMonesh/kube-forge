# CORS Registry Mirror for `kube-forge` Browser WASM (Tabernetes)

GitHub Pages only serves static files, and Docker Hub (`docker.io`) sends **no CORS headers**, so browser-based Kubernetes pods (`nginx:1.27-alpine`, `busybox:1.37`) show `ErrImagePull` unless you provide a CORS-enabled pull-through mirror URL.

This folder gives you **two free, zero-maintenance options** to get your own HTTPS CORS mirror URL in minutes.

---

## Option 1: Free Cloudflare Worker (Recommended — `$0/mo`, HTTPS, 100k req/day)

### Fastest (No CLI, 2 minutes)
1. Sign in at https://dash.cloudflare.com → **Workers & Pages** → **Create** → **Create Worker**.
2. Name it `kube-forge-registry-mirror` and click **Deploy**.
3. Click **Edit code**, paste the entire contents of [`worker.js`](./worker.js), and click **Deploy**.
4. Copy your Worker URL, e.g.:
   ```
   https://kube-forge-registry-mirror.<your-subdomain>.workers.dev
   ```
5. Open https://whoismonesh.github.io/kube-forge/ → **Cluster** tab → **Set Registry Mirror** → paste that URL → reload!

### Optional CLI Deploy (`wrangler`)
```bash
cd deploy/wasm-registry-mirror
npx wrangler deploy
```

> **Tip:** To restrict usage only to your site, set the Worker environment variable `ALLOWED_ORIGINS` to `https://whoismonesh.github.io` (already set in [`wrangler.toml`](./wrangler.toml)).

### Test Your Mirror URL
```bash
curl -i https://kube-forge-registry-mirror.<your-subdomain>.workers.dev/healthz
curl -I https://kube-forge-registry-mirror.<your-subdomain>.workers.dev/v2/library/busybox/manifests/1.37
```
Look for `access-control-allow-origin:` and `docker-content-digest:` headers!

---

## Option 2: Self-Hosted Docker `registry:3` + Caddy CORS Proxy

```bash
cd deploy/wasm-registry-mirror
docker compose up -d
```
Then set **Set Registry Mirror** to `http://localhost:5050` (or put it behind TLS on your own domain).

---

## Multi-Registry Support
The Cloudflare Worker supports:
- Docker Hub (default): `/v2/...`
- `ghcr.io`: `/ghcr.io/v2/...`
- `registry.k8s.io`: `/registry.k8s.io/v2/...`
- `quay.io`: `/quay.io/v2/...`
