import { useEffect, useRef, useState } from "react";
import { TerminalPane } from "./TerminalPane";
import {
  getActiveCluster,
  startTabernetes,
  subscribeTabernetes,
  type TabernetesState,
} from "./tabernetesClient";

let sharedTermHost: HTMLDivElement | null = null;
let parkingLot: HTMLDivElement | null = null;

function getSharedTermHost(): HTMLDivElement {
  if (!sharedTermHost) {
    sharedTermHost = document.createElement("div");
    sharedTermHost.style.flex = "1";
    sharedTermHost.style.width = "100%";
    sharedTermHost.style.height = "100%";
    sharedTermHost.style.minHeight = "340px";
  }
  return sharedTermHost;
}

function getParkingLot(): HTMLDivElement {
  if (!parkingLot) {
    parkingLot = document.createElement("div");
    parkingLot.style.display = "none";
    document.body.appendChild(parkingLot);
  }
  return parkingLot;
}

export function TabernetesPane({ onReady }: { onReady?: () => void }) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const onReadyRef = useRef(onReady);
  onReadyRef.current = onReady;
  const [st, setSt] = useState<TabernetesState>({
    status: "downloading",
    nodeReady: false,
    loaded: 0,
    total: 0,
    cached: false,
    error: "",
  });
  const [useSimFallback, setUseSimFallback] = useState(false);

  useEffect(() => {
    const unsub = subscribeTabernetes(setSt);
    const slot = hostRef.current;
    const termHost = getSharedTermHost();
    if (slot) {
      slot.appendChild(termHost);
      // Notify xterm.js FitAddon to recalculate dimensions after re-attaching.
      requestAnimationFrame(() => window.dispatchEvent(new Event("resize")));
      startTabernetes(termHost)
        .then(() => {
          requestAnimationFrame(() => window.dispatchEvent(new Event("resize")));
          onReadyRef.current?.();
        })
        .catch(() => {
          // error state already emitted via subscribeTabernetes
        });
    }
    return () => {
      unsub();
      if (termHost.parentElement === slot) {
        getParkingLot().appendChild(termHost);
      }
    };
  }, []);

  const pct = st.total > 0 ? Math.min(100, Math.round((st.loaded / st.total) * 100)) : 0;

  if (useSimFallback) {
    return (
      <div style={{ display: "flex", flexDirection: "column", flex: 1, minHeight: 0 }}>
        <div style={{ padding: "0.4rem 0.9rem", fontSize: "0.78rem", background: "#2a2314", color: "#f5c26b", borderBottom: "1px solid #5c4a24", display: "flex", justifyContent: "space-between", alignItems: "center" }}>
          <span>Fallback offline simulator active (Tabernetes failed to boot in this browser).</span>
          <button className="btn btn-sm btn-ghost" onClick={() => setUseSimFallback(false)}>Back to Real K8s</button>
        </div>
        <TerminalPane />
      </div>
    );
  }

  return (
    <div className="terminal-pane" style={{ display: "flex", flexDirection: "column", flex: 1, minHeight: 0 }}>
      <div className="terminal-chrome">
        <span>real Kubernetes · Tabernetes (WASM)</span>
        <span style={{ display: "flex", gap: "0.5rem", alignItems: "center" }}>
          {st.status === "ready" && (
            <>
              <button
                className="btn btn-sm btn-ghost"
                onClick={() => {
                  void getActiveCluster()?.type("tour");
                }}
                title="Run interactive Tabernetes tour"
              >
                tour
              </button>
              <button
                className="btn btn-sm btn-ghost"
                onClick={() => {
                  if (!window.confirm("Forget the local Tabernetes cluster, files in ~, and cached images? This cannot be undone.")) return;
                  void getActiveCluster()?.shutdown({ purge: true }).finally(() => window.location.reload());
                }}
                title="Delete the persisted browser cluster, files, and images"
              >
                Forget local cluster
              </button>
            </>
          )}
          <span
            style={{
              color: st.status === "ready" ? "#63d68a" : st.status === "error" ? "#ff7b72" : "#f5c26b",
            }}
          >
            {st.status === "idle" && "○ starting..."}
            {st.status === "downloading" && `● downloading WASM (${pct}%)`}
            {st.status === "booting" && "● booting kube-apiserver..."}
            {st.status === "ready" && "● real K8s ready"}
            {st.status === "error" && "● boot failed"}
          </span>
        </span>
      </div>

      <div style={{ flex: 1, display: "flex", flexDirection: "column", position: "relative", background: "#0b0f16", minHeight: 0 }}>
        {(st.status === "downloading" || st.status === "booting") && (
          <div style={{ padding: "0.45rem 0.9rem", fontSize: "0.82rem", color: "#9aa7ba", borderBottom: "1px solid #1f2937" }}>
            {st.status === "downloading"
              ? `Auto-loading Tabernetes control plane WASM… ${pct}% ${st.cached ? "(cached)" : ""}`
              : "Starting kube-apiserver, controller-manager, scheduler, and in-memory etcdshim…"}
          </div>
        )}
        {st.error && st.status === "ready" && (
          <div style={{ padding: "0.55rem 0.9rem", fontSize: "0.82rem", color: "#f5c26b", borderBottom: "1px solid #5c4a24" }}>
            {st.error}
          </div>
        )}
        {st.status === "error" && (
          <div style={{ padding: "0.65rem 0.9rem", fontSize: "0.84rem", color: "#ff9b95", borderBottom: "1px solid #5c2424", display: "flex", justifyContent: "space-between", alignItems: "center", gap: "0.75rem" }}>
            <span>Failed to boot Tabernetes: {st.error}</span>
            <button className="btn btn-sm" onClick={() => setUseSimFallback(true)}>Open offline simulator</button>
          </div>
        )}
        <div ref={hostRef} style={{ flex: 1, minHeight: 340, width: "100%" }} />
      </div>
    </div>
  );
}
