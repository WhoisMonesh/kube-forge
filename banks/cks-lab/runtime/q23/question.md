# Strip Delete Secrets Permission

In **`{{.namespace}}`**, Role `{{.sa}}-role` grants `*` on `secrets`. Restrict it to **`get`** only so `delete` is denied.
