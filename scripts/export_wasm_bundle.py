#!/usr/bin/env python3
"""Export all kube-forge question banks into a single JSON bundle for the pure-browser WASM build."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BANKS_DIR = ROOT / "banks"
OUT_PATH = ROOT / "web" / "public" / "wasm" / "banks.json"


def main() -> int:
    banks = []
    total_q = 0
    for bdir in sorted(p for p in BANKS_DIR.iterdir() if p.is_dir() and (p / "exam.json").exists()):
        exam = json.loads((bdir / "exam.json").read_text())
        tips_path = bdir / "tips.md"
        tips = tips_path.read_text() if tips_path.exists() else ""

        q_assets = {}
        for q in exam.get("questions", []):
            total_q += 1
            qid = q["id"]
            rdir = bdir / "runtime" / qid
            pdir = bdir / "private" / qid
            entry = {}

            qmd = rdir / "question.md"
            if not qmd.exists():
                qmd = pdir / "question.md"
            if qmd.exists():
                entry["question"] = qmd.read_text()

            setup = rdir / "setup.sh"
            if setup.exists():
                entry["setup"] = setup.read_text()

            hints = pdir / "hints.md"
            if hints.exists():
                entry["hints"] = hints.read_text()

            sol = pdir / "solution.md"
            if sol.exists():
                entry["solution"] = sol.read_text()

            checks = pdir / "checks.json"
            if checks.exists():
                entry["checks"] = json.loads(checks.read_text())

            scripts = {}
            for c in entry.get("checks", []):
                if c.get("kind") == "script" and c.get("script"):
                    sp = pdir / c["script"]
                    if sp.exists():
                        scripts[c["script"]] = sp.read_text()
            if scripts:
                entry["scripts"] = scripts

            q_assets[qid] = entry

        banks.append({
            "exam": exam,
            "tips": tips,
            "assets": q_assets,
        })

    OUT_PATH.parent.mkdir(parents=True, exist_ok=True)
    OUT_PATH.write_text(json.dumps({"banks": banks}, separators=(",", ":")))
    size_kb = OUT_PATH.stat().st_size / 1024.0
    print(f"Exported {len(banks)} banks ({total_q} questions) -> {OUT_PATH} ({size_kb:.1f} KiB)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
