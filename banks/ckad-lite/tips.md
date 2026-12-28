# CKAD Exam Speed Tips

## Fast Generators
- **ConfigMap:** `k -n ns create cm app-cfg --from-literal=KEY=VALUE`
- **Secret:** `k -n ns create secret generic db --from-literal=USER=admin`
- **Job:** `k -n ns create job calc --image=busybox:1.37 -- echo ok`
- **CronJob:** `k -n ns create cronjob nightly --image=busybox:1.37 --schedule="0 * * * *" -- echo ok`
- **Pod w/ labels:** `k -n ns run web --image=nginx:1.27-alpine --labels=tier=frontend`

## Probes & Multi-Container
- **Liveness** restarts stuck containers; **Readiness** removes unready Pods from Service endpoints.
- **Native Sidecars:** put the helper in `initContainers` with `restartPolicy: Always`.
- **Inspect fields fast:** `k explain pod.spec.containers.livenessProbe --recursive`
