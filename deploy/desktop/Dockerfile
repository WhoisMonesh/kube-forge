FROM golang:1.26-alpine AS opener
ARG HTTP_PROXY=""
ARG HTTPS_PROXY=""
ARG NO_PROXY=""
ARG http_proxy=""
ARG https_proxy=""
ARG no_proxy=""
WORKDIR /src
COPY go.mod ./
COPY cmd/kf-opener ./cmd/kf-opener
RUN CGO_ENABLED=0 go build -o /out/kf-opener ./cmd/kf-opener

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
      xfce4 xfce4-terminal xfce4-session dbus-x11 \
      tigervnc-standalone-server novnc websockify \
      firefox-esr \
      openssh-client curl jq vim nano less openssl ca-certificates procps \
      bash-completion dnsutils iputils-ping netcat-openbsd git tar gzip \
    && rm -rf /var/lib/apt/lists/*

# Trust any optional corporate/VPN CA certificates placed in deploy/certs/
COPY deploy/certs/ /tmp/kf-extra-certs/
RUN find /tmp/kf-extra-certs -type f \( -name '*.crt' -o -name '*.pem' \) -exec sh -c \
      'cp "$1" "/usr/local/share/ca-certificates/$(basename "${1%.pem}").crt"' _ {} \; \
    && update-ca-certificates \
    && rm -rf /tmp/kf-extra-certs

# Full CKA / CKAD / CKS CLI toolset inside the VNC desktop terminal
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

RUN ARCH=$(dpkg --print-architecture) \
    && INSEC="" \
    && if [ "$KF_CURL_INSECURE" = "1" ]; then INSEC="-k"; fi \
    && TVER=v0.77.0 \
    && case "$ARCH" in amd64) TARCH=64bit ;; arm64) TARCH=ARM64 ;; esac \
    && curl $INSEC -fsSL --connect-timeout 15 --retry 10 --retry-all-errors --retry-delay 2 \
       "https://github.com/aquasecurity/trivy/releases/download/${TVER}/trivy_${TVER#v}_Linux-${TARCH}.tar.gz" \
       | tar xz -C /usr/local/bin trivy \
    && chmod +x /usr/local/bin/trivy

# Lock Firefox ESR to kube-forge's allow+deny documentation proxy (kf-proxy:3128)
COPY deploy/desktop/policies.json /etc/firefox-esr/policies/policies.json
COPY deploy/desktop/policies.json /usr/lib/firefox-esr/distribution/policies.json

RUN useradd -m -s /bin/bash candidate \
    && printf 'export ETCDCTL_API=3\nalias k=kubectl\nsource /usr/share/bash-completion/bash_completion 2>/dev/null || true\nsource <(kubectl completion bash)\ncomplete -o default -F __start_kubectl k\nexport KUBECONFIG=/opt/course/.kubeconfig\ncd /opt/course 2>/dev/null || true\n' >> /home/candidate/.bashrc \
    && mkdir -p /home/candidate/Desktop /home/candidate/.config/autostart /opt/course /opt/backup \
    && chown -R candidate:candidate /home/candidate /opt/course /opt/backup

COPY --from=opener /out/kf-opener /usr/local/bin/kf-opener
COPY deploy/desktop/terminal.desktop /home/candidate/.config/autostart/terminal.desktop
COPY deploy/desktop/docs.desktop /home/candidate/Desktop/docs.desktop
COPY deploy/desktop/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh /usr/local/bin/kf-opener && chown -R candidate:candidate /home/candidate/.config /home/candidate/Desktop

EXPOSE 6080 6081
ENTRYPOINT ["/entrypoint.sh"]
