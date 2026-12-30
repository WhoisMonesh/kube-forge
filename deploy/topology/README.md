# Multi-Node Topology Practice Stack (`deploy/topology/`)

Lightweight multi-service Docker Compose stack for practicing edge Gateway routing, backend troubleshooting, Postgres persistence, and Prometheus scraping alongside `kube-forge`.

```bash
./kf topology-up      # start gateway, app, postgres, prometheus
./kf topology-status  # inspect container health
./kf topology-down    # tear down stack cleanly
```

Endpoints:
- Gateway: http://localhost:8088/healthz
- Prometheus: http://localhost:9099
