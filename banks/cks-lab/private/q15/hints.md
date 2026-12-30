**Where to look:** Check `Cluster Setup` task **Restrict Egress to Internal CIDR 10.0.0.0/8**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `egress-internal-only`, `networkpolicy/egress-internal-only`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get networkpolicy egress-internal-only -n {{.namespace}} -o yaml`
---
**Fix strategy:** `NetworkPolicy/egress-internal-only` allowed `0.0.0.0/0` egress. Narrowing `ipBlock.cidr` to `10.0.0.0/8` blocks public exfiltration.
