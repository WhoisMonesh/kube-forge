```bash
# 1. Inspect failing pod events and container configuration
kubectl describe pod {{.pod}} -n {{.namespace}}
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='image={.spec.containers[0].image} containerPort={.spec.containers[0].ports[0].containerPort} probePort={.spec.containers[0].readinessProbe.httpGet.port}{"\n"}'

# 2. Fix both faults (image tag and immutable readinessProbe port) live
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}","tier":"frontend"}},"spec":{"containers":[{"name":"web","image":"{{.image}}","imagePullPolicy":"IfNotPresent","ports":[{"containerPort":8080,"name":"http"}],"readinessProbe":{"httpGet":{"path":"/healthz","port":8080},"initialDelaySeconds":2,"periodSeconds":5},"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"64Mi"}}}]}}' | kubectl apply -f -

# 3. Verify image, probe port, and Running phase
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='phase={.status.phase} image={.spec.containers[0].image} probePort={.spec.containers[0].readinessProbe.httpGet.port}{"\n"}'
```

**Root cause & fix:** Masked dual fault: `Pod/{{.pod}}` referenced nonexistent tag `nginx:does-not-exist-999` (`ImagePullBackOff`), which hid a second fault where `readinessProbe.httpGet.port` polled `80` instead of `containerPort: 8080`. Updating both the image and probe port restores readiness.
