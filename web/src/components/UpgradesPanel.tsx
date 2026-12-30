import { useEffect, useMemo, useState } from "react";
import {
  api,
  type ProbeResult,
  type RoadmapTrack,
  type SRSItem,
  type TopologyNode,
  type TopologySnapshot,
} from "../api";

function downloadCertificate(track: RoadmapTrack) {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="900" height="520" viewBox="0 0 900 520">
  <rect width="900" height="520" rx="24" fill="#0b1220"/>
  <rect x="18" y="18" width="864" height="484" rx="18" fill="none" stroke="#38bdf8" stroke-width="2"/>
  <text x="450" y="120" text-anchor="middle" fill="#38bdf8" font-family="sans-serif" font-size="18" letter-spacing="4">KUBE-FORGE CERTIFICATE OF READINESS</text>
  <text x="450" y="210" text-anchor="middle" fill="#f8fafc" font-family="sans-serif" font-size="40" font-weight="700">${track.title}</text>
  <text x="450" y="275" text-anchor="middle" fill="#94a3b8" font-family="sans-serif" font-size="20">Level: ${track.level} · Best Score: ${track.bestScore}% · ${track.labCount} Tasks</text>
  <text x="450" y="345" text-anchor="middle" fill="#34d399" font-family="monospace" font-size="16">VERIFIED LOCALLY · ${new Date().toISOString().slice(0, 10)}</text>
</svg>`;
  const blob = new Blob([svg], { type: "image/svg+xml" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = "kube-forge-certificate.svg";
  a.click();
  URL.revokeObjectURL(url);
}

function fmtMTTR(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

function statusPalette(status: string): { fill: string; stroke: string; text: string; badge: string; label: string } {
  if (status === "down") {
    return { fill: "#3b0f17", stroke: "#ef4444", text: "#fecaca", badge: "#ef4444", label: "DOWN" };
  }
  if (status === "degraded") {
    return { fill: "#3b260b", stroke: "#f59e0b", text: "#fde68a", badge: "#f59e0b", label: "DEGRADED" };
  }
  return { fill: "#0b2a22", stroke: "#10b981", text: "#a7f3d0", badge: "#10b981", label: "HEALTHY" };
}

interface UpgradesPanelProps {
  onStartBank?: (bankId: string) => void;
  onReviewSRS?: (bankId: string, questionIds: string[]) => void;
  onLaunchLab?: (bankId: string, qid: string) => void;
}

export function UpgradesPanel({ onStartBank, onReviewSRS, onLaunchLab }: UpgradesPanelProps) {
  const [tracks, setTracks] = useState<RoadmapTrack[]>([]);
  const [srs, setSrs] = useState<SRSItem[]>([]);
  const [dueCount, setDueCount] = useState(0);
  const [topo, setTopo] = useState<TopologySnapshot | null>(null);
  const [tab, setTab] = useState<"roadmaps" | "srs" | "topology">("roadmaps");

  // Interactive Topology & Chaos state
  const [selectedNodeId, setSelectedNodeId] = useState<string>("workload");
  const [animPaused, setAnimPaused] = useState(false);
  const [categoryFilter, setCategoryFilter] = useState<string>("All");
  const [probe, setProbe] = useState<ProbeResult | null>(null);
  const [probing, setProbing] = useState(false);
  const [probeHighlight, setProbeHighlight] = useState<string | null>(null);
  const [copiedText, setCopiedText] = useState("");
  const [busyFault, setBusyFault] = useState<string | null>(null);
  const [mttrSec, setMttrSec] = useState(0);

  const refresh = () => {
    api.roadmaps().then((r) => setTracks(r.tracks || [])).catch(() => {});
    api.srsDue().then((r) => { setSrs(r.items || []); setDueCount(r.dueCount || 0); }).catch(() => {});
    api.topology().then(setTopo).catch(() => {});
  };

  useEffect(() => {
    refresh();
  }, []);

  // Live MTTR clock ticking while any chaos fault is active
  const incidentSince = topo?.summary?.incidentSince || "";
  useEffect(() => {
    if (!incidentSince || (topo?.activeFault?.length || 0) === 0) {
      setMttrSec(0);
      return;
    }
    const tick = () => {
      const start = new Date(incidentSince).getTime();
      if (!Number.isNaN(start)) {
        setMttrSec(Math.max(0, Math.floor((Date.now() - start) / 1000)));
      }
    };
    tick();
    const id = window.setInterval(tick, 1000);
    return () => window.clearInterval(id);
  }, [incidentSince, topo?.activeFault?.length]);

  const copyCmd = async (cmd: string) => {
    await navigator.clipboard?.writeText(cmd).catch(() => {});
    setCopiedText(cmd);
    window.setTimeout(() => setCopiedText(""), 1800);
  };

  const inject = async (fault: string) => {
    setBusyFault(fault);
    try {
      const res = await api.chaosInject(fault);
      setTopo(res);
      setProbe(null);
    } finally {
      setBusyFault(null);
    }
  };

  const heal = async (fault = "all") => {
    setBusyFault(fault);
    try {
      const res = await api.chaosHeal(fault);
      setTopo(res);
      if (fault === "all") setProbe(null);
    } finally {
      setBusyFault(null);
    }
  };

  const runPreset = async (preset: "random" | "storm") => {
    setBusyFault(preset);
    try {
      const res = await api.chaosPreset(preset);
      setTopo(res);
      setProbe(null);
    } finally {
      setBusyFault(null);
    }
  };

  const runLiveProbe = async () => {
    if (probing) return;
    setProbing(true);
    setProbe(null);
    try {
      const res = await api.chaosProbe();
      // Animate step-by-step traversal across each hop in the SVG graph
      for (const hop of res.hops) {
        setProbeHighlight(hop.node);
        setSelectedNodeId(hop.node);
        await new Promise((r) => window.setTimeout(r, 260));
        if (hop.status === "failed") break;
      }
      setProbe(res);
      // Refresh event timeline from topology endpoint
      api.topology().then(setTopo).catch(() => {});
    } finally {
      setProbeHighlight(null);
      setProbing(false);
    }
  };

  const nodeById = useMemo(
    () => new Map((topo?.nodes || []).map((n) => [n.id, n])),
    [topo?.nodes]
  );

  const selectedNode: TopologyNode | undefined = nodeById.get(selectedNodeId) || topo?.nodes?.[0];

  const categories = useMemo(() => {
    const set = new Set<string>(["All"]);
    (topo?.drills || []).forEach((d) => { if (d.category) set.add(d.category); });
    return Array.from(set);
  }, [topo?.drills]);

  const filteredDrills = useMemo(
    () => (topo?.drills || []).filter((d) => categoryFilter === "All" || d.category === categoryFilter),
    [topo?.drills, categoryFilter]
  );

  const summary = topo?.summary;

  return (
    <section
      style={{
        marginTop: 22,
        background: "var(--surface)",
        color: "var(--text)",
        border: "1px solid var(--border)",
        borderRadius: 14,
        padding: 16,
      }}
    >
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10, flexWrap: "wrap", marginBottom: 14 }}>
        <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
          <button className={`btn btn-sm ${tab === "roadmaps" ? "btn-primary" : ""}`} onClick={() => setTab("roadmaps")}>
            Skill Trees ({tracks.length})
          </button>
          <button className={`btn btn-sm ${tab === "srs" ? "btn-primary" : ""}`} onClick={() => setTab("srs")}>
            SRS Queue {dueCount > 0 ? `(${dueCount} due)` : ""}
          </button>
          <button className={`btn btn-sm ${tab === "topology" ? "btn-primary" : ""}`} onClick={() => setTab("topology")}>
            Topology &amp; Chaos {topo?.activeFault?.length ? `(${topo.activeFault.length} active)` : ""}
          </button>
        </div>
        <button className="btn btn-sm" onClick={refresh}>Refresh</button>
      </div>

      {tab === "roadmaps" && (
        <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(250px, 1fr))", gap: 12 }}>
          {tracks.map((tr) => (
            <div
              key={tr.id}
              style={{
                background: "var(--surface-raised, var(--bg))",
                color: "var(--text)",
                border: "1px solid var(--border)",
                borderRadius: 10,
                padding: 12,
              }}
            >
              <div style={{ display: "flex", justifyContent: "space-between", gap: 8 }}>
                <strong style={{ fontSize: 14 }}>{tr.title}</strong>
                <span className="pill">{tr.level}</span>
              </div>
              <p style={{ fontSize: 12, color: "var(--text-muted)", margin: "6px 0 10px" }}>{tr.description}</p>
              <div style={{ height: 6, background: "var(--border)", borderRadius: 99, overflow: "hidden", marginBottom: 8 }}>
                <div style={{ width: `${Math.min(100, tr.progressPct)}%`, height: "100%", background: tr.ready ? "#10b981" : "#3b82f6", transition: "width 0.35s ease" }} />
              </div>
              <div style={{ fontSize: 11.5, color: "var(--text-muted)", display: "flex", justifyContent: "space-between" }}>
                <span>{tr.labCount} tasks · ~{tr.estimatedHours}h</span>
                <span>Best {tr.bestScore}%</span>
              </div>
              {tr.prerequisites.length > 0 && (
                <div style={{ fontSize: 11, color: "var(--text-muted)", marginTop: 6 }}>Prereqs: {tr.prerequisites.join(", ")}</div>
              )}
              <div style={{ display: "flex", gap: 6, flexWrap: "wrap", marginTop: 8 }}>
                {onStartBank && tr.banks[0] && (
                  <button className="btn btn-sm btn-primary" onClick={() => onStartBank(tr.banks[0])}>
                    Start Track →
                  </button>
                )}
                {tr.bestScore >= 66 && (
                  <button className="btn btn-sm" onClick={() => downloadCertificate(tr)}>
                    Certificate (.svg)
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      {tab === "srs" && (
        <div>
          {srs.length === 0 ? (
            <div style={{ color: "var(--text-muted)", fontSize: 13 }}>
              Complete a Training, Mastery, or Exam run with missed tasks to schedule Spaced Repetition reviews (1d → 3d → 7d → 14d → 30d).
            </div>
          ) : (
            <div style={{ display: "grid", gap: 8 }}>
              {onReviewSRS && dueCount > 0 && (() => {
                const byBank = new Map<string, string[]>();
                srs.filter((i) => i.dueNow).forEach((i) => {
                  const arr = byBank.get(i.bankId) || [];
                  arr.push(i.questionId);
                  byBank.set(i.bankId, arr);
                });
                return (
                  <div style={{ display: "flex", gap: 6, flexWrap: "wrap", marginBottom: 4 }}>
                    {Array.from(byBank.entries()).map(([bid, qids]) => (
                      <button key={bid} className="btn btn-sm btn-primary" onClick={() => onReviewSRS(bid, qids)}>
                        Review Due in {bid} ({qids.length})
                      </button>
                    ))}
                  </div>
                );
              })()}
              {srs.map((it) => (
                <div
                  key={`${it.bankId}:${it.questionId}`}
                  style={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "center",
                    background: "var(--surface-raised, var(--bg))",
                    color: "var(--text)",
                    border: "1px solid var(--border)",
                    borderRadius: 8,
                    padding: "8px 12px",
                  }}
                >
                  <div>
                    <strong>{it.bankId} / {it.questionId}</strong>
                    <span style={{ fontSize: 12, color: "var(--text-muted)", marginLeft: 8 }}>
                      streak {it.streak} · interval {it.intervalDays}d
                    </span>
                  </div>
                  <div style={{ display: "flex", gap: 6, alignItems: "center" }}>
                    <span className={`pill ${it.dueNow ? "pill-warn" : "pill-green"}`}>
                      {it.dueNow ? "DUE NOW" : `Due ${it.dueAt.slice(0, 10)}`}
                    </span>
                    {onReviewSRS && (
                      <button className="btn btn-sm" onClick={() => onReviewSRS(it.bankId, [it.questionId])}>
                        Review
                      </button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {tab === "topology" && topo && (
        <div className={animPaused ? "topo-paused" : ""}>
          {/* Live Cluster Health KPI Strip */}
          <div className="topo-kpi-grid">
            <div className="topo-kpi-card">
              <div className="topo-kpi-label">Healthy Nodes</div>
              <div className="topo-kpi-value" style={{ color: (summary?.downNodes || 0) > 0 ? "#ef4444" : (summary?.degradedNodes || 0) > 0 ? "#f59e0b" : "#10b981" }}>
                {summary ? `${summary.healthyNodes}/${summary.totalNodes}` : `${topo.nodes.filter((n) => n.status === "up").length}/${topo.nodes.length}`}
              </div>
            </div>
            <div className="topo-kpi-card">
              <div className="topo-kpi-label">Avg Latency</div>
              <div className="topo-kpi-value" style={{ color: (summary?.avgLatencyMs || 0) > 200 ? "#f59e0b" : "#38bdf8" }}>
                {summary?.avgLatencyMs ?? 0}ms
              </div>
            </div>
            <div className="topo-kpi-card">
              <div className="topo-kpi-label">Error Rate</div>
              <div className="topo-kpi-value" style={{ color: (summary?.errorRatePct || 0) > 0 ? "#ef4444" : "#10b981" }}>
                {summary?.errorRatePct?.toFixed(1) ?? "0.0"}%
              </div>
            </div>
            <div className="topo-kpi-card">
              <div className="topo-kpi-label">Active Faults</div>
              <div className="topo-kpi-value" style={{ color: topo.activeFault.length > 0 ? "#ef4444" : "var(--text)" }}>
                {topo.activeFault.length}
              </div>
            </div>
            <div className="topo-kpi-card">
              <div className="topo-kpi-label">MTTR Clock</div>
              <div className="topo-kpi-value" style={{ color: mttrSec > 0 ? "#f59e0b" : "var(--text-muted)", fontFamily: "ui-monospace, monospace" }}>
                {mttrSec > 0 ? fmtMTTR(mttrSec) : "00:00"}
              </div>
            </div>
          </div>

          {/* Action Toolbar */}
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 8, flexWrap: "wrap", marginBottom: 10 }}>
            <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
              <button className="btn btn-sm btn-primary" disabled={probing} onClick={() => void runLiveProbe()}>
                {probing ? "Tracing Request..." : "▶ Run Live Probe"}
              </button>
              <button className="btn btn-sm" disabled={busyFault !== null} onClick={() => void runPreset("random")}>
                🎲 Random Fault
              </button>
              <button className="btn btn-sm btn-danger" disabled={busyFault !== null} onClick={() => void runPreset("storm")}>
                ⚡ SEV-1 Cascade Storm
              </button>
              <button className="btn btn-sm" onClick={() => setAnimPaused((p) => !p)}>
                {animPaused ? "Resume Anim" : "Pause Anim"}
              </button>
            </div>
            <button className="btn btn-sm" disabled={topo.activeFault.length === 0 || busyFault !== null} onClick={() => void heal("all")}>
              ✓ Heal All
            </button>
          </div>

          {/* Animated SVG Architecture Graph */}
          <div style={{ position: "relative", borderRadius: 12, overflow: "hidden", border: "1px solid #1e293b", marginBottom: 12 }}>
            <svg viewBox="0 0 740 264" style={{ width: "100%", display: "block", background: "radial-gradient(circle at 50% 45%, #0f1f3a 0%, #070d18 100%)" }}>
              <defs>
                <pattern id="kf-topo-grid" width="28" height="28" patternUnits="userSpaceOnUse">
                  <path d="M 28 0 L 0 0 0 28" fill="none" stroke="#1e293b" strokeWidth="0.6" strokeOpacity="0.65" />
                </pattern>
                <filter id="kf-node-glow" x="-40%" y="-40%" width="180%" height="180%">
                  <feGaussianBlur stdDeviation="4" result="blur" />
                  <feMerge>
                    <feMergeNode in="blur" />
                    <feMergeNode in="SourceGraphic" />
                  </feMerge>
                </filter>
              </defs>

              <rect width="740" height="264" fill="url(#kf-topo-grid)" />

              {/* Animated edges & moving traffic particles */}
              {topo.edges.map((e, i) => {
                const a = nodeById.get(e.from);
                const b = nodeById.get(e.to);
                if (!a || !b) return null;
                const isDown = e.status === "down";
                const isDeg = e.status === "degraded";
                const stroke = isDown ? "#ef4444" : isDeg ? "#f59e0b" : "#10b981";
                const pathId = `kf-edge-${i}`;
                const d = `M ${a.x} ${a.y} L ${b.x} ${b.y}`;
                const midX = (a.x + b.x) / 2;
                const midY = (a.y + b.y) / 2;
                return (
                  <g key={i}>
                    {/* Base subtle track */}
                    <path id={pathId} d={d} fill="none" stroke={stroke} strokeOpacity={0.22} strokeWidth={4} />
                    {/* Animated flowing dashes */}
                    <path
                      d={d}
                      fill="none"
                      stroke={stroke}
                      strokeWidth={2.2}
                      className={isDown ? "topo-edge-down" : isDeg ? "topo-edge-slow" : "topo-edge-flow"}
                    />
                    {/* Moving glowing packet particle */}
                    {!animPaused && !isDown && (
                      <circle r={isDeg ? 3.5 : 4} fill={isDeg ? "#fbbf24" : "#34d399"} filter="url(#kf-node-glow)">
                        <animateMotion dur={isDeg ? "2.8s" : "1.6s"} repeatCount="indefinite" path={d} />
                      </circle>
                    )}
                    {/* Blocked red X badge when edge is down */}
                    {isDown && (
                      <g transform={`translate(${midX}, ${midY})`}>
                        <circle r={9} fill="#450a0a" stroke="#ef4444" strokeWidth={1.6} />
                        <text y={3.5} textAnchor="middle" fill="#fecaca" fontSize="11" fontWeight="700">×</text>
                      </g>
                    )}
                    {/* Edge protocol + latency label */}
                    <text x={midX} y={midY - 12} textAnchor="middle" fill="#cbd5e1" fontSize="9" fontFamily="ui-monospace, monospace">
                      {e.label}{e.latencyMs ? ` · ${e.latencyMs}ms` : ""}
                    </text>
                  </g>
                );
              })}

              {/* Interactive nodes with radar pulse rings */}
              {topo.nodes.map((n) => {
                const pal = statusPalette(n.status);
                const selected = selectedNode?.id === n.id;
                const probeActive = probeHighlight === n.id;
                return (
                  <g
                    key={n.id}
                    transform={`translate(${n.x}, ${n.y})`}
                    className="topo-node"
                    onClick={() => setSelectedNodeId(n.id)}
                  >
                    {/* Radar ripple on DOWN or DEGRADED or active probe hop */}
                    {(n.status === "down" || n.status === "degraded" || probeActive) && (
                      <circle
                        className="topo-radar"
                        r={30}
                        fill="none"
                        stroke={probeActive ? "#38bdf8" : pal.stroke}
                        strokeWidth={2.2}
                      />
                    )}
                    {/* Selection ring */}
                    {(selected || probeActive) && (
                      <rect
                        x={-68}
                        y={-30}
                        width={136}
                        height={60}
                        rx={12}
                        fill="none"
                        stroke={probeActive ? "#38bdf8" : "#60a5fa"}
                        strokeWidth={2}
                        strokeDasharray="4 3"
                      />
                    )}
                    <rect
                      x={-62}
                      y={-25}
                      width={124}
                      height={50}
                      rx={10}
                      fill={pal.fill}
                      stroke={pal.stroke}
                      strokeWidth={selected ? 2.4 : 1.7}
                      filter={n.status === "down" || probeActive ? "url(#kf-node-glow)" : undefined}
                    />
                    {/* Status dot */}
                    <circle cx={-48} cy={-10} r={4} fill={pal.badge} />
                    <text x={6} y={-6} textAnchor="middle" fill="#f8fafc" fontSize="10.5" fontWeight="700">
                      {n.label}
                    </text>
                    <text y={8} textAnchor="middle" fill={pal.text} fontSize="8.8" fontFamily="ui-monospace, monospace">
                      {pal.label} · {n.latencyMs ?? 0}ms
                    </text>
                    <text y={20} textAnchor="middle" fill="#94a3b8" fontSize="8" fontFamily="ui-monospace, monospace">
                      {n.errorRatePct ? `${n.errorRatePct}% err` : n.detail}
                    </text>
                  </g>
                );
              })}
            </svg>
            <div style={{ position: "absolute", left: 10, bottom: 8, display: "flex", gap: 10, fontSize: 10.5, color: "#cbd5e1", background: "rgba(2,6,23,0.72)", padding: "3px 8px", borderRadius: 6 }}>
              <span><strong style={{ color: "#10b981" }}>●</strong> Healthy</span>
              <span><strong style={{ color: "#f59e0b" }}>●</strong> Degraded</span>
              <span><strong style={{ color: "#ef4444" }}>●</strong> Down</span>
              <span style={{ opacity: 0.75 }}>Click any node to inspect</span>
            </div>
          </div>

          {/* Live Probe Hop-by-Hop Trace */}
          {probe && (
            <div className="topo-inspector" style={{ borderColor: probe.ok ? "#10b981" : "#ef4444" }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
                <strong style={{ fontSize: 13, color: probe.ok ? "#10b981" : "#ef4444" }}>
                  {probe.ok ? "✓" : "✗"} {probe.summary}
                </strong>
                <span style={{ fontSize: 11.5, color: "var(--text-muted)", fontFamily: "monospace" }}>
                  HTTP {probe.httpCode} · {probe.totalMs}ms · {probe.checkedAt}
                </span>
              </div>
              <div className="topo-hop-strip">
                {probe.hops.map((h) => {
                  const col = h.status === "ok" ? "#10b981" : h.status === "slow" ? "#f59e0b" : h.status === "failed" ? "#ef4444" : "#64748b";
                  return (
                    <div key={h.node} className="topo-hop-card" style={{ borderColor: col }}>
                      <div style={{ fontWeight: 700, color: col }}>{h.status.toUpperCase()} · {h.latencyMs}ms</div>
                      <div style={{ fontWeight: 600 }}>{h.label}</div>
                      <div style={{ fontSize: 10, color: "var(--text-muted)", marginTop: 2 }}>{h.detail}</div>
                    </div>
                  );
                })}
              </div>
            </div>
          )}

          {/* Selected Node Telemetry & Remediation Inspector */}
          {selectedNode && (
            <div className="topo-inspector">
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 10, flexWrap: "wrap", marginBottom: 8 }}>
                <div>
                  <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                    <strong style={{ fontSize: 14.5 }}>{selectedNode.label}</strong>
                    <span className={`pill ${selectedNode.status === "up" ? "pill-green" : selectedNode.status === "degraded" ? "pill-warn" : "pill-danger"}`}>
                      {statusPalette(selectedNode.status).label}
                    </span>
                    {selectedNode.relatedLab && <span className="pill pill-blue">Lab: {selectedNode.relatedLab}</span>}
                  </div>
                  <div style={{ fontSize: 12, color: "var(--text-muted)", marginTop: 2 }}>
                    {selectedNode.kind} · ns: <code>{selectedNode.namespace}</code> · Latency: <strong>{selectedNode.latencyMs ?? 0}ms</strong> · Error: <strong>{selectedNode.errorRatePct ?? 0}%</strong> · Throughput: <strong>{selectedNode.rps ?? 0} rps</strong>
                  </div>
                </div>
                <div style={{ display: "flex", gap: 6 }}>
                  {onLaunchLab && selectedNode.relatedLab && (
                    <button className="btn btn-sm btn-primary" onClick={() => onLaunchLab("capstone-incidents", selectedNode.relatedLab!)}>
                      Launch {selectedNode.relatedLab} →
                    </button>
                  )}
                  {topo.drills.filter((d) => d.target === selectedNode.id && d.active).map((d) => (
                    <button key={d.id} className="btn btn-sm btn-primary" onClick={() => void heal(d.id)}>
                      Fix {d.title}
                    </button>
                  ))}
                  {topo.drills.some((d) => d.target === selectedNode.id && !d.active) && (
                    <button
                      className="btn btn-sm"
                      onClick={() => {
                        const first = topo.drills.find((d) => d.target === selectedNode.id && !d.active);
                        if (first) void inject(first.id);
                      }}
                    >
                      Break This Node
                    </button>
                  )}
                </div>
              </div>

              {selectedNode.rootCauses && selectedNode.rootCauses.length > 0 && (
                <div style={{ marginBottom: 8, fontSize: 12.5, color: selectedNode.status === "down" ? "#ef4444" : "#d97706" }}>
                  <strong>Active Impact:</strong> {selectedNode.rootCauses.join(" · ")}
                </div>
              )}

              {selectedNode.diagCommands && selectedNode.diagCommands.length > 0 && (
                <div style={{ display: "grid", gap: 5 }}>
                  {selectedNode.diagCommands.map((cmd, idx) => (
                    <div key={idx} className="topo-cmd-row">
                      <code style={{ flex: 1, overflowX: "auto" }}>$ {cmd}</code>
                      <button className="btn btn-sm" style={{ padding: "2px 8px", fontSize: 11 }} onClick={() => void copyCmd(cmd)}>
                        {copiedText === cmd ? "Copied!" : "Copy"}
                      </button>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}

          {/* Category Filter + Chaos Drills Grid */}
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 8, flexWrap: "wrap", marginBottom: 8 }}>
            <strong style={{ fontSize: 13.5 }}>Chaos Fault Drills ({filteredDrills.length})</strong>
            <div style={{ display: "flex", gap: 4, flexWrap: "wrap" }}>
              {categories.map((cat) => (
                <button
                  key={cat}
                  className={`btn btn-sm ${categoryFilter === cat ? "btn-primary" : ""}`}
                  style={{ fontSize: 11, padding: "2px 8px" }}
                  onClick={() => setCategoryFilter(cat)}
                >
                  {cat}
                </button>
              ))}
            </div>
          </div>

          <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(240px, 1fr))", gap: 10, marginBottom: 14 }}>
            {filteredDrills.map((d) => (
              <div
                key={d.id}
                style={{
                  background: "var(--surface-raised, var(--bg))",
                  color: "var(--text)",
                  border: `1px solid ${d.active ? "#ef4444" : "var(--border)"}`,
                  borderRadius: 10,
                  padding: 11,
                  display: "flex",
                  flexDirection: "column",
                  gap: 6,
                }}
              >
                <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 6 }}>
                  <strong style={{ fontSize: 12.5 }}>{d.title}</strong>
                  <span className={`pill ${d.severity === "SEV-1" ? "pill-danger" : "pill-warn"}`} style={{ fontSize: 10 }}>
                    {d.severity || "SEV-2"}
                  </span>
                </div>
                <div style={{ fontSize: 11.5, color: "var(--text-muted)", flex: 1 }}>{d.hint}</div>
                {d.blastRadius && d.blastRadius.length > 0 && (
                  <div style={{ fontSize: 10.5, color: "var(--text-muted)" }}>
                    Blast: {d.blastRadius.join(" → ")}
                  </div>
                )}
                <div style={{ display: "flex", gap: 6, alignItems: "center", justifyContent: "space-between", marginTop: 2 }}>
                  {d.active ? (
                    <button className="btn btn-sm btn-primary" disabled={busyFault !== null} onClick={() => void heal(d.id)}>
                      Heal Fault
                    </button>
                  ) : (
                    <button className="btn btn-sm" disabled={busyFault !== null} onClick={() => void inject(d.id)}>
                      Inject Fault
                    </button>
                  )}
                  <span style={{ fontSize: 10.5, color: "var(--text-muted)" }}>
                    {d.mttrTargetSec ? `MTTR ≤ ${d.mttrTargetSec}s` : ""}{d.relatedLab ? ` · ${d.relatedLab}` : ""}
                  </span>
                </div>
                {d.active && d.remediationCmd && (
                  <div className="topo-cmd-row" style={{ marginTop: 4 }}>
                    <code style={{ flex: 1, fontSize: 10.5, overflowX: "auto" }}>{d.remediationCmd}</code>
                    <button className="btn btn-sm" style={{ padding: "1px 6px", fontSize: 10 }} onClick={() => void copyCmd(d.remediationCmd!)}>
                      {copiedText === d.remediationCmd ? "✓" : "Copy"}
                    </button>
                  </div>
                )}
              </div>
            ))}
          </div>

          {/* Live Incident Event Timeline */}
          <div className="topo-timeline">
            <div style={{ fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
              Incident Event Timeline ({topo.events?.length || 0})
            </div>
            {(!topo.events || topo.events.length === 0) ? (
              <div style={{ fontSize: 12, color: "var(--text-muted)" }}>
                All systems nominal. Inject a fault, trigger a SEV-1 Cascade Storm, or run a Live Probe to trace incidents in real time.
              </div>
            ) : (
              <div style={{ display: "grid", gap: 4 }}>
                {topo.events.map((ev, i) => {
                  const col = ev.severity === "error" ? "#ef4444" : ev.severity === "warn" ? "#f59e0b" : ev.severity === "ok" ? "#10b981" : "#38bdf8";
                  return (
                    <div key={i} style={{ display: "flex", gap: 8, fontSize: 11.5, alignItems: "baseline" }}>
                      <code style={{ color: "var(--text-muted)", fontSize: 10.5 }}>{ev.time}</code>
                      <span style={{ color: col, fontWeight: 700, fontSize: 10, minWidth: 52, textTransform: "uppercase" }}>[{ev.kind}]</span>
                      <span>{ev.message}</span>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      )}
    </section>
  );
}
