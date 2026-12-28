```bash
# 1. Inspect current Service type, selector, and endpoints
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml
kubectl get endpoints {{.svc}} -n {{.namespace}}

# 2. Switch Service to ClusterIP and fix selector in place
sed -i.bak   -e 's/type: NodePort/type: ClusterIP/'   -e 's/app: cip-wrong/app: cip-app/'   /opt/course/cka-q42-clusterip.yaml && rm -f /opt/course/cka-q42-clusterip.yaml.bak
kubectl apply -f /opt/course/cka-q42-clusterip.yaml

# 3. Verify ClusterIP type and populated endpoints
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.type}{"\n"}'
kubectl get endpoints {{.svc}} -n {{.namespace}}
```

**Root cause & fix:** `Service/{{.svc}}` exposed the workload via `NodePort` and selected `app: cip-wrong` instead of `app: cip-app`. Switching to `ClusterIP` and correcting the selector restores internal routing with active endpoints.
