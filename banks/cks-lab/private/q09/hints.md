**Where to look:** Check `Cluster Setup` task **Default-Deny Egress & Ingress NetworkPolicy**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `networkpolicy/{{.policy}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `NetworkPolicy/{{.policy}}` enforced only `Ingress`, leaving exfiltration paths open. Adding `Egress` isolates quarantined pods in both directions.
