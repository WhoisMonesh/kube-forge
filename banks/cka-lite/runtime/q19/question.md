# Fix CrashLooping Pod Command

In namespace **`{{.namespace}}`**, Pod **`{{.pod}}`** exits immediately because its command is `false`. Recreate it with command `["sleep","3600"]` using `busybox:1.37` so it stays `Running`.
