import { useState } from "react";

export interface UISettings {
  showHints: boolean;
  showSolution: boolean;
  showVerify: boolean;
  showDocs: boolean;
  showReset: boolean;
  showInspector: boolean;
  showChips: boolean;
  autoRecheckAfterReset: boolean;
  compactCards: boolean;
  terminalFontSize: number;
  theme: "dark" | "light";
}

export const DEFAULT_SETTINGS: UISettings = {
  showHints: true,
  showSolution: true,
  showVerify: true,
  showDocs: true,
  showReset: true,
  showInspector: true,
  showChips: true,
  autoRecheckAfterReset: false,
  compactCards: false,
  terminalFontSize: 13,
  theme: "dark",
};

const SETTINGS_KEY = "kf.ui.settings.v1";

export function loadUISettings(): UISettings {
  try {
    const raw = localStorage.getItem(SETTINGS_KEY);
    if (!raw) return DEFAULT_SETTINGS;
    return { ...DEFAULT_SETTINGS, ...JSON.parse(raw) };
  } catch {
    return DEFAULT_SETTINGS;
  }
}

export function saveUISettings(s: UISettings) {
  try {
    localStorage.setItem(SETTINGS_KEY, JSON.stringify(s));
  } catch {
    // ignore storage errors
  }
  document.documentElement.dataset.theme = s.theme;
  document.documentElement.style.setProperty("--kf-term-font", `${s.terminalFontSize}px`);
  window.dispatchEvent(new Event("kf-settings-changed"));
}

interface PaletteProps {
  open: boolean;
  onClose: () => void;
  actions: { label: string; hint?: string; onRun: () => void }[];
}

export function CommandPaletteModal({ open, onClose, actions }: PaletteProps) {
  const [query, setQuery] = useState("");
  if (!open) return null;
  const q = query.trim().toLowerCase();
  const filtered = actions.filter((a) => !q || a.label.toLowerCase().includes(q) || (a.hint || "").toLowerCase().includes(q));

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" style={{ width: "min(560px, 92vw)" }} onClick={(e) => e.stopPropagation()}>
        <input
          autoFocus
          className="input"
          style={{ width: "100%", marginBottom: 10 }}
          placeholder="Type a command or action..."
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Escape") onClose();
            if (e.key === "Enter" && filtered[0]) {
              filtered[0].onRun();
              onClose();
            }
          }}
        />
        <div style={{ maxHeight: 320, overflow: "auto", display: "grid", gap: 4 }}>
          {filtered.map((a, i) => (
            <button
              key={i}
              className="btn"
              style={{ justifyContent: "space-between", textAlign: "left" }}
              onClick={() => {
                a.onRun();
                onClose();
              }}
            >
              <span>{a.label}</span>
              {a.hint && <span style={{ opacity: 0.6, fontSize: 11 }}>{a.hint}</span>}
            </button>
          ))}
          {filtered.length === 0 && <div style={{ opacity: 0.6, padding: 12, textAlign: "center" }}>No matching commands.</div>}
        </div>
      </div>
    </div>
  );
}

interface SettingsProps {
  open: boolean;
  onClose: () => void;
  settings: UISettings;
  onChange: (next: UISettings) => void;
}

export function SettingsModal({ open, onClose, settings, onChange }: SettingsProps) {
  const [msg, setMsg] = useState("");
  if (!open) return null;

  const set = <K extends keyof UISettings>(key: K, val: UISettings[K]) => {
    const next = { ...settings, [key]: val };
    onChange(next);
    saveUISettings(next);
  };

  const applyPreset = (preset: "guided" | "strict") => {
    const next: UISettings =
      preset === "guided"
        ? { ...settings, showHints: true, showSolution: true, showVerify: true, showDocs: true, showReset: true, showInspector: true, showChips: true }
        : { ...settings, showHints: false, showSolution: false, showVerify: false, showDocs: true, showReset: false, showInspector: false, showChips: false };
    onChange(next);
    saveUISettings(next);
    setMsg(preset === "guided" ? "Applied Guided Practice preset." : "Applied Strict Exam preset.");
  };

  const exportNotes = () => {
    const dump: Record<string, string | null> = {};
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (k && (k.includes("note") || k.includes("bookmark") || k.includes("flag") || k.startsWith("kf.customLabs"))) {
        dump[k] = localStorage.getItem(k);
      }
    }
    const blob = new Blob([JSON.stringify(dump, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "kube-forge-notes-bookmarks.json";
    a.click();
    URL.revokeObjectURL(url);
  };

  const importNotes = (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0];
    if (!f) return;
    f.text().then((txt) => {
      try {
        const obj = JSON.parse(txt) as Record<string, string>;
        Object.entries(obj).forEach(([k, v]) => {
          if (typeof v === "string") localStorage.setItem(k, v);
        });
        setMsg("Imported notes & bookmarks.");
      } catch {
        setMsg("Invalid JSON backup file.");
      }
    });
  };

  const toggles: { key: keyof UISettings; label: string }[] = [
    { key: "showHints", label: "Show 3-tier Hints" },
    { key: "showSolution", label: "Show Solutions" },
    { key: "showVerify", label: "Show Run & Verify" },
    { key: "showDocs", label: "Show Docs Links" },
    { key: "showReset", label: "Show Reset Buttons" },
    { key: "showInspector", label: "Show File Inspector Buttons" },
    { key: "showChips", label: "Show Quick Chips" },
    { key: "autoRecheckAfterReset", label: "Auto re-check after reset" },
    { key: "compactCards", label: "Compact cards" },
  ];

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" style={{ width: "min(560px, 94vw)", maxHeight: "88vh", overflow: "auto" }} onClick={(e) => e.stopPropagation()}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12 }}>
          <h3 style={{ margin: 0 }}>Settings</h3>
          <button className="btn btn-sm" onClick={onClose}>Close</button>
        </div>

        <div style={{ display: "flex", gap: 8, marginBottom: 12, flexWrap: "wrap" }}>
          <button className="btn btn-sm btn-primary" onClick={() => applyPreset("guided")}>Guided Practice</button>
          <button className="btn btn-sm" onClick={() => applyPreset("strict")}>Strict Exam</button>
          <button className="btn btn-sm" onClick={() => set("theme", settings.theme === "dark" ? "light" : "dark")}>
            Theme: {settings.theme === "dark" ? "Dark" : "Light"}
          </button>
          <button
            className="btn btn-sm"
            onClick={() => {
              window.dispatchEvent(new Event("kf-check-updates"));
              setMsg("Checking for updates...");
            }}
          >
            Check for Updates
          </button>
        </div>

        {msg && <div style={{ color: "#38bdf8", fontSize: 12.5, marginBottom: 8 }}>{msg}</div>}

        <div style={{ display: "grid", gap: 8, marginBottom: 14 }}>
          {toggles.map((t) => (
            <label key={String(t.key)} style={{ display: "flex", justifyContent: "space-between", alignItems: "center", fontSize: 13 }}>
              <span>{t.label}</span>
              <input
                type="checkbox"
                checked={Boolean(settings[t.key])}
                onChange={(e) => set(t.key, e.target.checked as UISettings[typeof t.key])}
              />
            </label>
          ))}
        </div>

        <label style={{ display: "block", fontSize: 13, marginBottom: 14 }}>
          Terminal Font Size: <strong>{settings.terminalFontSize}px</strong>
          <input
            type="range"
            min={11}
            max={20}
            value={settings.terminalFontSize}
            onChange={(e) => set("terminalFontSize", Number(e.target.value))}
            style={{ width: "100%", marginTop: 6 }}
          />
        </label>

        <div style={{ display: "flex", gap: 8 }}>
          <button className="btn btn-sm" onClick={exportNotes}>Export Notes &amp; Bookmarks</button>
          <label className="btn btn-sm" style={{ cursor: "pointer" }}>
            Import Notes JSON
            <input type="file" accept=".json" hidden onChange={importNotes} />
          </label>
        </div>
      </div>
    </div>
  );
}
