# RollingUpdate Strategy Tuning

In namespace **`{{.namespace}}`**, create Deployment **`{{.dep}}`** (`busybox:1.37`, `sleep 3600`, `replicas: 2`) with `RollingUpdate` strategy `maxSurge: 1` and `maxUnavailable: 0`.
