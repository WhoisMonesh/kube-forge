**Where to look:** Check `Services and Networking` task **Default-Deny Ingress NetworkPolicy**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `networkpolicy/{{.policy}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `NetworkPolicy/{{.policy}}` drifted to `Egress` policyType instead of `Ingress`. Patching `policyTypes` back to `["Ingress"]` and clearing stray egress rules enforces default-deny ingress.
