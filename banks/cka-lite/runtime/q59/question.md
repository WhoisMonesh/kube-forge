# Multi-Container Logging Sidecar Pod

In namespace **`{{.namespace}}`**, create Pod **`{{.pod}}`** with two `busybox:1.37` containers (`app` and `log-shipper`) sharing an `emptyDir` mounted at `/var/log/app`.
