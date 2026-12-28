Check how Kubernetes distinguishes a native sidecar container from a normal initContainer.
---
Set `restartPolicy: Always` on the `log-shipper` entry under `spec.initContainers` and force-replace the Pod.
