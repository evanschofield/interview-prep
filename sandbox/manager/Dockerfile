FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS build
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download golang.org/x/sys
COPY sandbox ./sandbox
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /sandbox-manager ./sandbox/manager

# The process runs as root because the Docker socket belongs to root on every platform. Access to the socket is
# equivalent to root in any case. Compose must drop all capabilities and make the file system read-only.
FROM scratch
COPY --from=build /sandbox-manager /sandbox-manager
EXPOSE 8090
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s CMD ["/sandbox-manager", "healthcheck"]
ENTRYPOINT ["/sandbox-manager"]
