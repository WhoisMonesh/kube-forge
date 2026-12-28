# Fix Pod Stuck in ImagePullBackOff

In namespace **`{{.namespace}}`**, Pod **`{{.pod}}`** uses a non-existent image tag. Update it to **`busybox:1.37`** keeping command `sleep 3600`.
