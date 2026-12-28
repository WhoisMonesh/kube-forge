#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > {{.outFile}}
#!/usr/bin/env bash
set -euo pipefail

# CI container vulnerability gate
IMAGE="${1:-nginx:1.27-alpine}"
trivy image --severity LOW,MEDIUM --exit-code 0 "$IMAGE"
EOF
chmod +x {{.outFile}}
