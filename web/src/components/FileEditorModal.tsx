import { useEffect, useState } from "react";
import { api, type FileDiff } from "../api";

interface Props {
  open: boolean;
  path: string;
  allFiles?: string[];
  onSelectPath?: (p: string) => void;
  onClose: () => void;
  onSaved?: (count: number) => void;
  onRecheck?: () => void;
}

export function FileEditorModal({ open, path, allFiles = [], onSelectPath, onClose, onSaved, onRecheck }: Props) {
  const [tab, setTab] = useState<"view" | "edit" | "diff">("view");
  const [content, setContent] = useState("");
  const [draft, setDraft] = useState("");
  const [diff, setDiff] = useState<FileDiff | null>(null);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [showAllFiles, setShowAllFiles] = useState(false);
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");

  useEffect(() => {
    if (!open || !path) return;
    let alive = true;
    setLoading(true);
    setErr("");
    setMsg("");
    Promise.all([
      api.systemFile(path),
      api.systemFileDiff(path).catch(() => null),
    ])
      .then(([file, d]) => {
        if (!alive) return;
        setContent(file.content);
        setDraft(file.content);
        setDiff(d);
      })
      .catch((e: unknown) => {
        if (!alive) return;
        setErr(e instanceof Error ? e.message : String(e));
      })
      .finally(() => {
        if (alive) setLoading(false);
      });
    return () => {
      alive = false;
    };
  }, [open, path]);

  if (!open) return null;
  const dirty = draft !== content;

  const save = async (recheck: boolean) => {
    setSaving(true);
    setErr("");
    setMsg("");
    try {
      const res = await api.systemFileSave(path, draft);
      setContent(draft);
      setDiff(res.diff);
      setMsg(`Saved (${res.count} changed file${res.count === 1 ? "" : "s"}).`);
      onSaved?.(res.count);
      if (recheck && onRecheck) {
        onRecheck();
      }
    } catch (e: unknown) {
      setErr(e instanceof Error ? e.message : String(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" style={{ width: "min(960px, 94vw)", maxHeight: "88vh", display: "flex", flexDirection: "column" }} onClick={(e) => e.stopPropagation()}>
        <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 12, marginBottom: 10 }}>
          <div>
            <h3 style={{ margin: 0, display: "flex", alignItems: "center", gap: 8 }}>
              File Inspector
              {dirty && <span className="pill pill-warn">unsaved</span>}
              {diff?.hasChange && <span className="pill pill-blue">+{diff.added} / -{diff.removed}</span>}
            </h3>
            <div style={{ fontSize: 12, opacity: 0.75, fontFamily: "monospace" }}>{path}</div>
          </div>
          <button className="btn btn-sm" onClick={onClose}>Close</button>
        </div>

        <div style={{ display: "flex", gap: 6, marginBottom: 10 }}>
          {(["view", "edit", "diff"] as const).map((t) => (
            <button key={t} className={`btn btn-sm ${tab === t ? "btn-primary" : ""}`} onClick={() => setTab(t)}>
              {t === "view" ? "View" : t === "edit" ? "Edit" : "Diff vs Initial"}
            </button>
          ))}
        </div>

        {allFiles.length > 1 && onSelectPath && (() => {
          const canonicalKey = (fp: string) => {
            const idx = fp.indexOf("/course/");
            return idx >= 0 ? `/opt/course/${fp.slice(idx + 8)}` : fp;
          };
          const dedupedFiles: string[] = [];
          const seenKeys = new Set<string>();
          for (const fp of allFiles) {
            const k = canonicalKey(fp);
            if (!seenKeys.has(k)) {
              seenKeys.add(k);
              dedupedFiles.push(k.startsWith("/opt/course/") ? k : fp);
            }
          }
          const activeKey = canonicalKey(path);
          const parentDir = (fp: string) => {
            const idx = fp.lastIndexOf("/");
            return idx > 0 ? fp.slice(0, idx) : "";
          };
          const activeDir = parentDir(activeKey);
          const siblingFiles = activeDir
            ? dedupedFiles.filter((fp) => parentDir(fp) === activeDir)
            : dedupedFiles;
          const canToggle = siblingFiles.length > 0 && siblingFiles.length < dedupedFiles.length;
          const shownFiles = showAllFiles || !canToggle ? dedupedFiles : siblingFiles;
          const baseCounts = new Map<string, number>();
          for (const fp of shownFiles) {
            const b = fp.split("/").pop() || fp;
            baseCounts.set(b, (baseCounts.get(b) || 0) + 1);
          }
          const formatLabel = (fp: string) => {
            const parts = fp.split("/");
            const base = parts.pop() || fp;
            if ((baseCounts.get(base) || 0) > 1 && parts.length > 0) {
              return `${parts[parts.length - 1]}/${base}`;
            }
            return base;
          };
          return (
            <div style={{ display: "flex", gap: 6, flexWrap: "wrap", alignItems: "center", marginBottom: 10 }}>
              {shownFiles.map((fp) => {
                const active = canonicalKey(fp) === activeKey;
                return (
                  <button
                    key={fp}
                    className={`btn btn-sm ${active ? "btn-primary" : ""}`}
                    style={{ fontFamily: "monospace", fontSize: 11.5 }}
                    title={fp}
                    onClick={() => onSelectPath(fp)}
                  >
                    {formatLabel(fp)}
                  </button>
                );
              })}
              {canToggle && (
                <button
                  className="btn btn-ghost btn-sm"
                  style={{ fontSize: 11.5 }}
                  onClick={() => setShowAllFiles((v) => !v)}
                >
                  {showAllFiles ? `This lab (${siblingFiles.length})` : `All files (${dedupedFiles.length})`}
                </button>
              )}
            </div>
          );
        })()}

        {err && <div style={{ color: "#f87171", marginBottom: 8, fontSize: 13 }}>{err}</div>}
        {msg && <div style={{ color: "#34d399", marginBottom: 8, fontSize: 13 }}>{msg}</div>}

        <div style={{ flex: 1, overflow: "auto", background: "#0b1220", border: "1px solid #1e293b", borderRadius: 8, padding: 12 }}>
          {loading ? (
            <div style={{ opacity: 0.7 }}>Loading file...</div>
          ) : tab === "view" ? (
            <pre style={{ margin: 0, fontSize: 12.5, lineHeight: 1.5, color: "#e2e8f0", whiteSpace: "pre-wrap" }}>{content || "(empty file)"}</pre>
          ) : tab === "edit" ? (
            <textarea
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              spellCheck={false}
              style={{
                width: "100%",
                minHeight: 360,
                background: "transparent",
                border: "none",
                color: "#e2e8f0",
                fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace",
                fontSize: 12.5,
                lineHeight: 1.5,
                outline: "none",
                resize: "vertical",
              }}
            />
          ) : diff?.unified ? (
            <pre style={{ margin: 0, fontSize: 12, lineHeight: 1.5, fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace" }}>
              {diff.unified.split("\n").map((line, i) => {
                let color = "#cbd5e1";
                let bg = "transparent";
                if (line.startsWith("@@")) {
                  color = "#60a5fa";
                  bg = "rgba(59,130,246,0.12)";
                } else if (line.startsWith("+") && !line.startsWith("+++")) {
                  color = "#4ade80";
                  bg = "rgba(34,197,94,0.12)";
                } else if (line.startsWith("-") && !line.startsWith("---")) {
                  color = "#f87171";
                  bg = "rgba(239,68,68,0.12)";
                }
                return (
                  <div key={i} style={{ color, background: bg, padding: "0 6px" }}>
                    {line || " "}
                  </div>
                );
              })}
            </pre>
          ) : (
            <div style={{ opacity: 0.7 }}>No differences from initial staged baseline.</div>
          )}
        </div>

        <div style={{ display: "flex", justifyContent: "flex-end", gap: 8, marginTop: 10 }}>
          {tab === "edit" && (
            <>
              <button className="btn btn-sm" disabled={saving || !dirty} onClick={() => setDraft(content)}>Revert</button>
              <button className="btn btn-sm" disabled={saving} onClick={() => save(false)}>
                {saving ? "Saving..." : "Save"}
              </button>
              {onRecheck && (
                <button className="btn btn-sm btn-primary" disabled={saving} onClick={() => save(true)}>
                  Save &amp; Re-check
                </button>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  );
}
