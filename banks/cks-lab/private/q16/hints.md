**Where to look:** Check `Cluster Setup` task **DNS-Only Egress NetworkPolicy (Port 53)**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `dns-only-egress`, `networkpolicy/dns-only-egress`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get networkpolicy dns-only-egress -n {{.namespace}} -o yaml`
---
**Fix strategy:** `NetworkPolicy/dns-only-egress` allowed port `443` instead of DNS port `53`. Patching egress rules to port `53` limits outbound traffic to DNS.
