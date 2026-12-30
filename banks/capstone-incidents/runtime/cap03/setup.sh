#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap03
cat <<'KF_EOF_CAP03' > /opt/course/capstone/cap03/Corefile
.:53 {
    errors
    health {
       lameduck 5s
    }
    kubernetes {{.domain}} in-addr.arpa ip6.arpa {
       pods insecure
       fallthrough in-addr.arpa ip6.arpa
       ttl 30
    }
    forward . 127.0.0.1
    cache 30
    loop
    reload
}
KF_EOF_CAP03
cat <<'KF_EOF_CAP03' > /opt/course/capstone/cap03/coredns-deploy.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: coredns
  namespace: kube-system
spec:
  replicas: 0
  selector:
    matchLabels:
      k8s-app: kube-dns
  template:
    metadata:
      labels:
        k8s-app: kube-dns
    spec:
      containers:
        - name: coredns
          image: registry.k8s.io/coredns/coredns:v1.11.3
          livenessProbe:
            httpGet:
              path: /health
              port: 9099
KF_EOF_CAP03
cat <<'KF_RUNBOOK_CAP03' > /opt/course/capstone/cap03/INCIDENT_RUNBOOK.md
# Alert: ClusterDNSTimeoutSpike (SEV-1) | PagerDuty #PD-9418

- **Scenario ID:** `cap03`
- **Workspace:** `/opt/course/capstone/cap03`
- **Bridge Channel:** `#inc-cap03-war-room`

## Incident Timeline
1) 04:11:05Z CoreDNS ConfigMap edit deployed.
2) 04:11:18Z Loop plugin detected self-forwarding to 127.0.0.1:53 and exited.
3) 04:11:30Z Deployment scaled to 0 during emergency freeze; livenessProbe port drifted to 9099.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap03` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP03
cat <<'KF_LOGS_CAP03' > /opt/course/capstone/cap03/diagnostics.log
=== kube-forge live incident capture (cap03) ===
[FATAL] plugin/loop: Loop (127.0.0.1:55210 -> :53) detected for zone ".", see https://coredns.io/plugins/loop/
Warning  Unhealthy  3m12s  kubelet  Liveness probe failed: Get "http://10.244.0.12:9099/health": dial tcp :9099: connect: connection refused
Normal   ScalingReplicaSet  2m01s  deployment-controller  Scaled down replica set coredns-669df5678b to 0
KF_LOGS_CAP03
