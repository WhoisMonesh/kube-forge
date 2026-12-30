import { useEffect, useMemo, useRef, useState } from "react";
import { api, type LabOverview, type QuestionDetail, type QuestionResult, type TopologySnapshot } from "../api";
import { buildLabTopology, type LabTopoNode, type ViewMode } from "../labTopologyBuilder";

interface LabTopologyStudioProps {
  qDetail: QuestionDetail;
  liveCheck: QuestionResult | null;
  overview: LabOverview | null;
  stagedFiles: string[];
  onOpenFile?: (path: string) => void;
  onRefreshCluster?: () => void;
  onCheckTask?: () => void;
}

interface TimelineEntry {
  id: string;
  time: string;
  severity: "info" | "warn" | "error" | "ok";
  text: string;
}

function fmtClock(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

function palette(status: string): { fill: string; stroke: string; text: string; badge: string; label: string } {
  if (status === "down") {
    return { fill: "#3b0f17", stroke: "#ef4444", text: "#fecaca", badge: "#ef4444", label: "BROKEN" };
  }
  if (status === "degraded") {
    return { fill: "#3b260b", stroke: "#f59e0b", text: "#fde68a", badge: "#f59e0b", label: "DEGRADED" };
  }
  return { fill: "#0b2a22", stroke: "#10b981", text: "#a7f3d0", badge: "#10b981", label: "STARTED" };
}

export function LabTopologyStudio({
  qDetail,
  liveCheck,
  overview,
  stagedFiles,
  onOpenFile,
  onRefreshCluster,
  onCheckTask,
}: LabTopologyStudioProps) {
  const svgRef = useRef<SVGSVGElement | null>(null);
  const [globalTopo, setGlobalTopo] = useState<TopologySnapshot | null>(null);
  const [viewMode, setViewMode] = useState<ViewMode>("live");
  const [layerMode, setLayerMode] = useState<"flow" | "blast" | "boot">("flow");
  const [selectedId, setSelectedId] = useState<string>("workload");
  const [animPaused, setAnimPaused] = useState(false);
  const [tracing, setTracing] = useState(false);
  const [traceHop, setTraceHop] = useState<string | null>(null);
  const [traceSummary, setTraceSummary] = useState<{ ok: boolean; text: string; hops: { id: string; label: string; ok: boolean; ms: number; note: string }[] } | null>(null);
  const [copied, setCopied] = useState("");
  const [busyChaos, setBusyChaos] = useState(false);
  const [timeline, setTimeline] = useState<TimelineEntry[]>([]);
  const [bootStage, setBootStage] = useState<number>(999);
  const [mttrSec, setMttrSec] = useState(0);
  const startRef = useRef<number>(Date.now());
  const prevVerdictRef = useRef<string>("");

  const pushEvent = (severity: TimelineEntry["severity"], text: string) => {
    const t = new Date().toISOString().slice(11, 19);
    setTimeline((prev) => [{ id: `${Date.now()}-${Math.random()}`, time: t, severity, text }, ...prev].slice(0, 20));
  };

  useEffect(() => {
    startRef.current = Date.now();
    setMttrSec(0);
    setViewMode("live");
    setTraceSummary(null);
    prevVerdictRef.current = "";
    setTimeline([
      {
        id: `init-${qDetail.id}`,
        time: new Date().toISOString().slice(11, 19),
        severity: "warn",
        text: `Incident opened: ${qDetail.id} — ${qDetail.title}`,
      },
    ]);
    api.topology().then(setGlobalTopo).catch(() => {});
  }, [qDetail.id, qDetail.title]);

  const graph = useMemo(
    () =>
      buildLabTopology({
        qDetail,
        liveCheck,
        overview,
        globalTopo,
        stagedFiles,
        viewMode,
      }),
    [qDetail, liveCheck, overview, globalTopo, stagedFiles, viewMode]
  );

  // Trigger startup cascade animation whenever a lab transitions to healthy
  useEffect(() => {
    const v = liveCheck?.verdict || "";
    if (v && v !== prevVerdictRef.current) {
      prevVerdictRef.current = v;
      if (v === "correct") {
        pushEvent("ok", `All checks passed (${liveCheck?.earned}/${liveCheck?.total} pts) — startup cascade complete!`);
        replayBoot();
      } else if (v === "partial") {
        pushEvent("warn", `Partial fix verified (${liveCheck?.earned}/${liveCheck?.total} pts) — remaining faults highlighted.`);
      } else {
        pushEvent("error", `Check failed (${liveCheck?.earned}/${liveCheck?.total} pts) — inspect red nodes below.`);
      }
    }
  }, [liveCheck?.verdict, liveCheck?.earned, liveCheck?.total]);

  // Live MTTR clock (freezes when solved)
  useEffect(() => {
    if (graph.phase === "healthy" && liveCheck?.verdict === "correct") return;
    const id = window.setInterval(() => {
      setMttrSec(Math.max(0, Math.floor((Date.now() - startRef.current) / 1000)));
    }, 1000);
    return () => window.clearInterval(id);
  }, [graph.phase, liveCheck?.verdict, qDetail.id]);

  const replayBoot = () => {
    setBootStage(0);
    let step = 0;
    const total = Math.max(5, graph.nodes.length);
    const id = window.setInterval(() => {
      step++;
      setBootStage(step);
      if (step >= total + 1) window.clearInterval(id);
    }, 340);
  };

  const traceRequest = async () => {
    if (tracing) return;
    setTracing(true);
    setTraceSummary(null);
    const hops: { id: string; label: string; ok: boolean; ms: number; note: string }[] = [];
    const nm = new Map(graph.nodes.map((n) => [n.id, n]));
    let failed = false;
    for (const id of graph.probeOrder) {
      const n = nm.get(id);
      if (!n) continue;
      setTraceHop(id);
      setSelectedId(id);
      await new Promise((r) => window.setTimeout(r, 290));
      const ok = n.status === "up";
      hops.push({
        id: n.id,
        label: n.label,
        ok,
        ms: n.latencyMs || (ok ? 6 : 0),
        note: n.rootCauses[0] || (ok ? "200 OK" : "Degraded response"),
      });
      if (n.status === "down") {
        failed = true;
        break;
      }
    }
    setTraceHop(null);
    setTracing(false);
    const badHops = hops.filter((h) => !h.ok).length;
    const isHealthy = !failed && badHops === 0;
    const code = isHealthy ? 200 : graph.httpCode === 200 ? 207 : graph.httpCode;
    const text = failed
      ? `HTTP ${code} — Blocked at ${hops[hops.length - 1]?.label}: ${hops[hops.length - 1]?.note}`
      : badHops > 0
      ? `HTTP ${code} — Degraded (${badHops}/${hops.length} hops unhealthy)`
      : `HTTP 200 OK — Request traversed ${hops.length}/${hops.length} healthy hops`;
    setTraceSummary({ ok: isHealthy, text, hops });
    pushEvent(isHealthy ? "ok" : failed ? "error" : "warn", `Trace: ${text}`);
  };

  const runChaos = async (action: "random" | "storm" | "heal" | string) => {
    setBusyChaos(true);
    try {
      let res: TopologySnapshot;
      if (action === "heal") {
        res = await api.chaosHeal("all");
        pushEvent("ok", "Healed all active chaos faults.");
      } else if (action === "random" || action === "storm") {
        res = await api.chaosPreset(action);
        pushEvent("warn", action === "storm" ? "Injected SEV-1 cascade storm!" : "Injected random chaos fault.");
      } else {
        res = await api.chaosInject(action);
        pushEvent("warn", `Injected fault: ${action}`);
      }
      setGlobalTopo(res);
      setTraceSummary(null);
      if (onRefreshCluster) window.setTimeout(onRefreshCluster, 350);
    } catch (err) {
      pushEvent("error", `Chaos action failed: ${err instanceof Error ? err.message : String(err)}`);
    } finally {
      setBusyChaos(false);
    }
  };

  const exportSVG = () => {
    if (!svgRef.current) return;
    const xml = new XMLSerializer().serializeToString(svgRef.current);
    const blob = new Blob([xml], { type: "image/svg+xml" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `kube-forge-${qDetail.id}-topology.svg`;
    a.click();
    URL.revokeObjectURL(url);
    pushEvent("info", `Exported kube-forge-${qDetail.id}-topology.svg`);
  };

  const copyCmd = async (cmd: string) => {
    await navigator.clipboard?.writeText(cmd).catch(() => {});
    setCopied(cmd);
    window.setTimeout(() => setCopied(""), 1600);
  };

  const nodeMap = useMemo(() => new Map(graph.nodes.map((n) => [n.id, n])), [graph.nodes]);
  const selected: LabTopoNode | undefined = nodeMap.get(selectedId) || graph.nodes[0];

  // Blast radius neighbors for selected node
  const blastSet = useMemo(() => {
    const s = new Set<string>();
    if (!selected) return s;
    s.add(selected.id);
    const queue = [selected.id];
    while (queue.length > 0) {
      const cur = queue.shift()!;
      for (const e of graph.edges) {
        if (e.from === cur && !s.has(e.to)) {
          s.add(e.to);
          queue.push(e.to);
        }
      }
    }
    return s;
  }, [selected, graph.edges]);

  const phaseBadge =
    graph.phase === "healthy"
      ? { label: "STARTED & HEALTHY", cls: "pill-green", color: "#10b981" }
      : graph.phase === "fixing"
      ? { label: "FIX IN PROGRESS", cls: "pill-warn", color: "#f59e0b" }
      : { label: "BROKEN INCIDENT", cls: "pill-danger", color: "#ef4444" };

  return (
    <div className={`lab-topo-root ${animPaused ? "topo-paused" : ""}`}>
      {/* Enterprise KPI Strip */}
      <div className="topo-kpi-grid" style={{ gridTemplateColumns: "repeat(auto-fit, minmax(105px, 1fr))", marginBottom: 8 }}>
        <div className="topo-kpi-card">
          <div className="topo-kpi-label">Phase</div>
          <div className="topo-kpi-value" style={{ fontSize: 12.5, color: phaseBadge.color }}>{phaseBadge.label}</div>
        </div>
        <div className="topo-kpi-card">
          <div className="topo-kpi-label">Healthy</div>
          <div className="topo-kpi-value" style={{ fontSize: 15, color: graph.healthyNodes === graph.totalNodes ? "#10b981" : "#f59e0b" }}>
            {graph.healthyNodes}/{graph.totalNodes}
          </div>
        </div>
        <div className="topo-kpi-card">
          <div className="topo-kpi-label">HTTP</div>
          <div className="topo-kpi-value" style={{ fontSize: 15, color: graph.httpCode === 200 ? "#10b981" : "#ef4444" }}>
            {graph.httpCode}
          </div>
        </div>
        <div className="topo-kpi-card">
          <div className="topo-kpi-label">Latency</div>
          <div className="topo-kpi-value" style={{ fontSize: 15, color: graph.avgLatencyMs > 150 ? "#f59e0b" : "#38bdf8" }}>
            {graph.avgLatencyMs}ms
          </div>
        </div>
        <div className="topo-kpi-card">
          <div className="topo-kpi-label">Error Rate</div>
          <div className="topo-kpi-value" style={{ fontSize: 15, color: graph.errorRatePct > 0 ? "#ef4444" : "#10b981" }}>
            {graph.errorRatePct}%
          </div>
        </div>
        <div className="topo-kpi-card">
          <div className="topo-kpi-label">MTTR</div>
          <div className="topo-kpi-value" style={{ fontSize: 15, fontFamily: "ui-monospace, monospace", color: graph.phase === "healthy" ? "#10b981" : "#f59e0b" }}>
            {fmtClock(mttrSec)}
          </div>
        </div>
      </div>

      {/* Mode & Layer Controls */}
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 6, flexWrap: "wrap", marginBottom: 8 }}>
        <div style={{ display: "flex", gap: 4, flexWrap: "wrap", alignItems: "center" }}>
          <span className="pill pill-blue" style={{ fontSize: 10.5 }}>{graph.archetypeLabel}</span>
          {([
            ["broken", "Before (Broken)"],
            ["live", "Live State"],
            ["after", "After Fix"],
          ] as [ViewMode, string][]).map(([m, lbl]) => (
            <button
              key={m}
              className={`btn btn-sm ${viewMode === m ? "btn-primary" : ""}`}
              style={{ fontSize: 11, padding: "2px 7px" }}
              onClick={() => {
                setViewMode(m);
                if (m === "after") replayBoot();
              }}
            >
              {lbl}
            </button>
          ))}
        </div>

        <div style={{ display: "flex", gap: 4, flexWrap: "wrap" }}>
          {([
            ["flow", "Flow"],
            ["blast", "Blast Radius"],
            ["boot", "Startup Order"],
          ] as ["flow" | "blast" | "boot", string][]).map(([lm, lbl]) => (
            <button
              key={lm}
              className={`btn btn-sm ${layerMode === lm ? "btn-primary" : ""}`}
              style={{ fontSize: 11, padding: "2px 7px" }}
              onClick={() => setLayerMode(lm)}
            >
              {lbl}
            </button>
          ))}
        </div>
      </div>

      {/* Action Toolbar */}
      <div style={{ display: "flex", gap: 5, flexWrap: "wrap", marginBottom: 8 }}>
        <button className="btn btn-sm btn-primary" disabled={tracing} onClick={() => void traceRequest()}>
          {tracing ? "Tracing..." : "▶ Trace Request"}
        </button>
        <button className="btn btn-sm" onClick={replayBoot}>↺ Replay Boot</button>
        {onCheckTask && <button className="btn btn-sm" onClick={onCheckTask}>✓ Check Task</button>}
        <button className="btn btn-sm" disabled={busyChaos} onClick={() => void runChaos("random")}>🎲 Chaos</button>
        <button className="btn btn-sm btn-danger" disabled={busyChaos} onClick={() => void runChaos("storm")}>⚡ SEV-1 Storm</button>
        {(globalTopo?.activeFault?.length || 0) > 0 && (
          <button className="btn btn-sm" disabled={busyChaos} onClick={() => void runChaos("heal")}>
            ✓ Heal Chaos ({globalTopo?.activeFault?.length})
          </button>
        )}
        <button className="btn btn-sm" onClick={() => setAnimPaused((p) => !p)}>
          {animPaused ? "Resume" : "Pause"}
        </button>
        <button className="btn btn-sm" onClick={exportSVG}>Export SVG</button>
        {onRefreshCluster && <button className="btn btn-sm" onClick={() => { onRefreshCluster(); api.topology().then(setGlobalTopo).catch(() => {}); }}>↻</button>}
      </div>

      {/* Animated Scenario Architecture SVG */}
      <div style={{ position: "relative", borderRadius: 12, overflow: "hidden", border: "1px solid #1e293b", marginBottom: 10 }}>
        <svg ref={svgRef} viewBox="0 0 740 278" style={{ width: "100%", display: "block", background: "radial-gradient(circle at 50% 42%, #0f1f3a 0%, #070d18 100%)" }}>
          <defs>
            <pattern id="kf-lab-grid" width="26" height="26" patternUnits="userSpaceOnUse">
              <path d="M 26 0 L 0 0 0 26" fill="none" stroke="#1e293b" strokeWidth="0.6" strokeOpacity="0.65" />
            </pattern>
            <filter id="kf-lab-glow" x="-45%" y="-45%" width="190%" height="190%">
              <feGaussianBlur stdDeviation="4" result="blur" />
              <feMerge>
                <feMergeNode in="blur" />
                <feMergeNode in="SourceGraphic" />
              </feMerge>
            </filter>
          </defs>

          <rect width="740" height="278" fill="url(#kf-lab-grid)" />

          {/* Edges with animated flow particles */}
          {graph.edges.map((e, i) => {
            const a = nodeMap.get(e.from);
            const b = nodeMap.get(e.to);
            if (!a || !b) return null;
            const isDown = e.status === "down";
            const isDeg = e.status === "degraded";
            const inBlast = layerMode !== "blast" || (blastSet.has(e.from) && blastSet.has(e.to));
            const stroke = isDown ? "#ef4444" : isDeg ? "#f59e0b" : "#10b981";
            const d = `M ${a.x} ${a.y} L ${b.x} ${b.y}`;
            const midX = (a.x + b.x) / 2;
            const midY = (a.y + b.y) / 2;
            return (
              <g key={i} opacity={inBlast ? 1 : 0.16}>
                <path d={d} fill="none" stroke={stroke} strokeOpacity={0.2} strokeWidth={4} />
                <path
                  d={d}
                  fill="none"
                  stroke={stroke}
                  strokeWidth={2.2}
                  className={isDown ? "topo-edge-down" : isDeg ? "topo-edge-slow" : "topo-edge-flow"}
                />
                {!animPaused && !isDown && (
                  <circle r={isDeg ? 3.5 : 4} fill={isDeg ? "#fbbf24" : "#34d399"} filter="url(#kf-lab-glow)">
                    <animateMotion dur={isDeg ? "2.6s" : "1.5s"} repeatCount="indefinite" path={d} />
                  </circle>
                )}
                {isDown && (
                  <g transform={`translate(${midX}, ${midY})`}>
                    <circle r={9} fill="#450a0a" stroke="#ef4444" strokeWidth={1.6} />
                    <text y={3.5} textAnchor="middle" fill="#fecaca" fontSize="11" fontWeight="700">×</text>
                  </g>
                )}
                <text x={midX} y={midY - 12} textAnchor="middle" fill="#cbd5e1" fontSize="9" fontFamily="ui-monospace, monospace">
                  {e.label}
                </text>
              </g>
            );
          })}

          {/* Interactive Scenario Nodes */}
          {graph.nodes.map((n) => {
            const pal = palette(n.status);
            const isSel = selected?.id === n.id;
            const isHop = traceHop === n.id;
            const inBlast = layerMode !== "blast" || blastSet.has(n.id);
            const booted = bootStage >= n.bootOrder;
            return (
              <g
                key={n.id}
                transform={`translate(${n.x}, ${n.y})`}
                className="topo-node"
                opacity={inBlast ? (booted ? 1 : 0.35) : 0.22}
                onClick={() => setSelectedId(n.id)}
              >
                {(n.status === "down" || n.status === "degraded" || isHop || (bootStage === n.bootOrder)) && (
                  <circle className="topo-radar" r={33} fill="none" stroke={isHop ? "#38bdf8" : pal.stroke} strokeWidth={2.2} />
                )}
                {(isSel || isHop) && (
                  <rect x={-72} y={-33} width={144} height={66} rx={12} fill="none" stroke={isHop ? "#38bdf8" : "#60a5fa"} strokeWidth={2} strokeDasharray="4 3" />
                )}
                <rect
                  x={-66}
                  y={-28}
                  width={132}
                  height={56}
                  rx={10}
                  fill={pal.fill}
                  stroke={pal.stroke}
                  strokeWidth={isSel ? 2.4 : 1.8}
                  filter={n.status === "down" || isHop || n.status === "up" ? "url(#kf-lab-glow)" : undefined}
                />
                {/* Startup order badge */}
                {layerMode === "boot" && (
                  <g transform="translate(56, -24)">
                    <circle r={10} fill="#1d4ed8" stroke="#93c5fd" strokeWidth={1.2} />
                    <text y={3.5} textAnchor="middle" fill="#fff" fontSize="10" fontWeight="700">{n.bootOrder}</text>
                  </g>
                )}
                <circle cx={-52} cy={-12} r={4} fill={pal.badge} />
                <text x={5} y={-9} textAnchor="middle" fill="#f8fafc" fontSize="10.2" fontWeight="700">
                  {n.label}
                </text>
                <text y={6} textAnchor="middle" fill={pal.text} fontSize="8.5" fontFamily="ui-monospace, monospace">
                  {pal.label} · {n.podSummary || n.sublabel}
                </text>
                <text y={19} textAnchor="middle" fill="#94a3b8" fontSize="7.8" fontFamily="ui-monospace, monospace">
                  {n.podStatus ? n.podStatus : `${n.kind} · ${n.latencyMs}ms`}
                </text>
              </g>
            );
          })}
        </svg>

        <div style={{ position: "absolute", left: 10, bottom: 7, display: "flex", gap: 10, fontSize: 10, color: "#cbd5e1", background: "rgba(2,6,23,0.76)", padding: "3px 8px", borderRadius: 6 }}>
          <span><strong style={{ color: "#10b981" }}>●</strong> Started / Healthy</span>
          <span><strong style={{ color: "#f59e0b" }}>●</strong> Degraded / Fixing</span>
          <span><strong style={{ color: "#ef4444" }}>●</strong> Broken</span>
          <span>Click node to inspect</span>
        </div>
      </div>

      {/* Live Trace Output */}
      {traceSummary && (
        <div className="topo-inspector" style={{ borderColor: traceSummary.ok ? "#10b981" : "#ef4444", marginBottom: 10 }}>
          <strong style={{ fontSize: 12.5, color: traceSummary.ok ? "#10b981" : "#ef4444" }}>
            {traceSummary.ok ? "✓" : "✗"} {traceSummary.text}
          </strong>
          <div className="topo-hop-strip">
            {traceSummary.hops.map((h) => (
              <div key={h.id} className="topo-hop-card" style={{ borderColor: h.ok ? "#10b981" : "#ef4444" }}>
                <div style={{ fontWeight: 700, color: h.ok ? "#10b981" : "#ef4444" }}>{h.ok ? "OK" : "FAIL"} · {h.ms}ms</div>
                <div style={{ fontWeight: 600 }}>{h.label}</div>
                <div style={{ fontSize: 10, color: "var(--text-muted)" }}>{h.note}</div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* 3-Column Storyboard: What Is Broken / Fix Steps / What Started */}
      <div className="topo-storyboard">
        <div className="topo-story-col" style={{ borderColor: "rgba(239,68,68,0.45)" }}>
          <div className="topo-story-title" style={{ color: "#f87171" }}>1. What Is Broken</div>
          {graph.brokenItems.length === 0 ? (
            <div style={{ fontSize: 11.5, color: "#10b981" }}>✓ No active faults detected!</div>
          ) : (
            <ul className="topo-story-list">
              {graph.brokenItems.slice(0, 5).map((item, i) => <li key={i}>{item}</li>)}
            </ul>
          )}
        </div>

        <div className="topo-story-col" style={{ borderColor: "rgba(245,158,11,0.45)" }}>
          <div className="topo-story-title" style={{ color: "#fbbf24" }}>2. Work On Fix</div>
          <div style={{ display: "grid", gap: 5 }}>
            {graph.remediationItems.slice(0, 4).map((r, i) => (
              <div key={i} style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 5, fontSize: 11.5 }}>
                <span style={{ overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>{r.label}</span>
                {r.filePath && onOpenFile && (
                  <button className="btn btn-sm" style={{ padding: "1px 6px", fontSize: 10.5 }} onClick={() => onOpenFile(r.filePath!)}>
                    Open
                  </button>
                )}
                {r.command && (
                  <button className="btn btn-sm" style={{ padding: "1px 6px", fontSize: 10.5 }} onClick={() => void copyCmd(r.command!)}>
                    {copied === r.command ? "Copied" : "Copy"}
                  </button>
                )}
              </div>
            ))}
          </div>
        </div>

        <div className="topo-story-col" style={{ borderColor: "rgba(16,185,129,0.45)" }}>
          <div className="topo-story-title" style={{ color: "#34d399" }}>3. Started After Fix</div>
          <div style={{ display: "grid", gap: 4 }}>
            {graph.startupSequence.slice(0, 6).map((st) => (
              <div key={st.nodeId} style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 11.5 }}>
                <span style={{ color: st.state === "done" ? "#10b981" : st.state === "active" ? "#f59e0b" : "#ef4444", fontWeight: 700 }}>
                  {st.state === "done" ? "✓" : st.state === "active" ? "◐" : "○"}
                </span>
                <span style={{ fontWeight: 600 }}>{st.order}. {st.title}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Selected Node Deep-Dive Telemetry Inspector */}
      {selected && (
        <div className="topo-inspector" style={{ marginBottom: 10 }}>
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 6, marginBottom: 6 }}>
            <div style={{ display: "flex", alignItems: "center", gap: 6 }}>
              <strong style={{ fontSize: 13.5 }}>{selected.label}</strong>
              <span className={`pill ${selected.status === "up" ? "pill-green" : selected.status === "degraded" ? "pill-warn" : "pill-danger"}`}>
                {palette(selected.status).label}
              </span>
              <span style={{ fontSize: 11.5, color: "var(--text-muted)" }}>{selected.kind} · ns: <code>{selected.namespace}</code></span>
            </div>
            <div style={{ display: "flex", gap: 5 }}>
              {selected.filePath && onOpenFile && (
                <button className="btn btn-sm btn-primary" onClick={() => onOpenFile(selected.filePath!)}>
                  Inspect File
                </button>
              )}
              {selected.chaosTargetId && (() => {
                const faultMap: Record<string, string> = {
                  dns: "dns-down",
                  gateway: "gateway-down",
                  netpol: "netpol-block",
                  workload: "oom-crash",
                  storage: "etcd-pvc",
                  control: "apiserver-down",
                  quota: "scale-zero",
                  metrics: "metrics-drop",
                };
                const fid = faultMap[selected.chaosTargetId];
                if (!fid) return null;
                const isActive = Boolean(globalTopo?.activeFault?.includes(fid));
                return (
                  <button
                    className={`btn btn-sm ${isActive ? "btn-primary" : ""}`}
                    disabled={busyChaos}
                    onClick={() => {
                      if (isActive) {
                        setBusyChaos(true);
                        api.chaosHeal(fid)
                          .then((res) => { setGlobalTopo(res); pushEvent("ok", `Healed fault: ${fid}`); onRefreshCluster?.(); })
                          .catch((err) => pushEvent("error", `Heal failed: ${err instanceof Error ? err.message : String(err)}`))
                          .finally(() => setBusyChaos(false));
                      } else {
                        void runChaos(fid);
                      }
                    }}
                  >
                    {isActive ? `Heal (${fid})` : "Break Node"}
                  </button>
                );
              })()}
            </div>
          </div>

          {selected.boundChecks.length > 0 && (
            <div style={{ display: "grid", gap: 3, marginBottom: 6 }}>
              {selected.boundChecks.map((c) => (
                <div key={c.id} style={{ fontSize: 11.5, color: c.passed ? "#10b981" : "#f87171" }}>
                  {c.passed ? "✓" : "✗"} <strong>{c.desc}</strong> — {c.message}
                  {c.actual && !c.passed ? ` (got: ${c.actual}${c.expect ? `, want: ${c.expect}` : ""})` : ""}
                </div>
              ))}
            </div>
          )}

          <div style={{ display: "grid", gap: 4 }}>
            {selected.diagCommands.map((cmd, idx) => (
              <div key={idx} className="topo-cmd-row">
                <code style={{ flex: 1, overflowX: "auto" }}>$ {cmd}</code>
                <button className="btn btn-sm" style={{ padding: "1px 7px", fontSize: 10.5 }} onClick={() => void copyCmd(cmd)}>
                  {copied === cmd ? "Copied!" : "Copy"}
                </button>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Incident Event Timeline */}
      <div className="topo-timeline">
        <div style={{ fontSize: 11.5, fontWeight: 700, marginBottom: 5, color: "var(--text-muted)", textTransform: "uppercase", letterSpacing: "0.04em" }}>
          Incident Timeline ({timeline.length})
        </div>
        {timeline.map((ev) => {
          const col = ev.severity === "ok" ? "#10b981" : ev.severity === "error" ? "#f87171" : ev.severity === "warn" ? "#fbbf24" : "#38bdf8";
          return (
            <div key={ev.id} style={{ display: "flex", gap: 8, fontSize: 11.5, padding: "2px 0", borderBottom: "1px solid var(--border)" }}>
              <code style={{ color: "var(--text-muted)" }}>{ev.time}</code>
              <span style={{ color: col, fontWeight: 600 }}>●</span>
              <span>{ev.text}</span>
            </div>
          );
        })}
      </div>
    </div>
  );
}
