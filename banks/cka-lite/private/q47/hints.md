**Where to look:** Check `Services and Networking` task **Default-Deny Egress NetworkPolicy**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `default-deny-egress`, `networkpolicy/default-deny-egress`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get networkpolicy default-deny-egress -n {{.namespace}} -o yaml`
---
**Fix strategy:** `NetworkPolicy/default-deny-egress` enforced `Ingress` instead of `Egress`. Patching `policyTypes` to `["Egress"]` restores default-deny egress.
