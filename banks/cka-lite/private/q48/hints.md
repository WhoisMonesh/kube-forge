**Where to look:** Check `Services and Networking` task **Combined Ingress & Egress Deny Policy**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deny-all`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get networkpolicy deny-all -n {{.namespace}} -o yaml`
---
**Fix strategy:** `NetworkPolicy/deny-all` enforced only `Ingress`, leaving outbound egress unrestricted. Adding `Egress` completes bidirectional default-deny isolation.
