Use imperative `kubectl create role` and `kubectl create rolebinding`.
---
Test with `kubectl auth can-i list pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}`.
