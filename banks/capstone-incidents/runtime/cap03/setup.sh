#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap03
cat <<'KF_EOF_CAP03' > /opt/course/capstone/cap03/Corefile
.:53 {
    errors
    health {
       lameduck 5s
    }
    kubernetes {{.domain}} in-addr.arpa ip6.arpa {
       pods insecure
       fallthrough in-addr.arpa ip6.arpa
       ttl 30
    }
    forward . 127.0.0.1
    cache 30
    loop
    reload
}
KF_EOF_CAP03
cat <<'KF_EOF_CAP03' > /opt/course/capstone/cap03/coredns-deploy.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: coredns
  namespace: kube-system
spec:
  replicas: 0
  selector:
    matchLabels:
      k8s-app: kube-dns
  template:
    metadata:
      labels:
        k8s-app: kube-dns
    spec:
      containers:
        - name: coredns
          image: registry.k8s.io/coredns/coredns:v1.11.3
          livenessProbe:
            httpGet:
              path: /health
              port: 9099
KF_EOF_CAP03
