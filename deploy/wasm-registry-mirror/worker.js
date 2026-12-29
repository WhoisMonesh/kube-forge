/**
 * kube-forge CORS Registry Mirror (Cloudflare Worker v1.1)
 *
 * Lets pure-browser WASM Kubernetes labs (Tabernetes on GitHub Pages) pull
 * linux/arm64 & linux/amd64 images from Docker Hub (via mirror.gcr.io ->
 * public.ecr.aws/docker -> registry-1.docker.io fallback to avoid anonymous
 * 429 rate limits on shared Worker egress IPs) plus optional ghcr.io,
 * registry.k8s.io, and quay.io with full CORS headers.
 */

const REGISTRY_MAP = {
  "docker.io": ["https://mirror.gcr.io", "https://public.ecr.aws/docker", "https://registry-1.docker.io"],
  "ghcr.io": ["https://ghcr.io"],
  "registry.k8s.io": ["https://registry.k8s.io"],
  "quay.io": ["https://quay.io"],
};

const tokenCache = new Map();

function pickAllowOrigin(request, env) {
  const reqOrigin = request.headers.get("Origin") || "";
  const raw = (env && env.ALLOWED_ORIGINS ? String(env.ALLOWED_ORIGINS) : "").trim();
  if (!raw || raw === "*") return "*";
  const allowed = raw.split(",").map((s) => s.trim()).filter(Boolean);
  if (allowed.includes(reqOrigin)) return reqOrigin;
  return allowed[0] || "*";
}

function corsHeaders(allowOrigin) {
  return {
    "Access-Control-Allow-Origin": allowOrigin,
    "Access-Control-Allow-Methods": "GET, HEAD, OPTIONS",
    "Access-Control-Allow-Headers": "Accept, Authorization, Range, Origin, Content-Type, Docker-Distribution-Api-Version",
    "Access-Control-Expose-Headers": "Docker-Content-Digest, Docker-Distribution-Api-Version, Content-Length, Content-Range, Content-Type, ETag, X-KF-Upstream",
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
  h.set("User-Agent", "kube-forge-cors-mirror/1.1");
  return h;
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

  let res = await fetch(finalURL, {
    method: request.method,
    headers: buildUpstreamHeaders(request, ""),
    redirect: "follow",
  });

  if (res.status === 401) {
    const challenge = parseBearerChallenge(res.headers.get("WWW-Authenticate"));
    if (challenge) {
      const token = await fetchAnonToken(challenge);
      if (token) {
        res = await fetch(finalURL, {
          method: request.method,
          headers: buildUpstreamHeaders(request, token),
          redirect: "follow",
        });
      }
    }
  }
  return { res, upstream };
}

export default {
  async fetch(request, env) {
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
          version: "1.1",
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

    let last = null;
    for (const upstream of target.upstreams) {
      const attempt = await fetchFromUpstream(upstream, target.v2Path, url.search, request);
      last = attempt;
      if (attempt.res.ok) break;
      if (![404, 429, 500, 502, 503, 504].includes(attempt.res.status)) break;
    }

    const { res, upstream } = last;
    const outHeaders = new Headers(cors);
    outHeaders.set("X-KF-Upstream", upstream);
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
