import { useEffect, useState } from "react";
import { api } from "../api";

type HubTab = "contexts" | "security" | "sprints" | "snapshots" | "explain" | "warroom" | "packs";

interface Props {
  open: boolean;
  onClose: () => void;
  onSessionChanged: () => void;
  activeSessionRunning: boolean;
}

export function OperationsHub({ open, onClose, onSessionChanged, activeSessionRunning }: Props) {
  const [tab, setTab] = useState<HubTab>("sprints");
  const [msg, setMsg] = useState("");
  const [contexts, setContexts] = useState<{ name: string; cluster: string; namespace: string; region: string; version: string; role: string; active: boolean; live: boolean }[]>([]);
  const [secEvents, setSecEvents] = useState<{ id: string; time: string; source: string; severity: string; rule: string; namespace: string; resource: string; user: string; message: string }[]>([]);
  const [secFilter, setSecFilter] = useState("ALL");
  const [sprints, setSprints] = useState<{ id: string; title: string; description: string; bankId: string; minutes: number; questionIds: string[]; difficulty: string }[]>([]);
  const [snaps, setSnaps] = useState<{ id: string; label: string; createdAt: string; bankId: string; seed: string; fileCount: number }[]>([]);
  const [snapLabel, setSnapLabel] = useState("");
  const [schemas, setSchemas] = useState<{ resource: string; apiVersion: string; kind: string; summary: string; fields: string[]; example: string }[]>([]);
  const [selectedSchema, setSelectedSchema] = useState("deployment");
  const [packJson, setPackJson] = useState("");
  const [room, setRoom] = useState<{ code: string; title: string; bankId: string; seed: string; fault: string; leaderboard: { handle: string; scorePct: number; mttrSec: number; submittedAt: string }[] } | null>(null);
  const [roomCodeInput, setRoomCodeInput] = useState("");
  const [handle, setHandle] = useState("");
  const [scoreIn, setScoreIn] = useState(100);
  const [mttrIn, setMttrIn] = useState(45);

  const loadAll = (sev = secFilter) => {
    api.clusterContexts().then((r) => setContexts(r.contexts || [])).catch(() => {});
    api.securityEvents(sev).then((r) => setSecEvents(r.events || [])).catch(() => {});
    api.sprints().then((r) => setSprints(r.sprints || [])).catch(() => {});
    api.snapshots().then((r) => setSnaps(r.snapshots || [])).catch(() => {});
    api.explainList().then((r) => setSchemas(r.resources || [])).catch(() => {});
  };

  useEffect(() => {
    if (!open) return;
    setMsg("");
    loadAll();
  }, [open]);

  if (!open) return null;

  const activeSchema = schemas.find((s) => s.resource === selectedSchema) || schemas[0];

  const downloadBlob = (content: string, name: string, type: string) => {
    const b = new Blob([content], { type });
    const u = URL.createObjectURL(b);
    const a = document.createElement("a");
    a.href = u;
    a.download = name;
    a.click();
    URL.revokeObjectURL(u);
  };

  const exportSRS = async (format: "anki" | "csv") => {
    try {
      const { items } = await api.srsDue();
      const rows = items || [];
      if (format === "csv") {
        const esc = (v: string | number) => {
          const s = String(v);
          return /[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
        };
        const lines = [
          ["Front", "Back", "Bank", "QuestionID", "Streak", "IntervalDays", "DueAt"].join(","),
          ...rows.map((it) =>
            [
              `[${it.bankId}] Review ${it.questionId}`,
              `Streak ${it.streak} · Next interval ${it.intervalDays}d · Due ${String(it.dueAt).slice(0, 10)}`,
              it.bankId,
              it.questionId,
              it.streak,
              it.intervalDays,
              it.dueAt,
            ].map(esc).join(",")
          ),
        ];
        downloadBlob(lines.join("\n") + "\n", "kube-forge-srs.csv", "text/csv;charset=utf-8");
        setMsg(`Exported ${rows.length} SRS item(s) to CSV.`);
      } else {
        const lines = rows.map(
          (it) =>
            `[${it.bankId}] Review ${it.questionId}\tStreak ${it.streak} · Next interval ${it.intervalDays}d · Due ${String(it.dueAt).slice(0, 10)}\t${it.bankId}`
        );
        downloadBlob(lines.join("\n") + (lines.length ? "\n" : ""), "kube-forge-anki.tsv", "text/tab-separated-values;charset=utf-8");
        setMsg(`Exported ${rows.length} Anki card(s) to TSV.`);
      }
    } catch (e) {
      setMsg(e instanceof Error ? e.message : "Failed to export SRS deck.");
    }
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" style={{ width: "min(960px, 95vw)", maxHeight: "90vh", display: "flex", flexDirection: "column" }} onClick={(e) => e.stopPropagation()}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 8, marginBottom: 10 }}>
          <h3 style={{ margin: 0 }}>SRE Operations Hub</h3>
          <div style={{ display: "flex", gap: 6 }}>
            <button className="btn btn-sm" onClick={() => void exportSRS("anki")}>Export Anki (.tsv)</button>
            <button className="btn btn-sm" onClick={() => void exportSRS("csv")}>Export CSV</button>
            <button className="btn btn-sm" onClick={onClose}>Close</button>
          </div>
        </div>

        <div style={{ display: "flex", gap: 6, flexWrap: "wrap", marginBottom: 10 }}>
          {([
            ["sprints", "Timed Sprints"],
            ["contexts", "Clusters"],
            ["security", "Security Events"],
            ["snapshots", "Snapshots"],
            ["explain", "Schema Explorer"],
            ["warroom", "War Room"],
            ["packs", "Bank Packs"],
          ] as [HubTab, string][]).map(([k, lbl]) => (
            <button key={k} className={`btn btn-sm ${tab === k ? "btn-primary" : ""}`} onClick={() => { setTab(k); setMsg(""); }}>
              {lbl}
            </button>
          ))}
        </div>

        {msg && <div style={{ color: "#38bdf8", fontSize: 12.5, marginBottom: 8 }}>{msg}</div>}

        <div style={{ flex: 1, overflow: "auto" }}>
          {tab === "sprints" && (
            <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(260px, 1fr))", gap: 10 }}>
              {sprints.map((sp) => (
                <div key={sp.id} style={{ background: "var(--surface-raised, var(--bg))", border: "1px solid var(--border)", borderRadius: 10, padding: 12 }}>
                  <div style={{ display: "flex", justifyContent: "space-between", gap: 6 }}>
                    <strong style={{ fontSize: 13.5 }}>{sp.title}</strong>
                    <span className="pill pill-warn">{sp.minutes}m</span>
                  </div>
                  <p style={{ fontSize: 12, color: "var(--text-muted)", margin: "6px 0 8px" }}>{sp.description}</p>
                  <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                    <span className="pill pill-blue">{sp.questionIds.length} labs · {sp.difficulty}</span>
                    <button
                      className="btn btn-sm btn-primary"
                      onClick={() => {
                        api.startSprint(sp.id)
                          .then(() => { onSessionChanged(); onClose(); })
                          .catch((e) => setMsg(e.message));
                      }}
                    >
                      Start Sprint →
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}

          {tab === "contexts" && (
            <div style={{ display: "grid", gap: 8 }}>
              {contexts.map((c) => (
                <div key={c.name} style={{ display: "flex", justifyContent: "space-between", alignItems: "center", background: "var(--surface-raised, var(--bg))", border: `1px solid ${c.active ? "#10b981" : "var(--border)"}`, borderRadius: 10, padding: "10px 14px" }}>
                  <div>
                    <strong>{c.name}</strong> {c.active && <span className="pill pill-green">ACTIVE</span>} {c.live && <span className="pill pill-blue">LIVE</span>}
                    <div style={{ fontSize: 12, color: "var(--text-muted)" }}>
                      {c.cluster} · ns: <code>{c.namespace}</code> · {c.region} · {c.version} ({c.role})
                    </div>
                  </div>
                  <button
                    className={`btn btn-sm ${c.active ? "" : "btn-primary"}`}
                    disabled={c.active}
                    onClick={() => {
                      api.useClusterContext(c.name)
                        .then((r) => { setContexts(r.contexts); setMsg(`Switched kubectl context to ${c.name}.`); })
                        .catch((e) => setMsg(e.message));
                    }}
                  >
                    {c.active ? "Current" : "Use Context"}
                  </button>
                </div>
              ))}
            </div>
          )}

          {tab === "security" && (
            <div>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 6, flexWrap: "wrap", marginBottom: 8 }}>
                <div style={{ display: "flex", gap: 4 }}>
                  {["ALL", "CRITICAL", "ERROR", "WARNING", "INFO"].map((sev) => (
                    <button key={sev} className={`btn btn-sm ${secFilter === sev ? "btn-primary" : ""}`} onClick={() => { setSecFilter(sev); api.securityEvents(sev).then((r) => setSecEvents(r.events || [])); }}>
                      {sev}
                    </button>
                  ))}
                </div>
                <button className="btn btn-sm" onClick={() => downloadBlob(JSON.stringify(secEvents, null, 2), "kube-forge-audit.json", "application/json")}>
                  Download Audit JSON
                </button>
              </div>
              <div style={{ display: "grid", gap: 6 }}>
                {secEvents.map((ev) => {
                  const col = ev.severity === "CRITICAL" ? "pill-danger" : ev.severity === "ERROR" ? "pill-danger" : ev.severity === "WARNING" ? "pill-warn" : "pill-blue";
                  return (
                    <div key={ev.id} style={{ background: "var(--surface-raised, var(--bg))", border: "1px solid var(--border)", borderRadius: 8, padding: "8px 10px", fontSize: 12 }}>
                      <div style={{ display: "flex", gap: 6, alignItems: "center", marginBottom: 3 }}>
                        <code style={{ color: "var(--text-muted)" }}>{ev.time}</code>
                        <span className={`pill ${col}`}>{ev.severity}</span>
                        <span className="pill">{ev.source}</span>
                        <strong>{ev.rule}</strong>
                        <span style={{ color: "var(--text-muted)" }}>{ev.namespace}/{ev.resource}</span>
                      </div>
                      <div>{ev.message}</div>
                    </div>
                  );
                })}
              </div>
            </div>
          )}

          {tab === "snapshots" && (
            <div>
              <div style={{ display: "flex", gap: 8, marginBottom: 10 }}>
                <input className="input" style={{ flex: 1 }} placeholder="Snapshot label (optional)" value={snapLabel} onChange={(e) => setSnapLabel(e.target.value)} />
                <button
                  className="btn btn-sm btn-primary"
                  disabled={!activeSessionRunning}
                  onClick={() => {
                    api.saveSnapshot(snapLabel)
                      .then((r) => { setMsg(`Saved snapshot ${r.id} (${r.fileCount} files).`); setSnapLabel(""); loadAll(); })
                      .catch((e) => setMsg(e.message));
                  }}
                >
                  Save Active Session
                </button>
              </div>
              {snaps.length === 0 ? (
                <div style={{ color: "var(--text-muted)", fontSize: 13 }}>No snapshots saved yet. Start a session and click Save Active Session to resume overnight.</div>
              ) : (
                <div style={{ display: "grid", gap: 8 }}>
                  {snaps.map((sn) => (
                    <div key={sn.id} style={{ display: "flex", justifyContent: "space-between", alignItems: "center", background: "var(--surface-raised, var(--bg))", border: "1px solid var(--border)", borderRadius: 8, padding: "8px 12px" }}>
                      <div>
                        <strong>{sn.label}</strong>
                        <div style={{ fontSize: 11.5, color: "var(--text-muted)" }}>{sn.bankId} · seed {sn.seed} · {sn.fileCount} files · {sn.createdAt.slice(0, 16).replace("T", " ")}</div>
                      </div>
                      <div style={{ display: "flex", gap: 6 }}>
                        <button className="btn btn-sm btn-primary" onClick={() => api.restoreSnapshot(sn.id).then(() => { onSessionChanged(); onClose(); }).catch((e) => setMsg(e.message))}>Resume</button>
                        <button className="btn btn-sm" onClick={() => api.deleteSnapshot(sn.id).then(() => loadAll())}>Delete</button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}

          {tab === "explain" && (
            <div style={{ display: "grid", gridTemplateColumns: "180px 1fr", gap: 12 }}>
              <div style={{ display: "grid", gap: 4, alignContent: "start" }}>
                {schemas.map((sc) => (
                  <button key={sc.resource} className={`btn btn-sm ${selectedSchema === sc.resource ? "btn-primary" : ""}`} style={{ justifyContent: "flex-start" }} onClick={() => setSelectedSchema(sc.resource)}>
                    {sc.kind}
                  </button>
                ))}
              </div>
              {activeSchema && (
                <div style={{ background: "var(--surface-raised, var(--bg))", border: "1px solid var(--border)", borderRadius: 10, padding: 12 }}>
                  <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                    <h4 style={{ margin: 0 }}>{activeSchema.kind} <code style={{ fontSize: 12, color: "var(--text-muted)" }}>({activeSchema.apiVersion})</code></h4>
                    <button className="btn btn-sm" onClick={() => { navigator.clipboard?.writeText(activeSchema.example); setMsg("Copied YAML example."); }}>Copy YAML</button>
                  </div>
                  <p style={{ fontSize: 12.5, color: "var(--text-muted)" }}>{activeSchema.summary}</p>
                  <ul style={{ fontSize: 12, margin: "8px 0", paddingLeft: 18 }}>
                    {activeSchema.fields.map((f, i) => <li key={i}><code>{f}</code></li>)}
                  </ul>
                  <pre style={{ margin: 0, background: "#0b1220", color: "#e2e8f0", borderRadius: 8, padding: 10, fontSize: 12, overflowX: "auto" }}>{activeSchema.example}</pre>
                </div>
              )}
            </div>
          )}

          {tab === "warroom" && (
            <div style={{ display: "grid", gap: 10 }}>
              <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                <button className="btn btn-sm btn-primary" onClick={() => api.warRoomCreate("SEV-1 Team Drill").then((r) => { setRoom(r); setMsg(`Created War Room ${r.code}`); })}>
                  + Create War Room
                </button>
                <input className="input" placeholder="Room code (6 hex)" value={roomCodeInput} onChange={(e) => setRoomCodeInput(e.target.value)} />
                <button className="btn btn-sm" onClick={() => api.warRoomGet(roomCodeInput).then(setRoom).catch((e) => setMsg(e.message))}>Join Room</button>
              </div>
              {room && (
                <div style={{ background: "var(--surface-raised, var(--bg))", border: "1px solid var(--border)", borderRadius: 10, padding: 12 }}>
                  <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 8 }}>
                    <div>
                      <strong>{room.title}</strong> · Code: <code>{room.code}</code> · Seed: <code>{room.seed}</code>
                    </div>
                    <button className="btn btn-sm" onClick={() => { navigator.clipboard?.writeText(`${room.code} (seed: ${room.seed})`); setMsg("Copied room code & seed."); }}>Copy Code</button>
                  </div>
                  <div style={{ display: "flex", gap: 6, flexWrap: "wrap", marginBottom: 10 }}>
                    <input className="input" placeholder="Your handle" value={handle} onChange={(e) => setHandle(e.target.value)} />
                    <input className="input" type="number" style={{ width: 90 }} value={scoreIn} onChange={(e) => setScoreIn(Number(e.target.value))} placeholder="Score %" />
                    <input className="input" type="number" style={{ width: 90 }} value={mttrIn} onChange={(e) => setMttrIn(Number(e.target.value))} placeholder="MTTR (s)" />
                    <button className="btn btn-sm btn-primary" onClick={() => api.warRoomSubmit(room.code, handle || "sre-guest", scoreIn, mttrIn).then(setRoom)}>Submit Score</button>
                  </div>
                  {room.leaderboard.length === 0 ? (
                    <div style={{ fontSize: 12, color: "var(--text-muted)" }}>No submissions yet — submit your score &amp; MTTR to populate the leaderboard.</div>
                  ) : (
                    <table style={{ width: "100%", fontSize: 12.5 }}>
                      <thead><tr><th>#</th><th>Handle</th><th>Score</th><th>MTTR</th><th>Time</th></tr></thead>
                      <tbody>
                        {room.leaderboard.map((e, i) => (
                          <tr key={i}><td>{i + 1}</td><td><strong>{e.handle}</strong></td><td>{e.scorePct}%</td><td>{e.mttrSec}s</td><td>{e.submittedAt}</td></tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              )}
            </div>
          )}

          {tab === "packs" && (
            <div style={{ display: "grid", gap: 8 }}>
              <div style={{ fontSize: 12.5, color: "var(--text-muted)" }}>
                Paste a custom bank pack JSON (`{`{ "exam": { "id": "...", "domainWeights": {...}, "questions": [...] } }`}`) to validate schema invariants before loading via <code>KF_EXTRA_BANKS</code>.
              </div>
              <textarea
                className="input"
                style={{ width: "100%", minHeight: 160, fontFamily: "monospace", fontSize: 12 }}
                placeholder='{"exam":{"id":"my-pack","domainWeights":{"Ops":100},"questions":[{"id":"q1","title":"Demo"}]}}'
                value={packJson}
                onChange={(e) => setPackJson(e.target.value)}
              />
              <div>
                <button
                  className="btn btn-sm btn-primary"
                  onClick={() => {
                    try {
                      api.importBankPack(JSON.parse(packJson))
                        .then((r) => setMsg(`Validated ${r.bankId} (${r.questions} questions): ${r.message}`))
                        .catch((e) => setMsg(e.message));
                    } catch {
                      setMsg("Invalid JSON syntax.");
                    }
                  }}
                >
                  Validate Bank Pack
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
