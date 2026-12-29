```bash
kubectl exec -n {{.namespace}} deploy/producer -- wget -qO- -T 3 http://collector || true
printf '%s\n' \
  'apiVersion: networking.k8s.io/v1' \
  'kind: NetworkPolicy' \
  'metadata:' \
  '  name: allow-producer-to-collector' \
  '  namespace: {{.namespace}}' \
  'spec:' \
  '  podSelector:' \
  '    matchLabels: {app: collector}' \
  '  ingress:' \
  '    - from:' \
  '        - podSelector:' \
  '            matchLabels: {app: producer}' \
  '      ports:' \
  '        - port: 80' \
  > /opt/course/cka-q69-allow.yaml
kubectl apply -f /opt/course/cka-q69-allow.yaml
sed -i.bak '/secretKeyRef:/{n;s/ingest-token-v1/ingest-token-v2/;}' /opt/course/cka-q69-app.yaml && rm -f /opt/course/cka-q69-app.yaml.bak
kubectl apply -f /opt/course/cka-q69-app.yaml
kubectl rollout status deployment/producer -n {{.namespace}} --timeout=90s
```

**Root cause & fix:** two independent faults. The hardening change added a default deny with no allow rule, so the push timed out; the workload also still read the retired Secret.
