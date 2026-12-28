# Pod Tolerating Dedicated Taint

In namespace **`{{.namespace}}`**, create Pod **`{{.pod}}`** (image `nginx:1.27-alpine`) that tolerates taint **`{{.taintKey}}={{.taintVal}}:NoSchedule`**.
