# Fix Deployment Image & Readiness Config

In namespace **`{{.namespace}}`**, Deployment **`{{.dep}}`** uses `Recreate` strategy causing downtime during rollouts. Switch `spec.strategy.type` to **`RollingUpdate`** and ensure `1` ready replica.
