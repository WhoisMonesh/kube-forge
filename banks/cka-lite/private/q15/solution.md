```bash
# 1. Inspect failing pod events and container configuration
kubectl describe pod {{.pod}} -n {{.namespace}}
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='image={.spec.containers[0].image} containerPort={.spec.containers[0].ports[0].containerPort} probePort={.spec.containers[0].readinessProbe.httpGet.port}{"\n"}'

# 2. Fix both faults (image tag and immutable readinessProbe port) live
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); c=o["spec"]["containers"][0]; c["image"]="{{.image}}"; c["readinessProbe"]["httpGet"]["port"]=8080; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify image, probe port, and Running phase
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='phase={.status.phase} image={.spec.containers[0].image} probePort={.spec.containers[0].readinessProbe.httpGet.port}{"\n"}'
```

**Root cause & fix:** Masked dual fault: `Pod/{{.pod}}` referenced nonexistent tag `nginx:does-not-exist-999` (`ImagePullBackOff`), which hid a second fault where `readinessProbe.httpGet.port` polled `80` instead of `containerPort: 8080`. Updating both the image and probe port restores readiness.
