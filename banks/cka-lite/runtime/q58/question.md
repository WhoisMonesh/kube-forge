# Pod with InitContainer

In namespace **`{{.namespace}}`**, create Pod **`{{.pod}}`** with an `initContainer` named **`prepare`** (`busybox:1.37`) writing to an `emptyDir` mounted at `/work`, and main container reading `/work` (`sleep 3600`).
