**Where to look:** Check `Troubleshooting` task **Producer Cannot Push Data to the Collector**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/producer`, `networkpolicy/default-deny-ingress`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Use `kubectl get deployment/producer -n {{.namespace}} -o yaml` and `kubectl describe` / `kubectl get events -n {{.namespace}} --sort-by=.lastTimestamp` to pinpoint the misconfiguration.
---
**Fix strategy:** two independent faults. The hardening change added a default deny with no allow rule, so the push timed out; the workload also still read the retired Secret.
