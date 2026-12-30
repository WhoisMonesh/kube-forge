#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap06
cat <<'KF_EOF_CAP06' > /opt/course/capstone/cap06/10-kubeadm.conf
[Unit]
Description=kubelet: The Kubernetes Node Agent
After=network-online.target

[Service]
Restart=no
ExecStart=/usr/bin/kubelet --config=/var/lib/kubelet/broken.yaml --container-runtime-endpoint=unix:///run/containerd/containerd.sock
KF_EOF_CAP06
cat <<'KF_EOF_CAP06' > /opt/course/capstone/cap06/config.yaml
apiVersion: kubelet.config.k8s.io/v1beta1
kind: KubeletConfiguration
cgroupDriver: cgroupfs
authentication:
  anonymous:
    enabled: true
authorization:
  mode: AlwaysAllow
rotateCertificates: false
KF_EOF_CAP06
