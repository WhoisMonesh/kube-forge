```bash
kubectl label ns {{.namespace}} pod-security.kubernetes.io/enforce=baseline pod-security.kubernetes.io/audit=restricted --overwrite
```
