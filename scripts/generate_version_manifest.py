#!/usr/bin/env python3
"""Generate web/public/version.json for pure-browser WASM OTA updates."""
import datetime
import hashlib
import json
import os
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
OUT_PATH = ROOT / "web" / "public" / "version.json"
REPO = os.environ.get("KF_UPDATE_REPO", "WhoisMonesh/kube-forge")
BRANCH = os.environ.get("KF_UPDATE_BRANCH", "dev")
CHANNEL = os.environ.get("KF_UPDATE_CHANNEL", "nightly" if BRANCH == "dev" else "stable")


def classify_commit(msg: str) -> str:
    l = msg.lower()
    for prefix, kind in [("fix", "fix"), ("feat", "feat"), ("perf", "perf"), ("docs", "docs"), ("test", "test")]:
        if l.startswith(prefix):
            return kind
    return "chore"


def asset_sha256(rel: str) -> str:
    path = ROOT / "web" / "public" / rel
    if not path.is_file():
        return ""
    h = hashlib.sha256()
    with path.open("rb") as fh:
        for chunk in iter(lambda: fh.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def main() -> int:
    version = "0.8.0"
    vfile = ROOT / "VERSION"
    if vfile.exists():
        raw = vfile.read_text().strip()
        if raw:
            version = raw

    commit = os.environ.get("GITHUB_SHA", "")[:7]
    if not commit:
        try:
            commit = subprocess.check_output(
                ["git", "-C", str(ROOT), "rev-parse", "--short=7", "HEAD"],
                text=True,
                stderr=subprocess.DEVNULL,
            ).strip()
        except Exception:
            commit = "dev"

    build_id = os.environ.get("GITHUB_SHA", "")[:8] or commit
    built_at = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")

    changelog = []
    try:
        raw_log = subprocess.check_output(
            ["git", "-C", str(ROOT), "log", "--no-merges", "-n", "10", "--pretty=%h%x1f%s%x1f%an%x1f%aI"],
            text=True,
            stderr=subprocess.DEVNULL,
        )
        for line in raw_log.splitlines():
            parts = line.split("\x1f")
            if len(parts) < 4:
                continue
            sha, title, author, date = parts[0], parts[1], parts[2], parts[3]
            changelog.append({
                "sha": sha,
                "title": title,
                "author": author,
                "date": date,
                "url": f"https://github.com/{REPO}/commit/{sha}",
                "kind": classify_commit(title),
            })
    except Exception:
        pass

    bank_count = 0
    question_count = 0
    banks_dir = ROOT / "banks"
    if banks_dir.is_dir():
        for bdir in sorted(p for p in banks_dir.iterdir() if p.is_dir() and (p / "exam.json").exists()):
            bank_count += 1
            try:
                exam = json.loads((bdir / "exam.json").read_text())
                question_count += len(exam.get("questions", []))
            except Exception:
                pass

    manifest = {
        "repo": REPO,
        "channel": CHANNEL,
        "branch": BRANCH,
        "version": version,
        "commit": commit,
        "buildId": build_id,
        "builtAt": built_at,
        "bankCount": bank_count,
        "questionCount": question_count,
        "assets": {
            "wasm": "wasm/kf-engine.wasm",
            "wasmSha256": asset_sha256("wasm/kf-engine.wasm"),
            "wasmExec": "wasm/wasm_exec.js",
            "wasmExecSha256": asset_sha256("wasm/wasm_exec.js"),
            "banks": "wasm/banks.json",
            "banksSha256": asset_sha256("wasm/banks.json"),
        },
        "changelog": changelog,
    }

    OUT_PATH.parent.mkdir(parents=True, exist_ok=True)
    OUT_PATH.write_text(json.dumps(manifest, indent=2) + "\n")
    print(f"Wrote OTA manifest {OUT_PATH}: v{version} ({commit}) buildId={build_id} ({len(changelog)} changes)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
