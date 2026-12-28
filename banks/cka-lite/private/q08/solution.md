```bash
# 1. Inspect current HPA thresholds
kubectl get hpa {{.deploy}} -n {{.namespace}} -o yaml

# 2. Update maxReplicas and CPU target utilization in place and re-apply
sed -i.bak   -e 's/maxReplicas: 2/maxReplicas: {{.maxRep}}/'   -e 's/averageUtilization: 95/averageUtilization: {{.cpuPct}}/'   /opt/course/cka-q08-hpa.yaml && rm -f /opt/course/cka-q08-hpa.yaml.bak
kubectl apply -f /opt/course/cka-q08-hpa.yaml

# 3. Verify updated autoscaling policy
kubectl get hpa {{.deploy}} -n {{.namespace}} -o jsonpath='{.spec.maxReplicas} / {.spec.metrics[0].resource.target.averageUtilization}%{"\n"}'
```

**Root cause & fix:** `HorizontalPodAutoscaler/{{.deploy}}` was capped at `maxReplicas: 2` with a `95%` CPU trigger, preventing timely horizontal scaling. Updating those thresholds in `/opt/course/cka-q08-hpa.yaml` and re-applying restores proper autoscaling headroom.
