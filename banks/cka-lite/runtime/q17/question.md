# Fix Service Selector Mismatch

In namespace **`{{.namespace}}`**, Service **`{{.svc}}`** has zero ready endpoints because its selector does not match the running `api-app` Deployment pods (`app=api-app`). Fix the selector so endpoints populate.
