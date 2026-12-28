```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  initContainers:
    - name: prepare
      image: busybox:1.37
      command: ["sh", "-c", "echo ready > /work/status"]
      volumeMounts: [{ name: work, mountPath: /work }]
  containers:
    - name: main
      image: busybox:1.37
      command: ["sleep", "3600"]
      volumeMounts: [{ name: work, mountPath: /work }]
  volumes:
    - { name: work, emptyDir: {} }
EOF
```
