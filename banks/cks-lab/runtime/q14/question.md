# Allow Metrics Scrape from Monitoring

In namespace **`{{.namespace}}`**, create NetworkPolicy **`allow-metrics-scrape`** allowing `Ingress` on TCP port **`9090`** only from namespaces labeled **`purpose=monitoring`**.
