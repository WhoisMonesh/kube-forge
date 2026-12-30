#!/usr/bin/env python3
"""Live HTTP smoke check for kube-forge (starts kf-server on an ephemeral port, tests core & v0.7.1 routes)."""
import json
import os
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def req(base: str, method: str, path: str, body=None):
    data = json.dumps(body).encode() if body is not None else None
    headers = {"Content-Type": "application/json"} if data is not None else {}
    r = urllib.request.Request(base + path, data=data, headers=headers, method=method)
    with urllib.request.urlopen(r, timeout=10) as resp:
        raw = resp.read().decode("utf-8", "replace")
        return resp.status, (json.loads(raw) if raw.startswith(("{", "[")) else raw)


def main() -> int:
    bin_path = ROOT / "bin" / "kf-server"
    if not bin_path.is_file():
        print("ERROR: bin/kf-server missing — run ./kf build first", file=sys.stderr)
        return 1

    port = free_port()
    base = f"http://127.0.0.1:{port}"
    with tempfile.TemporaryDirectory(prefix="kf-smoke-") as td:
        lab_root = Path(td) / "course"
        lab_root.mkdir(parents=True, exist_ok=True)
        env = os.environ.copy()
        env.update({
            "KF_LISTEN": f"127.0.0.1:{port}",
            "KF_STATE_DIR": str(Path(td) / "state"),
            "KF_LAB_ROOT": str(lab_root),
            "KF_UPDATE_DISABLED": "1",
            "KF_BANKS_DIR": str(ROOT / "banks"),
        })
        proc = subprocess.Popen(
            [str(bin_path)],
            cwd=str(ROOT),
            env=env,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            text=True,
        )
        try:
            for _ in range(40):
                try:
                    st, txt = req(base, "GET", "/healthz")
                    if st == 200:
                        break
                except Exception:
                    time.sleep(0.15)
            else:
                out = proc.stdout.read() if proc.stdout else ""
                print(f"ERROR: kf-server failed to start:\n{out}", file=sys.stderr)
                return 1

            st, info = req(base, "GET", "/api/info")
            assert st == 200 and info.get("name") == "kube-forge", f"/api/info bad: {info}"

            st, banks = req(base, "GET", "/api/banks")
            assert st == 200 and len(banks.get("banks", [])) >= 6, f"/api/banks bad: {banks}"

            st, rm = req(base, "GET", "/api/roadmaps")
            assert st == 200 and len(rm.get("tracks", [])) == 5, f"/api/roadmaps bad: {rm}"

            st, srs = req(base, "GET", "/api/srs/due")
            assert st == 200 and "items" in srs, f"/api/srs/due bad: {srs}"

            st, topo = req(base, "GET", "/api/topology")
            assert st == 200 and len(topo.get("nodes", [])) >= 6, f"/api/topology bad: {topo}"

            st, start = req(base, "POST", "/api/session/start", {"bankId": "capstone-incidents", "mode": "training", "seed": "a1b2c3"})
            assert st == 200 and start.get("state") == "running", f"/api/session/start bad: {start}"

            first_q = start["questionIds"][0]
            st, ds = req(base, "GET", "/api/system/diff-summary")
            assert st == 200 and any(first_q in p for p in ds.get("all", [])), f"capstone local staging missing {first_q}: {ds}"

            st, mapped = req(base, "GET", f"/api/system/file?path={urllib.parse.quote('/opt/course/capstone/' + first_q + '/' + os.path.basename(next(p for p in ds['all'] if first_q in p)))}")
            assert st == 200 and len(mapped.get("content", "")) > 20, f"/opt/course local mapping bad: {mapped}"

            target_file = str(lab_root / "cap01" / "smoke.yaml")
            st, saved = req(base, "PUT", "/api/system/file", {"path": target_file, "content": "apiVersion: v1\nkind: ConfigMap\n"})
            assert st == 200 and saved.get("ok") is True, f"PUT /api/system/file bad: {saved}"

            st, diff = req(base, "GET", f"/api/system/file/diff?path={urllib.parse.quote(target_file)}")
            assert st == 200 and diff.get("hasChange") is True, f"/api/system/file/diff bad: {diff}"

            st, sumd = req(base, "GET", "/api/system/diff-summary")
            assert st == 200 and sumd.get("count", 0) >= 1, f"/api/system/diff-summary bad: {sumd}"

            st, inj = req(base, "POST", "/api/chaos/inject", {"fault": "dns-down"})
            assert st == 200 and "dns-down" in inj.get("activeFault", []), f"/api/chaos/inject bad: {inj}"

            st, pr = req(base, "POST", "/api/chaos/probe")
            assert st == 200 and pr.get("ok") is False and len(pr.get("hops", [])) >= 5, f"/api/chaos/probe bad: {pr}"

            st, storm = req(base, "POST", "/api/chaos/preset", {"preset": "storm"})
            assert st == 200 and len(storm.get("activeFault", [])) >= 3, f"/api/chaos/preset bad: {storm}"

            st, healed = req(base, "POST", "/api/chaos/heal", {"fault": "all"})
            assert st == 200 and len(healed.get("activeFault", [])) == 0, f"/api/chaos/heal bad: {healed}"

            st, pr2 = req(base, "POST", "/api/chaos/probe")
            assert st == 200 and pr2.get("ok") is True and pr2.get("httpCode") == 200, f"/api/chaos/probe healed bad: {pr2}"

            st, ctxs = req(base, "GET", "/api/clusters/contexts")
            assert st == 200 and len(ctxs.get("contexts", [])) >= 3, f"/api/clusters/contexts bad: {ctxs}"
            st, sec = req(base, "GET", "/api/security/events")
            assert st == 200 and sec.get("count", 0) >= 3, f"/api/security/events bad: {sec}"
            st, sp = req(base, "GET", "/api/sprints")
            assert st == 200 and len(sp.get("sprints", [])) == 5, f"/api/sprints bad: {sp}"
            st, ex = req(base, "GET", "/api/explain/deployment")
            assert st == 200 and ex.get("kind") == "Deployment", f"/api/explain bad: {ex}"
            st, wr = req(base, "POST", "/api/warroom/create", {"title": "Smoke Room"})
            assert st == 200 and len(wr.get("code", "")) == 6, f"/api/warroom/create bad: {wr}"
            st, sn = req(base, "POST", "/api/snapshots/save", {"label": "smoke-snap"})
            assert st == 200 and sn.get("ok") is True, f"/api/snapshots/save bad: {sn}"

            print(f"SMOKE OK: {len(banks['banks'])} banks, roadmaps, srs, topology, file edit/diff, chaos inject/heal verified on {base}")
            return 0
        finally:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()


if __name__ == "__main__":
    import urllib.parse
    sys.exit(main())
