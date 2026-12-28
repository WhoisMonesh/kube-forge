# CronJob with Forbid Concurrency

In namespace **`{{.namespace}}`**, create CronJob **`{{.cj}}`** running every 15 minutes (`*/15 * * * *`) with **`concurrencyPolicy: Forbid`**.
