# Scale Workload Deployment

In namespace **`{{.namespace}}`**:

1. Create Deployment **`{{.app}}`** with image `nginx:1.27-alpine`.
2. Ensure **`{{.replicas}}`** replicas are **Ready**.
