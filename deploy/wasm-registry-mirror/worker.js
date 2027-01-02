/**
 * kube-forge CORS Registry Mirror (Cloudflare Worker v1.2)
 *
 * Lets pure-browser WASM Kubernetes labs (Tabernetes on GitHub Pages) pull
 * linux/arm64 & linux/amd64 images from Docker Hub (via mirror.gcr.io ->
 * public.ecr.aws/docker -> registry-1.docker.io fallback to avoid anonymous
 * 429 rate limits on shared Worker egress IPs) plus ghcr.io,
 * registry.k8s.io, and quay.io with full CORS headers, retries, and
 * Cloudflare edge caching for immutable blobs.
 */

const REGISTRY_MAP = {
  "docker.io": ["https://mirror.gcr.io", "https://public.ecr.aws/docker", "https://registry-1.docker.io"],
  "ghcr.io": ["https://ghcr.io"],
  "registry.k8s.io": ["https://registry.k8s.io"],
  "quay.io": ["https://quay.io"],
};

const tokenCache = new Map();

function isAllowedOrigin(origin, env) {
  if (!origin) return false;
  // Allow localhost / 127.0.0.1 on any port for local dev and Vite preview.
  if (/^http:\/\/(localhost|127\.0\.0\.1)(:\d+)?$/.test(origin)) return true;
  const raw = (env && env.ALLOWED_ORIGINS ? String(env.ALLOWED_ORIGINS) : "").trim();
  if (!raw || raw === "*") return true;
  const allowed = raw.split(",").map((s) => s.trim()).filter(Boolean);
  return allowed.includes(origin);
}

function pickAllowOrigin(request, env) {
  const reqOrigin = request.headers.get("Origin") || "";
  const raw = (env && env.ALLOWED_ORIGINS ? String(env.ALLOWED_ORIGINS) : "").trim();
  if (!raw || raw === "*") return "*";
  if (isAllowedOrigin(reqOrigin, env)) return reqOrigin;
  const allowed = raw.split(",").map((s) => s.trim()).filter(Boolean);
  return allowed[0] || "*";
}

function corsHeaders(allowOrigin) {
  return {
    "Access-Control-Allow-Origin": allowOrigin,
    "Access-Control-Allow-Methods": "GET, HEAD, OPTIONS",
    "Access-Control-Allow-Headers": "Accept, Authorization, Range, Origin, Content-Type, Docker-Distribution-Api-Version",
    "Access-Control-Expose-Headers": "Docker-Content-Digest, Docker-Distribution-Api-Version, Content-Length, Content-Range, Content-Type, ETag, X-KF-Upstream, X-KF-Cache",
    "Access-Control-Max-Age": "86400",
    "Vary": "Origin",
  };
}

function parseTarget(pathname) {
  for (const [host, upstreams] of Object.entries(REGISTRY_MAP)) {
    const prefix = `/${host}/v2/`;
    if (pathname.startsWith(prefix)) {
      return { upstreams, v2Path: pathname.slice(host.length + 1), host };
    }
  }
  if (pathname === "/v2/" || pathname === "/v2" || pathname.startsWith("/v2/")) {
    return { upstreams: REGISTRY_MAP["docker.io"], v2Path: pathname, host: "docker.io" };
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
  if (cached && cached.expiresAt > Date.now()) return cached.token;
  try {
    const u = new URL(challenge.realm);
    if (challenge.service) u.searchParams.set("service", challenge.service);
    if (challenge.scope) u.searchParams.set("scope", challenge.scope);
    const res = await fetch(u.toString(), {
      method: "GET",
      headers: { "User-Agent": "kube-forge-cors-mirror/1.2" },
    });
    if (!res.ok) return null;
    const data = await res.json();
    const token = data.token || data.access_token || "";
    if (token) {
      const ttl = Math.max(60, Math.min(300, Number(data.expires_in) || 180));
      tokenCache.set(key, { token, expiresAt: Date.now() + (ttl - 15) * 1000 });
    }
    return token || null;
  } catch {
    return null;
  }
}

function buildUpstreamHeaders(request, token) {
  const h = new Headers();
  const accept = request.headers.get("Accept");
  if (accept) h.set("Accept", accept);
  const range = request.headers.get("Range");
  if (range) h.set("Range", range);
  if (token) h.set("Authorization", `Bearer ${token}`);
  h.set("User-Agent", "kube-forge-cors-mirror/1.2");
  return h;
}

async function fetchWithRetry(url, init, attempts = 2) {
  let lastErr;
  for (let i = 0; i < attempts; i++) {
    try {
      const res = await fetch(url, init);
      if (res.status < 500 || i === attempts - 1) return res;
    } catch (err) {
      lastErr = err;
      if (i === attempts - 1) throw err;
    }
  }
  throw lastErr || new Error("upstream fetch failed");
}

async function fetchFromUpstream(upstream, v2Path, search, request) {
  let finalURL;
  if (upstream.endsWith("/docker")) {
    const baseOrigin = upstream.slice(0, -"/docker".length);
    const rewritten = v2Path.startsWith("/v2/") ? "/v2/docker/" + v2Path.slice(4) : v2Path;
    finalURL = `${baseOrigin}${rewritten}${search}`;
  } else {
    finalURL = `${upstream}${v2Path}${search}`;
  }

  let res = await fetchWithRetry(finalURL, {
    method: request.method,
    headers: buildUpstreamHeaders(request, ""),
    redirect: "follow",
  });

  if (res.status === 401) {
    const challenge = parseBearerChallenge(res.headers.get("WWW-Authenticate"));
    if (challenge) {
      const token = await fetchAnonToken(challenge);
      if (token) {
        res = await fetchWithRetry(finalURL, {
          method: request.method,
          headers: buildUpstreamHeaders(request, token),
          redirect: "follow",
        });
      }
    }
  }
  return { res, upstream };
}

function buildResponseHeaders(cors, upstream, res, isBlob, cacheStatus) {
  const outHeaders = new Headers(cors);
  if (upstream) outHeaders.set("X-KF-Upstream", upstream);
  if (cacheStatus) outHeaders.set("X-KF-Cache", cacheStatus);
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
  if (res.ok) {
    if (isBlob) {
      outHeaders.set("Cache-Control", "public, max-age=604800, immutable");
    } else {
      outHeaders.set("Cache-Control", "public, max-age=300");
    }
  }
  return outHeaders;
}

export default {
  async fetch(request, env, ctx) {
    const allowOrigin = pickAllowOrigin(request, env);
    const cors = corsHeaders(allowOrigin);
    const url = new URL(request.url);

    if (request.method === "OPTIONS") {
      return new Response(null, { status: 204, headers: cors });
    }

    if (url.pathname === "/" || url.pathname === "/healthz") {
      return new Response(
        JSON.stringify({
          ok: true,
          service: "kube-forge-cors-registry-mirror",
          version: "1.2",
          usage: "Set this origin in kube-forge -> Cluster Overview -> Set Registry Mirror",
          registries: Object.keys(REGISTRY_MAP),
          dockerUpstreams: REGISTRY_MAP["docker.io"],
        }),
        { status: 200, headers: { ...cors, "Content-Type": "application/json" } }
      );
    }

    if (request.method !== "GET" && request.method !== "HEAD") {
      return new Response("Method Not Allowed", { status: 405, headers: cors });
    }

    const target = parseTarget(url.pathname);
    if (!target) {
      return new Response("Not Found (only /v2/* allowed)", { status: 404, headers: cors });
    }

    if (target.v2Path === "/v2/" || target.v2Path === "/v2") {
      return new Response("{}", {
        status: 200,
        headers: {
          ...cors,
          "Content-Type": "application/json",
          "Docker-Distribution-Api-Version": "registry/2.0",
        },
      });
    }

    const isBlob = target.v2Path.includes("/blobs/sha256:");
    const isCacheableGet = request.method === "GET" && !request.headers.get("Range");
    const cache = typeof caches !== "undefined" ? caches.default : null;
    const cacheKey = new Request(url.toString(), { method: "GET" });

    if (cache && isCacheableGet) {
      try {
        const hit = await cache.match(cacheKey);
        if (hit) {
          const outHeaders = buildResponseHeaders(cors, hit.headers.get("X-KF-Upstream") || "", hit, isBlob, "HIT");
          return new Response(hit.body, { status: hit.status, headers: outHeaders });
        }
      } catch {
        // Ignore cache read errors and fall through to upstream.
      }
    }

    let last = null;
    let lastError = null;
    for (const upstream of target.upstreams) {
      try {
        const attempt = await fetchFromUpstream(upstream, target.v2Path, url.search, request);
        last = attempt;
        if (attempt.res.ok) break;
        if (![404, 429, 500, 502, 503, 504].includes(attempt.res.status)) break;
      } catch (err) {
        lastError = err;
      }
    }

    if (!last) {
      return new Response(
        JSON.stringify({
          error: "upstream_unreachable",
          message: lastError instanceof Error ? lastError.message : String(lastError || "all upstreams failed"),
        }),
        { status: 502, headers: { ...cors, "Content-Type": "application/json" } }
      );
    }

    const { res, upstream } = last;
    const outHeaders = buildResponseHeaders(cors, upstream, res, isBlob, "MISS");

    if (cache && isCacheableGet && res.status === 200) {
      const contentLen = Number(res.headers.get("Content-Length") || "0");
      // Cache manifests and blobs with known length <= 24 MB (covers nginx/busybox layers safely within Worker memory limits).
      if (contentLen > 0 && contentLen <= 24 * 1024 * 1024) {
        const responseForClient = new Response(res.body, { status: res.status, headers: outHeaders });
        const toCache = responseForClient.clone();
        if (ctx && typeof ctx.waitUntil === "function") {
          ctx.waitUntil(cache.put(cacheKey, toCache).catch(() => {}));
        }
        return responseForClient;
      }
    }

    return new Response(request.method === "HEAD" ? null : res.body, {
      status: res.status,
      headers: outHeaders,
    });
  },
};
