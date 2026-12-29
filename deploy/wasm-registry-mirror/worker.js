/**
 * kube-forge CORS Registry Mirror (Cloudflare Worker)
 *
 * Lets pure-browser WASM Kubernetes labs (Tabernetes on GitHub Pages) pull
 * linux/arm64 & linux/amd64 images from Docker Hub (and optional ghcr.io,
 * registry.k8s.io, quay.io) directly in the browser with full CORS headers.
 *
 * Features:
 * - Zero dependencies (single-file ES Module Worker — paste straight into Cloudflare Dashboard)
 * - Automatic anonymous Bearer token exchange for Docker Hub / GHCR
 * - Server-side redirect following (handles Docker Hub CDN redirects lacking CORS)
 * - Streaming blob passthrough with Range, Content-Type & Docker-Content-Digest headers
 * - Strict read-only allowlist (GET/HEAD/OPTIONS on /v2/* only — cannot be abused as an open proxy)
 * - Optional origin restriction via ALLOWED_ORIGINS env var (comma-separated)
 */

const DEFAULT_UPSTREAM = "https://registry-1.docker.io";

const REGISTRY_MAP = {
  "docker.io": "https://registry-1.docker.io",
  "ghcr.io": "https://ghcr.io",
  "registry.k8s.io": "https://registry.k8s.io",
  "quay.io": "https://quay.io",
};

const tokenCache = new Map();

function pickAllowOrigin(request, env) {
  const reqOrigin = request.headers.get("Origin") || "";
  const raw = (env && env.ALLOWED_ORIGINS ? String(env.ALLOWED_ORIGINS) : "").trim();
  if (!raw || raw === "*") {
    return "*";
  }
  const allowed = raw.split(",").map((s) => s.trim()).filter(Boolean);
  if (allowed.includes(reqOrigin)) {
    return reqOrigin;
  }
  return allowed[0] || "*";
}

function corsHeaders(allowOrigin) {
  return {
    "Access-Control-Allow-Origin": allowOrigin,
    "Access-Control-Allow-Methods": "GET, HEAD, OPTIONS",
    "Access-Control-Allow-Headers": "Accept, Authorization, Range, Origin, Content-Type, Docker-Distribution-Api-Version",
    "Access-Control-Expose-Headers": "Docker-Content-Digest, Docker-Distribution-Api-Version, Content-Length, Content-Range, Content-Type, ETag",
    "Access-Control-Max-Age": "86400",
    "Vary": "Origin",
  };
}

function parseTarget(pathname) {
  // Multi-registry mode: /<registry>/v2/...
  for (const [host, upstream] of Object.entries(REGISTRY_MAP)) {
    const prefix = `/${host}/v2/`;
    if (pathname.startsWith(prefix)) {
      return { upstream, v2Path: pathname.slice(host.length + 1), host };
    }
  }
  // Default Docker Hub mirror mode: /v2/...
  if (pathname === "/v2/" || pathname === "/v2" || pathname.startsWith("/v2/")) {
    return { upstream: DEFAULT_UPSTREAM, v2Path: pathname, host: "docker.io" };
  }
  return null;
}

function parseBearerChallenge(header) {
  if (!header || !/^bearer\s+/i.test(header)) return null;
  const params = {};
  const re = /([a-zA-Z_]+)="([^"]*)"/g;
  let m;
  while ((m = re.exec(header)) !== null) {
    params[m[1].toLowerCase()] = m[2];
  }
  if (!params.realm) return null;
  return params;
}

async function fetchAnonToken(challenge) {
  const key = `${challenge.realm}|${challenge.service || ""}|${challenge.scope || ""}`;
  const cached = tokenCache.get(key);
  if (cached && cached.expiresAt > Date.now()) {
    return cached.token;
  }
  const u = new URL(challenge.realm);
  if (challenge.service) u.searchParams.set("service", challenge.service);
  if (challenge.scope) u.searchParams.set("scope", challenge.scope);
  const res = await fetch(u.toString(), { method: "GET" });
  if (!res.ok) return null;
  const data = await res.json();
  const token = data.token || data.access_token || "";
  if (token) {
    const ttl = Math.max(60, Math.min(300, Number(data.expires_in) || 180));
    tokenCache.set(key, { token, expiresAt: Date.now() + (ttl - 15) * 1000 });
  }
  return token || null;
}

function buildUpstreamHeaders(request, token) {
  const h = new Headers();
  const accept = request.headers.get("Accept");
  if (accept) h.set("Accept", accept);
  const range = request.headers.get("Range");
  if (range) h.set("Range", range);
  if (token) h.set("Authorization", `Bearer ${token}`);
  h.set("User-Agent", "kube-forge-cors-mirror/1.0");
  return h;
}

export default {
  async fetch(request, env) {
    const allowOrigin = pickAllowOrigin(request, env);
    const cors = corsHeaders(allowOrigin);
    const url = new URL(request.url);

    // Preflight OPTIONS always succeeds without auth.
    if (request.method === "OPTIONS") {
      return new Response(null, { status: 204, headers: cors });
    }

    // Health check endpoint.
    if (url.pathname === "/" || url.pathname === "/healthz") {
      return new Response(
        JSON.stringify({
          ok: true,
          service: "kube-forge-cors-registry-mirror",
          usage: "Set this origin in kube-forge -> Cluster Overview -> Set Registry Mirror",
          registries: Object.keys(REGISTRY_MAP),
        }),
        { status: 200, headers: { ...cors, "Content-Type": "application/json" } }
      );
    }

    // Read-only methods only.
    if (request.method !== "GET" && request.method !== "HEAD") {
      return new Response("Method Not Allowed", { status: 405, headers: cors });
    }

    const target = parseTarget(url.pathname);
    if (!target) {
      return new Response("Not Found (only /v2/* allowed)", { status: 404, headers: cors });
    }

    const upstreamURL = `${target.upstream}${target.v2Path}${url.search}`;

    // Follow redirects manually on first hop to handle Docker Hub auth + CDN redirects cleanly.
    let res = await fetch(upstreamURL, {
      method: request.method,
      headers: buildUpstreamHeaders(request, ""),
      redirect: "follow",
    });

    if (res.status === 401) {
      const challenge = parseBearerChallenge(res.headers.get("WWW-Authenticate"));
      if (challenge) {
        const token = await fetchAnonToken(challenge);
        if (token) {
          res = await fetch(upstreamURL, {
            method: request.method,
            headers: buildUpstreamHeaders(request, token),
            redirect: "follow",
          });
        }
      }
    }

    const outHeaders = new Headers(cors);
    for (const name of [
      "Content-Type",
      "Content-Length",
      "Content-Range",
      "Accept-Ranges",
      "Docker-Content-Digest",
      "Docker-Distribution-Api-Version",
      "ETag",
    ]) {
      const v = res.headers.get(name);
      if (v) outHeaders.set(name, v);
    }

    // Cache immutable sha256 blobs aggressively at the edge & browser.
    if (target.v2Path.includes("/blobs/sha256:") && res.ok) {
      outHeaders.set("Cache-Control", "public, max-age=604800, immutable");
    } else if (res.ok) {
      outHeaders.set("Cache-Control", "public, max-age=300");
    }

    return new Response(request.method === "HEAD" ? null : res.body, {
      status: res.status,
      headers: outHeaders,
    });
  },
};
