**Where to look:** Check `Services and Networking` task **NetworkPolicy Allowing Specific Pod Label**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `networkpolicy/{{.policy}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o yaml`
`kubectl get pods -n {{.namespace}} --show-labels`
---
**Fix strategy:** `NetworkPolicy/{{.policy}}` admitted `role: untrusted` instead of `role: {{.role}}`. Patching the ingress peer selector restores legitimate client access while isolating the API from untrusted pods.
