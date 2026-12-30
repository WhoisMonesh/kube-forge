**Where to look:** Check `Application Deployment` task **Pod Labels & Tier Tagging**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} --show-labels`
---
**Fix strategy:** `Pod/{{.pod}}` carried label `tier=unclassified`, breaking selectors and monitoring grouping. Relabeling it live to `tier={{.tier}}` fixes discovery.
