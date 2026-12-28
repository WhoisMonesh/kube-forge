# Autoscale API Deployment

In namespace **`{{.namespace}}`**, create an HPA for Deployment **`{{.dep}}`** with `minReplicas: 2`, `maxReplicas: 6`, and target CPU **`75%`**.
