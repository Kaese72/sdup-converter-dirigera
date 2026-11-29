# syntax=docker/dockerfile:1
# Build
# Go version: keep in sync with the `go` directive in go.mod and setup-go in
# .github/workflows/image-build-and-publish.yml. Bumping device-store can raise
# the go directive (v0.0.70 requires 1.26).
FROM --platform=$BUILDPLATFORM docker.io/golang:1.26-alpine AS builder
ARG TARGETOS TARGETARCH
WORKDIR /workspace
COPY . .
# We must run with CGO_ENABLED=0 because otherwise the alpine container wont be able to launch it unless we install more packages
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o sdup-converter-dirigera

# Deployment
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /workspace/sdup-converter-dirigera ./
EXPOSE 8080
CMD ["./sdup-converter-dirigera"]
