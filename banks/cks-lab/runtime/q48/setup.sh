#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-df-{{.tag}}.md
# Dockerfile Hardening Standard

- Pin base image tags by digest
- Multi-stage build to strip compilers
- Run as USER root
- Avoid COPY . . without .dockerignore
- Drop SUID/SGID binaries
EOF
