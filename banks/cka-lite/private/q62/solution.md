```bash
kubectl -n {{.namespace}} create configmap {{.cm}} --from-literal=greeting=hello
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  containers:
    - name: app
      image: busybox:1.37
      command: ["sleep", "3600"]
      volumeMounts: [{ name: cfg, mountPath: /etc/cfg }]
  volumes:
    - { name: cfg, configMap: { name: {{.cm}} } }
EOF
```
