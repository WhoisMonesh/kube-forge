# Production Topology & Chaos Practice Stack (`deploy/topology/`)

Full production-grade multi-tier Kubernetes + Docker Compose stack powering real Topology & Chaos engineering drills alongside `kube-forge`.

## Contents
- **`k8s/`** — Real Kubernetes manifests:
  - `00-namespaces.yaml` — `edge-ingress`, `sev1-checkout`, `api-tier`, `observability` (with PSA labels)
  - `01-gateway.yaml` — `GatewayClass`, `Gateway`, `HTTPRoute`
  - `02-networkpolicy.yaml` — default-deny ingress, allow gateway/observability, allow DNS egress
  - `03-app-deployment.yaml` — hardened `Deployment` (`runAsNonRoot`, `seccomp`, probes, resources), `Service`, `PodDisruptionBudget`
  - `04-postgres-statefulset.yaml` — `StatefulSet`, headless `Service`, `volumeClaimTemplates`
- **`configs/`** — Real `nginx.conf`, `prometheus.yml`, `alerts.rules.yml`, `alertmanager.yml`
- **`scripts/`** — Real executable `kubectl` chaos scripts:
  - `inject-chaos.sh {scale-zero|oom-crash|gateway-down|netpol-block|dns-down|metrics-drop}`
  - `heal-chaos.sh {all|scale-zero|oom-crash|gateway-down|netpol-block|dns-down|metrics-drop}`
- **`docker-compose.yml`** — Lightweight local stack (`gateway`, `app`, `postgres`, `prometheus`)

## Quickstart
```bash
# Docker Compose practice stack
./kf topology-up
./kf topology-status
./kf topology-down

# Live Kubernetes cluster (k3s / kind / Apple container)
kubectl apply -f deploy/topology/k8s/
bash deploy/topology/scripts/inject-chaos.sh scale-zero
bash deploy/topology/scripts/heal-chaos.sh all
```
