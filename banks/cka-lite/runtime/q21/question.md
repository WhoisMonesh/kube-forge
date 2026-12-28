# Fix Missing ConfigMap Referenced by Deployment

In namespace **`{{.namespace}}`**, Deployment `cfg-app` requires ConfigMap **`{{.cm}}`** containing key `APP_MODE=prod`. Create the ConfigMap so `cfg-app` becomes ready.
