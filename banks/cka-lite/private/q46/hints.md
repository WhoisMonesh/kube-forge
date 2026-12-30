**Where to look:** Check `Services and Networking` task **Allow-Only-Frontend Ingress NetworkPolicy**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `networkpolicy/default-deny-ingress`, `networkpolicy/allow-frontend`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get netpol -n {{.namespace}} -o yaml`
`kubectl get pods -n {{.namespace}} --show-labels`
---
**Fix strategy:** `NetworkPolicy/allow-frontend` admitted `role: wrong-role` on admin port `9090` instead of `role: frontend` on public port `8080`. Patching both the peer selector and port restores frontend-to-API traffic while keeping admin port `9090` and `db` callers blocked.
