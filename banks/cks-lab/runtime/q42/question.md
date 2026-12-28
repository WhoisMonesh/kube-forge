# Minimal Capability Add (NET_BIND_SERVICE)

In **`{{.namespace}}`**, create Pod **`{{.pod}}`** (`busybox:1.37`, `sleep 3600`) dropping **`ALL`** capabilities and adding back only **`NET_BIND_SERVICE`**.
