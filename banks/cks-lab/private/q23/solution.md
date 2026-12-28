```bash
kubectl -n {{.namespace}} patch role {{.sa}}-role --type=json -p='[{"op":"replace","path":"/rules/0/verbs","value":["get"]}]'
```
