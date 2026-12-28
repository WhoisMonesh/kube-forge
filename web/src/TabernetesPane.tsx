import { useEffect, useRef, useState } from "react";
import type { Cluster } from "@jkroepke/tabernetes";

export function TabernetesPane() {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const clusterRef = useRef<Cluster | null>(null);
  const [started, setStarted] = useState(false);
  const [status, setStatus] = useState<"idle" | "downloading" | "booting" | "ready" | "error">("idle");
  const [progress, setProgress] = useState<{ loaded: number; total: number; cached: boolean }>({
    loaded: 0,
    total: 0,
    cached: false,
  });
  const [errorMsg, setErrorMsg] = useState("");

  useEffect(() => {
    if (!started || !hostRef.current) return;
    let cancelled = false;
    setStatus("downloading");
    setErrorMsg("");

    (async () => {
      try {
        const { createCluster } = await import("@jkroepke/tabernetes");
        if (cancelled || !hostRef.current) return;
        const base = import.meta.env.BASE_URL || "/";
        const cluster = createCluster({
          terminal: hostRef.current,
          assets: `${base}tabernetes/`,
          sharedWorker: false,
          onProgress: (p) => {
            if (!cancelled) {
              setProgress({ loaded: p.loaded, total: p.total, cached: p.cached });
              if (p.total > 0 && p.loaded >= p.total) {
                setStatus("booting");
              }
            }
          },
        });
        clusterRef.current = cluster;
        await cluster.ready;
        if (!cancelled) {
          setStatus("ready");
        }
      } catch (err) {
        if (!cancelled) {
          setStatus("error");
          setErrorMsg(err instanceof Error ? err.message : String(err));
        }
      }
    })();

    return () => {
      cancelled = true;
    };
  }, [started]);

  const pct = progress.total > 0 ? Math.min(100, Math.round((progress.loaded / progress.total) * 100)) : 0;

  return (
    <div className="terminal-pane">
      <div className="terminal-chrome">
        <span>real Kubernetes control plane · @jkroepke/tabernetes (WASM)</span>
        <span style={{ display: "flex", gap: "0.5rem", alignItems: "center" }}>
          {status === "ready" && (
            <button
              className="btn btn-sm btn-ghost"
              onClick={() => {
                void clusterRef.current?.type("tour");
              }}
              title="Run interactive Tabernetes tour"
            >
              tour
            </button>
          )}
          <span
            style={{
              color: status === "ready" ? "#63d68a" : status === "error" ? "#ff7b72" : "#f5c26b",
            }}
          >
            {status === "idle" && "○ click to boot"}
            {status === "downloading" && `● downloading WASM (${pct}%)`}
            {status === "booting" && "● booting kube-apiserver..."}
            {status === "ready" && "● real K8s ready"}
            {status === "error" && "● boot failed"}
          </span>
        </span>
      </div>

      {!started ? (
        <div
          style={{
            flex: 1,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            padding: "2rem",
            color: "#c3ccd9",
            background: "#0b0f16",
          }}
        >
          <div style={{ maxWidth: 480, textAlign: "center", lineHeight: 1.6 }}>
            <h3 style={{ marginTop: 0, color: "#fff" }}>Real Kubernetes in Your Browser Tab</h3>
            <p>
              Boot upstream <code>kube-apiserver</code>, <code>kube-controller-manager</code>,{" "}
              <code>kube-scheduler</code>, and <code>kubectl</code> compiled to WebAssembly via{" "}
              <a href="https://jkroepke.de/tabernetes/" target="_blank" rel="noreferrer" style={{ color: "#7ba3f8" }}>
                Tabernetes
              </a>
              . Includes an embedded Linux WASM pod kernel — zero Docker, zero backend.
            </p>
            <p style={{ fontSize: "0.84rem", color: "#9aa7ba" }}>
              One-time download: ~28 MB compressed (cached in your browser afterwards). Works best in Chrome / Edge.
            </p>
            <button className="btn btn-primary" onClick={() => setStarted(true)}>
              Boot Real K8s WASM (~28 MB)
            </button>
          </div>
        </div>
      ) : (
        <div style={{ flex: 1, display: "flex", flexDirection: "column", position: "relative", background: "#0b0f16" }}>
          {(status === "downloading" || status === "booting") && (
            <div style={{ padding: "0.5rem 0.9rem", fontSize: "0.82rem", color: "#9aa7ba", borderBottom: "1px solid #1f2937" }}>
              {status === "downloading"
                ? `Downloading Tabernetes control plane WASM… ${pct}% ${progress.cached ? "(cached)" : ""}`
                : "Starting kube-apiserver, controller-manager, scheduler, and in-memory etcdshim…"}
            </div>
          )}
          {status === "error" && (
            <div style={{ padding: "0.65rem 0.9rem", fontSize: "0.84rem", color: "#ff9b95", borderBottom: "1px solid #5c2424" }}>
              Failed to boot Tabernetes: {errorMsg}
            </div>
          )}
          <div ref={hostRef} style={{ flex: 1, minHeight: 320, width: "100%" }} />
        </div>
      )}
    </div>
  );
}
