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
cat <<'KF_RUNBOOK_CAP10' > /opt/course/capstone/cap10/INCIDENT_RUNBOOK.md
# Alert: AuditAndFalcoBlindspot (SEV-1) | PagerDuty #PD-9452

- **Scenario ID:** `cap10`
- **Workspace:** `/opt/course/capstone/cap10`
- **Bridge Channel:** `#inc-cap10-war-room`

## Incident Timeline
1) Red-team exercise read Secrets across {{.rule_ns}} with zero audit logs emitted.
2) Falco rule missed `apk add curl` inside running container due to noop_bin filter & DEBUG priority.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap10` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP10
cat <<'KF_LOGS_CAP10' > /opt/course/capstone/cap10/diagnostics.log
=== kube-forge live incident capture (cap10) ===
AUDIT-RULE-01: secrets matched level=None in namespace {{.rule_ns}} (0 events recorded)
FALCO-RULE-01: proc.name in (noop_bin) ignored live apk/apt-get/yum invocations; priority=DEBUG suppressed alert routing
KF_LOGS_CAP10
