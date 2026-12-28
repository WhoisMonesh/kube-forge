import { useEffect, useRef, useState } from "react";
import type { Cluster } from "@jkroepke/tabernetes";

export function TabernetesPane() {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const clusterRef = useRef<Cluster | null>(null);
  const [status, setStatus] = useState<"downloading" | "booting" | "ready" | "error">("downloading");
  const [progress, setProgress] = useState<{ loaded: number; total: number; cached: boolean }>({
    loaded: 0,
    total: 0,
    cached: false,
  });
  const [errorMsg, setErrorMsg] = useState("");

  useEffect(() => {
    if (!hostRef.current) return;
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
  }, []);

  const pct = progress.total > 0 ? Math.min(100, Math.round((progress.loaded / progress.total) * 100)) : 0;

  return (
    <div className="terminal-pane" style={{ display: "flex", flexDirection: "column", flex: 1 }}>
      <div className="terminal-chrome">
        <span>real Kubernetes control plane · Tabernetes (WASM, ~14 MB cached)</span>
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
            {status === "downloading" && `● downloading WASM (${pct}%)`}
            {status === "booting" && "● booting kube-apiserver..."}
            {status === "ready" && "● real K8s ready"}
            {status === "error" && "● boot failed"}
          </span>
        </span>
      </div>

      <div style={{ flex: 1, display: "flex", flexDirection: "column", position: "relative", background: "#0b0f16" }}>
        {(status === "downloading" || status === "booting") && (
          <div style={{ padding: "0.45rem 0.9rem", fontSize: "0.82rem", color: "#9aa7ba", borderBottom: "1px solid #1f2937" }}>
            {status === "downloading"
              ? `Auto-loading Tabernetes control plane WASM… ${pct}% ${progress.cached ? "(cached)" : ""}`
              : "Starting kube-apiserver, controller-manager, scheduler, and in-memory etcdshim…"}
          </div>
        )}
        {status === "error" && (
          <div style={{ padding: "0.65rem 0.9rem", fontSize: "0.84rem", color: "#ff9b95", borderBottom: "1px solid #5c2424" }}>
            Failed to boot Tabernetes: {errorMsg}
          </div>
        )}
        <div ref={hostRef} style={{ flex: 1, minHeight: 340, width: "100%" }} />
      </div>
    </div>
  );
}
