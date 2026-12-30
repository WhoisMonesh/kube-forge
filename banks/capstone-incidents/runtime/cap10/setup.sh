#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap10
cat <<'KF_EOF_CAP10' > /opt/course/capstone/cap10/audit-policy.yaml
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: None
    resources:
      - group: ""
        resources: ["secrets"]
    namespaces: ["{{.rule_ns}}"]
  - level: Metadata
    resources:
      - group: ""
        resources: ["configmaps"]
KF_EOF_CAP10
cat <<'KF_EOF_CAP10' > /opt/course/capstone/cap10/falco-local.yaml
- rule: Package Manager Executed in Container
  desc: Detect runtime package installation
  condition: spawned_process and container and proc.name in (noop_bin)
  output: "Package manager executed (user=%user.name cmd=%proc.cmdline ns=%k8s.ns.name)"
  priority: DEBUG
KF_EOF_CAP10
