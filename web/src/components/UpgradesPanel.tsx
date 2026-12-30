import { useEffect, useState } from "react";
import { api, type RoadmapTrack, type SRSItem, type TopologySnapshot } from "../api";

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

export function UpgradesPanel() {
  const [tracks, setTracks] = useState<RoadmapTrack[]>([]);
  const [srs, setSrs] = useState<SRSItem[]>([]);
  const [dueCount, setDueCount] = useState(0);
  const [topo, setTopo] = useState<TopologySnapshot | null>(null);
  const [tab, setTab] = useState<"roadmaps" | "srs" | "topology">("roadmaps");

  const refresh = () => {
    api.roadmaps().then((r) => setTracks(r.tracks || [])).catch(() => {});
    api.srsDue().then((r) => { setSrs(r.items || []); setDueCount(r.dueCount || 0); }).catch(() => {});
    api.topology().then(setTopo).catch(() => {});
  };

  useEffect(() => {
    refresh();
  }, []);

  const inject = async (fault: string) => {
    const res = await api.chaosInject(fault).catch(() => null);
    if (res) setTopo(res);
  };

  const heal = async (fault = "all") => {
    const res = await api.chaosHeal(fault).catch(() => null);
    if (res) setTopo(res);
  };

  const nodeById = new Map((topo?.nodes || []).map((n) => [n.id, n]));

  return (
    <section style={{ marginTop: 22, background: "var(--surface)", color: "var(--text)", border: "1px solid var(--border)", borderRadius: 12, padding: 16 }}>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10, flexWrap: "wrap", marginBottom: 12 }}>
        <div style={{ display: "flex", gap: 6 }}>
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
            <div key={tr.id} style={{ background: "var(--surface-raised, var(--bg))", color: "var(--text)", border: "1px solid var(--border)", borderRadius: 10, padding: 12 }}>
              <div style={{ display: "flex", justifyContent: "space-between", gap: 8 }}>
                <strong style={{ fontSize: 14 }}>{tr.title}</strong>
                <span className="pill">{tr.level}</span>
              </div>
              <p style={{ fontSize: 12, opacity: 0.78, margin: "6px 0 10px" }}>{tr.description}</p>
              <div style={{ height: 6, background: "#1e293b", borderRadius: 99, overflow: "hidden", marginBottom: 8 }}>
                <div style={{ width: `${Math.min(100, tr.progressPct)}%`, height: "100%", background: tr.ready ? "#10b981" : "#3b82f6" }} />
              </div>
              <div style={{ fontSize: 11.5, opacity: 0.75, display: "flex", justifyContent: "space-between" }}>
                <span>{tr.labCount} tasks · ~{tr.estimatedHours}h</span>
                <span>Best {tr.bestScore}%</span>
              </div>
              {tr.prerequisites.length > 0 && (
                <div style={{ fontSize: 11, opacity: 0.65, marginTop: 6 }}>Prereqs: {tr.prerequisites.join(", ")}</div>
              )}
              {tr.bestScore >= 66 && (
                <button className="btn btn-sm" style={{ marginTop: 8 }} onClick={() => downloadCertificate(tr)}>
                  Download Certificate (.svg)
                </button>
              )}
            </div>
          ))}
        </div>
      )}

      {tab === "srs" && (
        <div>
          {srs.length === 0 ? (
            <div style={{ opacity: 0.7, fontSize: 13 }}>Complete a Training, Mastery, or Exam run with missed tasks to schedule Spaced Repetition reviews (1d → 3d → 7d → 14d → 30d).</div>
          ) : (
            <div style={{ display: "grid", gap: 8 }}>
              {srs.map((it) => (
                <div key={`${it.bankId}:${it.questionId}`} style={{ display: "flex", justifyContent: "space-between", alignItems: "center", background: "var(--surface-raised, var(--bg))", color: "var(--text)", border: "1px solid var(--border)", borderRadius: 8, padding: "8px 12px" }}>
                  <div>
                    <strong>{it.bankId} / {it.questionId}</strong>
                    <span style={{ fontSize: 12, opacity: 0.7, marginLeft: 8 }}>streak {it.streak} · interval {it.intervalDays}d</span>
                  </div>
                  <span className={`pill ${it.dueNow ? "pill-warn" : "pill-green"}`}>
                    {it.dueNow ? "DUE NOW" : `Due ${it.dueAt.slice(0, 10)}`}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {tab === "topology" && topo && (
        <div>
          <svg viewBox="0 0 720 240" style={{ width: "100%", maxWidth: 780, background: "#060b14", border: "1px solid #1e293b", borderRadius: 8, marginBottom: 12 }}>
            {topo.edges.map((e, i) => {
              const a = nodeById.get(e.from);
              const b = nodeById.get(e.to);
              if (!a || !b) return null;
              const down = e.status === "down";
              return (
                <g key={i}>
                  <line x1={a.x} y1={a.y} x2={b.x} y2={b.y} stroke={down ? "#ef4444" : "#22c55e"} strokeWidth={2.2} strokeDasharray={down ? "6 4" : undefined} />
                  <text x={(a.x + b.x) / 2} y={(a.y + b.y) / 2 - 5} textAnchor="middle" fill="#94a3b8" fontSize="9.5" fontFamily="monospace">{e.label}</text>
                </g>
              );
            })}
            {topo.nodes.map((n) => {
              const down = n.status === "down";
              return (
                <g key={n.id} transform={`translate(${n.x}, ${n.y})`}>
                  <rect x={-56} y={-22} width={112} height={44} rx={8} fill={down ? "#2a0d12" : "#0b241c"} stroke={down ? "#ef4444" : "#10b981"} strokeWidth={1.6} />
                  <text y={-2} textAnchor="middle" fill="#f8fafc" fontSize="10.5" fontWeight="600">{n.label}</text>
                  <text y={12} textAnchor="middle" fill={down ? "#fca5a5" : "#6ee7b7"} fontSize="9" fontFamily="monospace">{down ? "DOWN" : n.detail}</text>
                </g>
              );
            })}
          </svg>
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>Chaos Fault Drills</strong>
            <button className="btn btn-sm btn-primary" onClick={() => heal("all")}>Heal All</button>
          </div>
          <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(220px, 1fr))", gap: 8 }}>
            {topo.drills.map((d) => (
              <div key={d.id} style={{ background: "var(--surface-raised, var(--bg))", color: "var(--text)", border: `1px solid ${d.active ? "#ef4444" : "var(--border)"}`, borderRadius: 8, padding: 10 }}>
                <div style={{ fontWeight: 600, fontSize: 12.5 }}>{d.title}</div>
                <div style={{ fontSize: 11.5, opacity: 0.72, margin: "4px 0 8px" }}>{d.hint}</div>
                {d.active ? (
                  <button className="btn btn-sm" onClick={() => heal(d.id)}>Heal Fault</button>
                ) : (
                  <button className="btn btn-sm" onClick={() => inject(d.id)}>Inject Fault</button>
                )}
              </div>
            ))}
          </div>
        </div>
      )}
    </section>
  );
}
