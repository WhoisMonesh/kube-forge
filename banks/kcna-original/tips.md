# KCNA Quick Review

- **Control Plane:** `kube-apiserver` (REST gateway), `etcd` (state store), `kube-scheduler` (Pod placement), `kube-controller-manager` (reconciliation).
- **Node:** `kubelet` (CRI lifecycle), `kube-proxy` (Service VIP forwarding), container runtime (`containerd`).
- **Interfaces:** **CRI** (runtime), **CNI** (networking), **CSI** (storage).
- **Observability Pillars:** Logs, Metrics (Prometheus pull model), Distributed Traces (OpenTelemetry).
- **SRE:** SLI (measurement) → SLO (target) → SLA (contract); Error Budget = `100% - SLO`.
