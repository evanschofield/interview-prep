# syntax=docker/dockerfile:1.20@sha256:26147acbda4f14c5add9946e2fd2ed543fc402884fd75146bd342a7f6271dc1d
# Builds the server with the frontend embedded. The context is the repository root.

FROM node:24-trixie-slim@sha256:fc3d17e5f2086c620cceb5410af6a7b1e44e6e3079865fbd991101784c896fe6 AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
# The build reads the product name from here.
COPY config/app.json /src/config/app.json
COPY frontend/ ./
RUN npm run build

FROM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS server
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY api/ api/
COPY config/ config/
COPY schemas/ schemas/
COPY internal/ internal/
COPY backend/ backend/
COPY --from=frontend /src/frontend/dist/ backend/internal/web/dist/
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/server ./backend/cmd/server
# The final image has no shell or curl, so the health check needs its own program.
COPY <<'GO' /healthcheck/main.go
package main

import (
	"net/http"
	"os"
	"time"
)

func main() {
	response, err := (&http.Client{Timeout: 4 * time.Second}).Get(os.Args[1])
	if err != nil || response.StatusCode != http.StatusOK {
		os.Exit(1)
	}
}
GO
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/healthcheck /healthcheck/main.go
RUN mkdir -p /out/data

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG APP_UID=65532
ARG APP_GID=65532
WORKDIR /app
COPY --from=server /out/server /out/healthcheck /
COPY config/ config/
COPY content/ content/
# A new volume takes its owner from this folder.
COPY --from=server --chown=${APP_UID}:${APP_GID} /out/data/ /data/
USER ${APP_UID}:${APP_GID}
EXPOSE 8080
ENTRYPOINT ["/server"]
