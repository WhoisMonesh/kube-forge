import { useState } from "react";

export interface CustomLab {
  id: string;
  title: string;
  domain: string;
  namespace: string;
  prompt: string;
  hint: string;
  solution: string;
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
  const [hint, setHint] = useState("");
  const [solution, setSolution] = useState("");
  const [msg, setMsg] = useState("");

  if (!open) return null;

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
      hint: hint.trim(),
      solution: solution.trim(),
      createdAt: new Date().toISOString(),
    };
    const updated = [next, ...labs];
    setLabs(updated);
    saveCustomLabs(updated);
    setTitle("");
    setPrompt("");
    setHint("");
    setSolution("");
    setMsg("Saved custom lab locally.");
  };

  const removeLab = (id: string) => {
    const updated = labs.filter((l) => l.id !== id);
    setLabs(updated);
    saveCustomLabs(updated);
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
      <div className="modal" style={{ width: "min(760px, 94vw)", maxHeight: "88vh", overflow: "auto" }} onClick={(e) => e.stopPropagation()}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12 }}>
          <h3 style={{ margin: 0 }}>Custom Lab Builder</h3>
          <div style={{ display: "flex", gap: 6 }}>
            <button className="btn btn-sm" onClick={exportLabs}>Export JSON</button>
            <label className="btn btn-sm" style={{ cursor: "pointer" }}>
              Import JSON
              <input type="file" accept=".json" hidden onChange={importLabs} />
            </label>
            <button className="btn btn-sm" onClick={onClose}>Close</button>
          </div>
        </div>
        {msg && <div style={{ color: "#38bdf8", fontSize: 12.5, marginBottom: 8 }}>{msg}</div>}

        <div style={{ display: "grid", gridTemplateColumns: "2fr 1fr 1fr", gap: 8, marginBottom: 8 }}>
          <input className="input" placeholder="Lab title" value={title} onChange={(e) => setTitle(e.target.value)} />
          <input className="input" placeholder="Domain" value={domain} onChange={(e) => setDomain(e.target.value)} />
          <input className="input" placeholder="Namespace" value={namespace} onChange={(e) => setNamespace(e.target.value)} />
        </div>
        <textarea className="input" style={{ width: "100%", minHeight: 80, marginBottom: 8 }} placeholder="Incident ticket prompt & acceptance criteria..." value={prompt} onChange={(e) => setPrompt(e.target.value)} />
        <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 8, marginBottom: 10 }}>
          <textarea className="input" style={{ minHeight: 60 }} placeholder="Hint (optional)" value={hint} onChange={(e) => setHint(e.target.value)} />
          <textarea className="input" style={{ minHeight: 60 }} placeholder="Solution / fix steps (optional)" value={solution} onChange={(e) => setSolution(e.target.value)} />
        </div>
        <button className="btn btn-primary btn-sm" onClick={addLab}>+ Save Custom Lab</button>

        <hr style={{ borderColor: "#1e293b", margin: "14px 0" }} />
        <h4 style={{ margin: "0 0 8px" }}>Saved Custom Labs ({labs.length})</h4>
        {labs.length === 0 ? (
          <div style={{ opacity: 0.65, fontSize: 13 }}>No custom labs yet. Create one above or import a `.kubeforge-lab.json` pack.</div>
        ) : (
          <div style={{ display: "grid", gap: 8 }}>
            {labs.map((l) => (
              <div key={l.id} style={{ background: "var(--surface-raised, var(--bg))", color: "var(--text)", border: "1px solid var(--border)", borderRadius: 8, padding: 10, display: "flex", justifyContent: "space-between", gap: 10 }}>
                <div>
                  <div style={{ fontWeight: 600 }}>{l.title}</div>
                  <div style={{ fontSize: 12, opacity: 0.7 }}>{l.domain} · ns: {l.namespace}</div>
                </div>
                <div style={{ display: "flex", gap: 6, alignItems: "center" }}>
                  <button className="btn btn-sm" onClick={() => { navigator.clipboard?.writeText(JSON.stringify(l, null, 2)); setMsg("Copied lab JSON."); }}>Copy</button>
                  <button className="btn btn-sm" onClick={() => removeLab(l.id)}>Delete</button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
