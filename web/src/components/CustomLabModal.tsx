import { useState } from "react";

export interface CustomLab {
  id: string;
  title: string;
  domain: string;
  namespace: string;
  prompt: string;
  manifest?: string;
  verifyPattern?: string;
  hint: string;
  solution: string;
  solvedCount?: number;
  lastPracticedAt?: string;
  createdAt: string;
}

const STORAGE_KEY = "kf.customLabs.v1";

export function loadCustomLabs(): CustomLab[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

function saveCustomLabs(list: CustomLab[]) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(list));
  } catch {
    // ignore quota errors
  }
}

interface Props {
  open: boolean;
  onClose: () => void;
}

export function CustomLabModal({ open, onClose }: Props) {
  const [labs, setLabs] = useState<CustomLab[]>(loadCustomLabs);
  const [title, setTitle] = useState("");
  const [domain, setDomain] = useState("Troubleshooting");
  const [namespace, setNamespace] = useState("custom-lab");
  const [prompt, setPrompt] = useState("");
  const [manifest, setManifest] = useState("");
  const [verifyPattern, setVerifyPattern] = useState("");
  const [hint, setHint] = useState("");
  const [solution, setSolution] = useState("");
  const [msg, setMsg] = useState("");

  // Interactive Runner state
  const [activeLab, setActiveLab] = useState<CustomLab | null>(null);
  const [draft, setDraft] = useState("");
  const [showHint, setShowHint] = useState(false);
  const [showSol, setShowSol] = useState(false);
  const [checkResult, setCheckResult] = useState<{ passed: boolean; detail: string } | null>(null);

  if (!open) return null;

  const updateLab = (next: CustomLab) => {
    const updated = labs.map((l) => (l.id === next.id ? next : l));
    setLabs(updated);
    saveCustomLabs(updated);
    setActiveLab(next);
  };

  const launchLab = (l: CustomLab) => {
    setActiveLab(l);
    setDraft(l.manifest || "");
    setShowHint(false);
    setShowSol(false);
    setCheckResult(null);
    setMsg("");
  };

  const checkActiveLab = () => {
    if (!activeLab) return;
    const pat = (activeLab.verifyPattern || "").trim();
    let passed = draft.trim().length > 0;
    let detail = passed ? "Draft completed — marked verified." : "Draft is empty — edit the manifest or answer first.";
    if (pat) {
      try {
        passed = new RegExp(pat, "m").test(draft);
        detail = passed
          ? `Matched verification pattern: /${pat}/`
          : `Did not match verification pattern: /${pat}/`;
      } catch {
        passed = draft.includes(pat);
        detail = passed ? `Found expected text: "${pat}"` : `Missing expected text: "${pat}"`;
      }
    }
    setCheckResult({ passed, detail });
    if (passed) {
      updateLab({
        ...activeLab,
        solvedCount: (activeLab.solvedCount || 0) + 1,
        lastPracticedAt: new Date().toISOString(),
      });
    }
  };

  const addLab = () => {
    if (!title.trim() || !prompt.trim()) {
      setMsg("Title and prompt are required.");
      return;
    }
    const next: CustomLab = {
      id: "cl-" + Date.now().toString(36),
      title: title.trim(),
      domain: domain.trim() || "Custom",
      namespace: namespace.trim() || "default",
      prompt: prompt.trim(),
      manifest: manifest.trim(),
      verifyPattern: verifyPattern.trim(),
      hint: hint.trim(),
      solution: solution.trim(),
      solvedCount: 0,
      createdAt: new Date().toISOString(),
    };
    const updated = [next, ...labs];
    setLabs(updated);
    saveCustomLabs(updated);
    setTitle("");
    setPrompt("");
    setManifest("");
    setVerifyPattern("");
    setHint("");
    setSolution("");
    setMsg("Saved custom lab locally — click Launch Lab to run it.");
  };

  const removeLab = (id: string) => {
    const updated = labs.filter((l) => l.id !== id);
    setLabs(updated);
    saveCustomLabs(updated);
    if (activeLab?.id === id) setActiveLab(null);
  };

  const exportLabs = () => {
    const blob = new Blob([JSON.stringify(labs, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "my-labs.kubeforge-lab.json";
    a.click();
    URL.revokeObjectURL(url);
  };

  const importLabs = (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0];
    if (!f) return;
    f.text().then((txt) => {
      try {
        const parsed = JSON.parse(txt);
        const arr: CustomLab[] = Array.isArray(parsed) ? parsed : [parsed];
        const merged = [...arr.filter((x) => x && x.title), ...labs];
        setLabs(merged);
        saveCustomLabs(merged);
        setMsg(`Imported ${arr.length} custom lab(s).`);
      } catch {
        setMsg("Invalid .kubeforge-lab.json file.");
      }
    });
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" style={{ width: "min(820px, 95vw)", maxHeight: "90vh", overflow: "auto" }} onClick={(e) => e.stopPropagation()}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 8, flexWrap: "wrap", marginBottom: 12 }}>
          <h3 style={{ margin: 0 }}>
            {activeLab ? `Custom Lab Runner — ${activeLab.title}` : "Custom Lab Builder"}
          </h3>
          <div style={{ display: "flex", gap: 6 }}>
            {activeLab ? (
              <button className="btn btn-sm" onClick={() => setActiveLab(null)}>← Back to Builder</button>
            ) : (
              <>
                <button className="btn btn-sm" onClick={exportLabs}>Export JSON</button>
                <label className="btn btn-sm" style={{ cursor: "pointer" }}>
                  Import JSON
                  <input type="file" accept=".json" hidden onChange={importLabs} />
                </label>
              </>
            )}
            <button className="btn btn-sm" onClick={onClose}>Close</button>
          </div>
        </div>

        {activeLab ? (
          <div style={{ display: "grid", gap: 10 }}>
            <div style={{ display: "flex", gap: 6, flexWrap: "wrap", fontSize: 12 }}>
              <span className="pill pill-blue">{activeLab.domain}</span>
              <span className="pill">ns: {activeLab.namespace}</span>
              {(activeLab.solvedCount || 0) > 0 && <span className="pill pill-green">Solved ×{activeLab.solvedCount}</span>}
              {activeLab.verifyPattern && <span className="pill pill-warn">Check: /{activeLab.verifyPattern}/</span>}
            </div>

            <div style={{ background: "var(--surface-raised, var(--bg))", border: "1px solid var(--border)", borderRadius: 8, padding: 12, fontSize: 13.5, whiteSpace: "pre-wrap" }}>
              {activeLab.prompt}
            </div>

            <div>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 5 }}>
                <strong style={{ fontSize: 12.5 }}>Working Manifest / Remediation Scratchpad</strong>
                <div style={{ display: "flex", gap: 6 }}>
                  <button className="btn btn-sm" onClick={() => setDraft(activeLab.manifest || "")}>Reset Draft</button>
                  <button className="btn btn-sm" onClick={() => { navigator.clipboard?.writeText(draft); setMsg("Copied draft."); }}>Copy</button>
                </div>
              </div>
              <textarea
                value={draft}
                onChange={(e) => setDraft(e.target.value)}
                spellCheck={false}
                placeholder="Paste or edit your fixed YAML / command solution here..."
                style={{
                  width: "100%",
                  minHeight: 200,
                  background: "#0b1220",
                  color: "#e2e8f0",
                  border: "1px solid #1e293b",
                  borderRadius: 8,
                  padding: 10,
                  fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace",
                  fontSize: 12.5,
                }}
              />
            </div>

            {checkResult && (
              <div style={{ padding: "8px 12px", borderRadius: 8, border: `1px solid ${checkResult.passed ? "#10b981" : "#ef4444"}`, color: checkResult.passed ? "#10b981" : "#ef4444", fontSize: 13 }}>
                <strong>{checkResult.passed ? "PASSED" : "FAILED"}:</strong> {checkResult.detail}
              </div>
            )}

            <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
              <button className="btn btn-sm btn-primary" onClick={checkActiveLab}>Check Lab</button>
              <button
                className="btn btn-sm"
                onClick={() => updateLab({ ...activeLab, solvedCount: (activeLab.solvedCount || 0) + 1, lastPracticedAt: new Date().toISOString() })}
              >
                Mark Solved
              </button>
              {activeLab.hint && (
                <button className="btn btn-sm" onClick={() => setShowHint((v) => !v)}>
                  {showHint ? "Hide Hint" : "Show Hint"}
                </button>
              )}
              {activeLab.solution && (
                <button className="btn btn-sm" onClick={() => setShowSol((v) => !v)}>
                  {showSol ? "Hide Solution" : "Show Solution"}
                </button>
              )}
            </div>

            {showHint && activeLab.hint && (
              <div style={{ background: "var(--surface-raised, var(--bg))", border: "1px solid #f59e0b", borderRadius: 8, padding: 10, fontSize: 12.5, whiteSpace: "pre-wrap" }}>
                <strong>Hint:</strong> {activeLab.hint}
              </div>
            )}
            {showSol && activeLab.solution && (
              <div style={{ background: "#0b1220", color: "#e2e8f0", border: "1px solid #38bdf8", borderRadius: 8, padding: 10, fontSize: 12.5, fontFamily: "monospace", whiteSpace: "pre-wrap" }}>
                {activeLab.solution}
              </div>
            )}
          </div>
        ) : (
          <>
            {msg && <div style={{ color: "#38bdf8", fontSize: 12.5, marginBottom: 8 }}>{msg}</div>}

            <div style={{ display: "grid", gridTemplateColumns: "2fr 1fr 1fr", gap: 8, marginBottom: 8 }}>
              <input className="input" placeholder="Lab title *" value={title} onChange={(e) => setTitle(e.target.value)} />
              <input className="input" placeholder="Domain" value={domain} onChange={(e) => setDomain(e.target.value)} />
              <input className="input" placeholder="Namespace" value={namespace} onChange={(e) => setNamespace(e.target.value)} />
            </div>
            <textarea className="input" style={{ width: "100%", minHeight: 74, marginBottom: 8 }} placeholder="Incident ticket prompt & acceptance criteria *" value={prompt} onChange={(e) => setPrompt(e.target.value)} />
            <div style={{ display: "grid", gridTemplateColumns: "2fr 1fr", gap: 8, marginBottom: 8 }}>
              <textarea className="input" style={{ minHeight: 68, fontFamily: "monospace", fontSize: 12 }} placeholder="Staged YAML / broken manifest (optional)" value={manifest} onChange={(e) => setManifest(e.target.value)} />
              <input className="input" placeholder="Verify regex / text (e.g. replicas:\s*3)" value={verifyPattern} onChange={(e) => setVerifyPattern(e.target.value)} />
            </div>
            <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 8, marginBottom: 10 }}>
              <textarea className="input" style={{ minHeight: 54 }} placeholder="Hint (optional)" value={hint} onChange={(e) => setHint(e.target.value)} />
              <textarea className="input" style={{ minHeight: 54 }} placeholder="Solution / fix steps (optional)" value={solution} onChange={(e) => setSolution(e.target.value)} />
            </div>
            <button className="btn btn-primary btn-sm" onClick={addLab}>+ Save Custom Lab</button>

            <hr style={{ borderColor: "var(--border)", margin: "14px 0" }} />
            <h4 style={{ margin: "0 0 8px" }}>Saved Custom Labs ({labs.length})</h4>
            {labs.length === 0 ? (
              <div style={{ color: "var(--text-muted)", fontSize: 13 }}>No custom labs yet. Create one above or import a `.kubeforge-lab.json` pack.</div>
            ) : (
              <div style={{ display: "grid", gap: 8 }}>
                {labs.map((l) => (
                  <div key={l.id} style={{ background: "var(--surface-raised, var(--bg))", color: "var(--text)", border: "1px solid var(--border)", borderRadius: 8, padding: 10, display: "flex", justifyContent: "space-between", gap: 10, flexWrap: "wrap" }}>
                    <div>
                      <div style={{ fontWeight: 600 }}>
                        {l.title} {(l.solvedCount || 0) > 0 && <span className="pill pill-green" style={{ marginLeft: 6, fontSize: 10 }}>Solved ×{l.solvedCount}</span>}
                      </div>
                      <div style={{ fontSize: 12, color: "var(--text-muted)" }}>{l.domain} · ns: {l.namespace}</div>
                    </div>
                    <div style={{ display: "flex", gap: 6, alignItems: "center" }}>
                      <button className="btn btn-sm btn-primary" onClick={() => launchLab(l)}>Launch Lab</button>
                      <button className="btn btn-sm" onClick={() => { navigator.clipboard?.writeText(JSON.stringify(l, null, 2)); setMsg("Copied lab JSON."); }}>Copy</button>
                      <button className="btn btn-sm" onClick={() => removeLab(l.id)}>Delete</button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
}
