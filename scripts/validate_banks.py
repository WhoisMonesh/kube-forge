#!/usr/bin/env python3
"""Permanent CI validator for all kube-forge question banks.

Enforces:
- domainWeights sum to 100 and tips.md is non-empty
- Every hands-on task has runtime/question.md, runtime/setup.sh, private/solution.md,
  private/hints.md (3 tiers separated by '\\n---\\n'), private/checks.json, and non-empty docs[]
- question.weight == sum(checks.json.points) on every hands-on task
- ZERO heredocs (<<EOF, <<-EOF, <<'EOF', <<"EOF") in any private/*/solution.md
- ZERO sed -i YAML key duplication / corruption patterns
- ZERO synthetic LEGACY_DRIFT_* / legacy_drift_* tokens
- Root cause & fix explanation present in every hands-on solution.md
- ZERO duplicate IDs, titles, or prompts across all banks (hands-on + MCQ)
- All checks.json valid with positive points, known check kinds, valid regexes, and required fields
"""
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent / "banks"

VALID_KINDS = {
    "k8s_exists",
    "k8s_jsonpath",
    "k8s_replicas_ready",
    "k8s_rbac",
    "k8s_psa_enforced",
    "k8s_gateway_route",
    "k8s_netpol_exists",
    "k8s_container_security",
    "k8s_service_endpoints",
    "file_contains",
    "regex_match",
    "json_key",
    "yaml_key",
    "ini_value",
    "systemd_directive",
    "command_exit",
    "tcp_listen",
    "http_status",
    "script",
}

HEREDOC_RE = re.compile(r"<<-?\s*['\"]?[A-Za-z_][A-Za-z0-9_]*['\"]?")
LEGACY_TOKEN_RE = re.compile(r"LEGACY_DRIFT|legacy_drift")
SED_CORRUPT_RES = [
    (re.compile(r"command:.*command:"), "duplicated 'command:' key"),
    (re.compile(r"image:.*image:"), "duplicated 'image:' key"),
    (re.compile(r"/bin/command:"), "corrupted '/bin/command:' path"),
    (re.compile(r"memory:.*memory:"), "duplicated 'memory:' key"),
    (re.compile(r"replicas:.*replicas:"), "duplicated 'replicas:' key"),
    (re.compile(r"policyTypes:.*policyTypes:"), "duplicated 'policyTypes:' key"),
]


def main() -> int:
    errs = []
    total = 0
    hands_on = 0
    bank_count = 0
    seen_titles = {}
    seen_prompts = {}

    for bdir in sorted(p for p in ROOT.iterdir() if p.is_dir() and (p / "exam.json").exists()):
        bank_count += 1
        bid = bdir.name
        exam = json.loads((bdir / "exam.json").read_text())
        if sum(exam.get("domainWeights", {}).values()) != 100:
            errs.append(f"{bid}: domainWeights must sum to 100")

        tips = bdir / "tips.md"
        if not tips.exists() or len(tips.read_text().strip()) < 20:
            errs.append(f"{bid}: missing or empty tips.md")

        seen_ids = set()
        for q in exam["questions"]:
            total += 1
            qid = q["id"]
            if qid in seen_ids:
                errs.append(f"{bid}/{qid}: duplicate question id")
            seen_ids.add(qid)

            title_norm = re.sub(r"\s+", " ", q["title"].strip().lower())
            if title_norm in seen_titles:
                errs.append(f"{bid}/{qid}: duplicate title '{q['title']}' (also in {seen_titles[title_norm]})")
            else:
                seen_titles[title_norm] = f"{bid}/{qid}"

            qfile = bdir / "runtime" / qid / "question.md"
            if not qfile.exists():
                errs.append(f"{bid}/{qid}: missing runtime/question.md")
            else:
                prompt_text = qfile.read_text()
                if LEGACY_TOKEN_RE.search(prompt_text):
                    errs.append(f"{bid}/{qid}: synthetic LEGACY_DRIFT token in question.md")
                prompt_norm = re.sub(r"\s+", " ", prompt_text.strip().lower())
                if prompt_norm in seen_prompts:
                    errs.append(f"{bid}/{qid}: duplicate question prompt (also in {seen_prompts[prompt_norm]})")
                else:
                    seen_prompts[prompt_norm] = f"{bid}/{qid}"

            sfile = bdir / "private" / qid / "solution.md"
            if not sfile.exists():
                errs.append(f"{bid}/{qid}: missing private/solution.md")
                continue
            sol = sfile.read_text()

            if exam["examType"] == "hands-on":
                hands_on += 1
                if HEREDOC_RE.search(sol):
                    errs.append(f"{bid}/{qid}: heredoc forbidden in private/{qid}/solution.md")

                for line in sol.splitlines():
                    if "sed " in line and "-i" in line:
                        for rx, desc in SED_CORRUPT_RES:
                            if rx.search(line):
                                errs.append(f"{bid}/{qid}: sed corruption ({desc}) in solution.md")

                if "Root cause & fix" not in sol:
                    errs.append(f"{bid}/{qid}: solution.md missing 'Root cause & fix' explanation")

                setup = bdir / "runtime" / qid / "setup.sh"
                if not setup.exists() or len(setup.read_text().strip()) < 10:
                    errs.append(f"{bid}/{qid}: missing or empty runtime/{qid}/setup.sh")
                elif LEGACY_TOKEN_RE.search(setup.read_text()):
                    errs.append(f"{bid}/{qid}: synthetic LEGACY_DRIFT token in setup.sh")

                hints = bdir / "private" / qid / "hints.md"
                if not hints.exists() or len(hints.read_text().strip()) < 10:
                    errs.append(f"{bid}/{qid}: missing or empty private/{qid}/hints.md")
                else:
                    tiers = [t.strip() for t in hints.read_text().replace("\r\n", "\n").split("\n---\n") if t.strip()]
                    if len(tiers) < 3:
                        errs.append(f"{bid}/{qid}: hints.md has only {len(tiers)} tier(s) (need >= 3 separated by ---)")

                cfile = bdir / "private" / qid / "checks.json"
                if not cfile.exists():
                    errs.append(f"{bid}/{qid}: missing private/{qid}/checks.json")
                else:
                    try:
                        checks = json.loads(cfile.read_text())
                    except Exception as e:
                        errs.append(f"{bid}/{qid}: invalid checks.json: {e}")
                        checks = []
                    if not isinstance(checks, list) or len(checks) == 0:
                        errs.append(f"{bid}/{qid}: checks.json must be a non-empty array")
                    pts_sum = 0
                    for c in checks:
                        kind = c.get("kind")
                        pts = c.get("points", 0)
                        pts_sum += pts if isinstance(pts, int) else 0
                        if kind not in VALID_KINDS:
                            errs.append(f"{bid}/{qid}: unknown check kind {kind!r}")
                        if pts <= 0:
                            errs.append(f"{bid}/{qid}: check {c.get('id')!r} must have points > 0")
                        if kind == "script":
                            sp = c.get("script", "")
                            if not sp or not (bdir / "private" / qid / sp).is_file():
                                errs.append(f"{bid}/{qid}: script check {c.get('id')!r} missing private/{qid}/{sp}")
                        elif kind == "regex_match":
                            if not c.get("path") or not c.get("regex"):
                                errs.append(f"{bid}/{qid}: regex_match {c.get('id')!r} missing path or regex")
                            else:
                                # Replace template vars with safe dummy tokens before compiling regex
                                rx_test = re.sub(r"\{\{[^}]+\}\}", "VALUE", c["regex"])
                                try:
                                    re.compile(rx_test)
                                except re.error as e:
                                    errs.append(f"{bid}/{qid}: regex_match {c.get('id')!r} invalid regex: {e}")
                        elif kind in {"json_key", "yaml_key"}:
                            if not c.get("path") or not c.get("key"):
                                errs.append(f"{bid}/{qid}: {kind} {c.get('id')!r} missing path or key")
                        elif kind in {"ini_value", "systemd_directive"}:
                            if not c.get("path") or not c.get("key"):
                                errs.append(f"{bid}/{qid}: {kind} {c.get('id')!r} missing path or key")
                        elif kind == "tcp_listen":
                            if not isinstance(c.get("port"), int) or c.get("port", 0) <= 0:
                                errs.append(f"{bid}/{qid}: tcp_listen {c.get('id')!r} missing valid port")
                        elif kind == "command_exit":
                            if not c.get("command"):
                                errs.append(f"{bid}/{qid}: command_exit {c.get('id')!r} missing command")
                    if checks and q.get("weight") != pts_sum:
                        errs.append(f"{bid}/{qid}: exam.json weight ({q.get('weight')}) != sum(checks.points) ({pts_sum})")

                if not q.get("docs"):
                    errs.append(f"{bid}/{qid}: missing docs[] links")
                else:
                    for d in q["docs"]:
                        if not str(d.get("url", "")).startswith("https://"):
                            errs.append(f"{bid}/{qid}: invalid doc url {d!r}")

    if errs:
        print(f"VALIDATION FAILED ({len(errs)} issues):", file=sys.stderr)
        for e in errs:
            print(f"  - {e}", file=sys.stderr)
        return 1

    print(f"VALIDATION OK: all {bank_count} banks ({total} questions, {hands_on} hands-on) passed strict quality checks (0 heredocs, 0 dupes, 3-tier hints, weights aligned)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
