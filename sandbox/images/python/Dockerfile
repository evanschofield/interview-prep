FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS runner
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download golang.org/x/sys
COPY sandbox/protocol ./sandbox/protocol
COPY sandbox/runner ./sandbox/runner
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /runner ./sandbox/runner

FROM python:3.14-slim-trixie@sha256:6d1ef73b35eb9aa9e2e268517bc82e2e8ec7a74dbac397b46c70b020331084d0
COPY sandbox/images/python/check.py /opt/sandbox/check.py
COPY --from=runner /runner /usr/local/bin/runner
USER 65532:65532
WORKDIR /work
ENTRYPOINT ["/usr/local/bin/runner"]
