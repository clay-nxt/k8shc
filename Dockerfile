FROM cgr.dev/chainguard/go:latest AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 go build -ldflags "-X main.version=${VERSION}" -o /out/k8shc .

# Minimal Wolfi runtime. Note: EKS kubeconfigs authenticate via the aws CLI
# exec plugin, which this image does not include. For EKS clusters either
# mount a kubeconfig with a static token, or swap the runtime stage for:
#   FROM cgr.dev/chainguard/wolfi-base:latest
#   RUN apk add --no-cache aws-cli-v2
FROM cgr.dev/chainguard/static:latest

COPY --from=builder /out/k8shc /usr/local/bin/k8shc

ENV HOME=/home/nonroot
ENV KUBECONFIG=/home/nonroot/.kube/config

ENTRYPOINT ["/usr/local/bin/k8shc"]
