```bash
# 1. Inspect current topologyKey
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.topologySpreadConstraints[0].topologyKey}{"\n"}'

# 2. Update topologyKey to kubernetes.io/hostname and re-apply
sed -i.bak 's|topology.kubernetes.io/wrong-key|kubernetes.io/hostname|' /opt/course/cka-q61-tsc.yaml && rm -f /opt/course/cka-q61-tsc.yaml.bak
kubectl apply -f /opt/course/cka-q61-tsc.yaml

# 3. Verify updated topologyKey
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.topologySpreadConstraints[0].topologyKey}{"\n"}'
```

**Root cause & fix:** `topologySpreadConstraints` targeted `topology.kubernetes.io/wrong-key`, disabling node-level balancing. Setting `topologyKey: kubernetes.io/hostname` spreads replicas cleanly across distinct nodes.
