**Where to look:** Check `Cluster Setup` task **Allow Metrics Scrape Only from Monitoring Namespace**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `networkpolicy/allow-metrics`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get networkpolicy allow-metrics -n {{.namespace}} -o yaml`
---
**Fix strategy:** `NetworkPolicy/allow-metrics` opened application port `8080` instead of metrics port `9090`. Patching the ingress port restricts Prometheus scraping strictly to port `9090` while leaving `default-deny-ingress` enforced.
