# Deployment Viewer Role

In namespace **`{{.namespace}}`**, create ServiceAccount **`{{.sa}}`** allowed to **`get`** and **`list`** `deployments.apps` in `{{.namespace}}`, but **denied** `create`.
