FROM golang:1.26-alpine AS build
ARG HTTP_PROXY=""
ARG HTTPS_PROXY=""
ARG NO_PROXY=""
ARG http_proxy=""
ARG https_proxy=""
ARG no_proxy=""
WORKDIR /src
COPY go.mod ./
COPY cmd/kf-proxy ./cmd/kf-proxy
COPY internal/docsproxy ./internal/docsproxy
RUN CGO_ENABLED=0 go build -o /kf-proxy ./cmd/kf-proxy

FROM alpine:3.21
COPY --from=build /kf-proxy /usr/local/bin/kf-proxy
EXPOSE 3128
ENTRYPOINT ["/usr/local/bin/kf-proxy"]
