# Fix Read-Only RootFS Cache Mount

In namespace **`{{.namespace}}`**, create Pod **`{{.pod}}`** (`busybox:1.37`) with `readOnlyRootFilesystem: true` and a writable `emptyDir` volume mounted at **`/tmp`** running `sh -c "echo ok > /tmp/ready && sleep 3600"`.
