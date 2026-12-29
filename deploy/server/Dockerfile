FROM node:20-alpine AS ui-build
ARG HTTP_PROXY=""
ARG HTTPS_PROXY=""
ARG NO_PROXY=""
ARG http_proxy=""
ARG https_proxy=""
ARG no_proxy=""
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS build
ARG HTTP_PROXY=""
ARG HTTPS_PROXY=""
ARG NO_PROXY=""
ARG http_proxy=""
ARG https_proxy=""
ARG no_proxy=""
ARG KF_VERSION="0.5.0"
ARG KF_COMMIT=""
ARG KF_CHANNEL="stable"
ARG KF_BUILT_AT=""
WORKDIR /src
COPY go.mod ./
COPY VERSION ./
COPY cmd/kf-server ./cmd/kf-server
COPY internal ./internal
RUN VER="${KF_VERSION}" && [ -f VERSION ] && VER="$(tr -d '[:space:]' < VERSION)" \
    && CGO_ENABLED=0 go build \
       -ldflags="-X kube-forge/internal/updater.DefaultVersion=${VER} -X kube-forge/internal/updater.DefaultCommit=${KF_COMMIT} -X kube-forge/internal/updater.DefaultChannel=${KF_CHANNEL} -X kube-forge/internal/updater.DefaultBuiltAt=${KF_BUILT_AT}" \
       -o /kf-server ./cmd/kf-server

FROM debian:13-slim
ENV DEBIAN_FRONTEND=noninteractive
ARG HTTP_PROXY=""
ARG HTTPS_PROXY=""
ARG NO_PROXY=""
ARG http_proxy=""
ARG https_proxy=""
ARG no_proxy=""
ARG KF_CURL_INSECURE=0
ARG KUBECTL_VERSION=v1.34.1
ARG HELM_VERSION=v3.18.4
ARG YQ_VERSION=v4.45.1
ARG ETCD_VERSION=v3.5.21
ARG TRIVY_VERSION=v0.61.0

RUN apt-get update && apt-get install -y --no-install-recommends \
      bash bash-completion python3 curl jq vim nano less openssl ca-certificates \
      procps dnsutils iputils-ping netcat-openbsd git tar gzip \
    && rm -rf /var/lib/apt/lists/*

# Trust any optional corporate/VPN CA certificates placed in deploy/certs/
COPY deploy/certs/ /tmp/kf-extra-certs/
RUN find /tmp/kf-extra-certs -type f \( -name '*.crt' -o -name '*.pem' \) -exec sh -c \
      'cp "$1" "/usr/local/share/ca-certificates/$(basename "${1%.pem}").crt"' _ {} \; \
    && update-ca-certificates \
    && rm -rf /tmp/kf-extra-certs

# Full CKA / CKAD / CKS CLI toolset (resilient retries; respects proxy env, optional CA certs, and explicit KF_CURL_INSECURE=1)
RUN ARCH=$(dpkg --print-architecture) \
    && INSEC="" \
    && if [ "$KF_CURL_INSECURE" = "1" ]; then INSEC="-k"; fi \
    && CURL="curl $INSEC -fsSL --connect-timeout 15 --retry 10 --retry-all-errors --retry-delay 2" \
    && $CURL -o /usr/local/bin/kubectl "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/linux/${ARCH}/kubectl" \
    && $CURL "https://get.helm.sh/helm-${HELM_VERSION}-linux-${ARCH}.tar.gz" | tar xz -C /tmp \
    && mv /tmp/linux-${ARCH}/helm /usr/local/bin/helm \
    && $CURL -o /usr/local/bin/yq "https://github.com/mikefarah/yq/releases/download/${YQ_VERSION}/yq_linux_${ARCH}" \
    && $CURL "https://github.com/etcd-io/etcd/releases/download/${ETCD_VERSION}/etcd-${ETCD_VERSION}-linux-${ARCH}.tar.gz" | tar xz -C /tmp \
    && mv /tmp/etcd-${ETCD_VERSION}-linux-${ARCH}/etcdctl /tmp/etcd-${ETCD_VERSION}-linux-${ARCH}/etcdutl /usr/local/bin/ \
    && rm -rf /tmp/linux-${ARCH} /tmp/etcd-${ETCD_VERSION}-linux-${ARCH} \
    && chmod +x /usr/local/bin/kubectl /usr/local/bin/helm /usr/local/bin/yq /usr/local/bin/etcdctl /usr/local/bin/etcdutl

# Trivy (arm64 -> ARM64, amd64 -> 64bit)
RUN ARCH=$(dpkg --print-architecture) \
    && INSEC="" \
    && if [ "$KF_CURL_INSECURE" = "1" ]; then INSEC="-k"; fi \
    && TVER=v0.77.0 \
    && case "$ARCH" in amd64) TARCH=64bit ;; arm64) TARCH=ARM64 ;; esac \
    && curl $INSEC -fsSL --connect-timeout 15 --retry 10 --retry-all-errors --retry-delay 2 \
       "https://github.com/aquasecurity/trivy/releases/download/${TVER}/trivy_${TVER#v}_Linux-${TARCH}.tar.gz" \
       | tar xz -C /usr/local/bin trivy \
    && chmod +x /usr/local/bin/trivy

# Convenient CKA/CKAD/CKS bash defaults (k alias + completion + etcdctl v3)
RUN printf 'export ETCDCTL_API=3\nalias k=kubectl\nsource /usr/share/bash-completion/bash_completion 2>/dev/null || true\nsource <(kubectl completion bash)\ncomplete -o default -F __start_kubectl k\ncd /opt/course 2>/dev/null || true\n' >> /root/.bashrc \
    && mkdir -p /opt/course /opt/backup /var/lib

COPY --from=build /kf-server /usr/local/bin/kf-server
COPY --from=ui-build /src/web/dist /app/web/dist
COPY deploy/server/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh
EXPOSE 8090
ENTRYPOINT ["/entrypoint.sh"]
