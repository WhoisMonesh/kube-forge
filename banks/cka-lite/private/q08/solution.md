```bash
# 1. Diagnose live cluster state
kubectl describe hpa {{.deploy}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch hpa {{.deploy}} -n {{.namespace}} --type=merge -p '{"spec":{"maxReplicas":{{.maxRep}},"metrics":[{"type":"Resource","resource":{"name":"cpu","target":{"type":"Utilization","averageUtilization":{{.cpuPct}}}}}]}}'

# 3. Verify live outcome
kubectl get hpa {{.deploy}} -n {{.namespace}} -o jsonpath='max={.spec.maxReplicas} cpu={.spec.metrics[0].resource.target.averageUtilization}{"\n"}'
```

**Root cause & fix:** `HorizontalPodAutoscaler/{{.deploy}}` capped scaling at `maxReplicas: 2` and targeted `95%` CPU. Patching it live to `maxReplicas: {{.maxRep}}` and `{{.cpuPct}}%` CPU restores responsive autoscaling.
