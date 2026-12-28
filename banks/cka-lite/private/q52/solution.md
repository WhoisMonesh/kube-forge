```bash
# 1. Inspect current rollout strategy
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.strategy.rollingUpdate}{"\n"}'

# 2. Enforce maxUnavailable: 0 in place and re-apply
sed -i.bak 's/maxUnavailable: 1/maxUnavailable: 0/' /opt/course/cka-q52-rollout.yaml && rm -f /opt/course/cka-q52-rollout.yaml.bak
kubectl apply -f /opt/course/cka-q52-rollout.yaml

# 3. Verify updated strategy and replicas
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.strategy.rollingUpdate.maxUnavailable} / {.spec.replicas}{"\n"}'
```

**Root cause & fix:** Allowing `maxUnavailable: 1` cut capacity in half during rollouts of a 2-replica Deployment. Changing `maxUnavailable` to `0` guarantees new pods become ready before old pods terminate.
