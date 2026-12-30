# syntax=docker/dockerfile:1.20@sha256:26147acbda4f14c5add9946e2fd2ed543fc402884fd75146bd342a7f6271dc1d
# Builds the server with the frontend embedded. The context is the repository root.

FROM node:24-trixie-slim@sha256:fc3d17e5f2086c620cceb5410af6a7b1e44e6e3079865fbd991101784c896fe6 AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
# The build reads the product name and the text of the About page from the repository root.
COPY ATTRIBUTION.md /src/
COPY config/app.json /src/config/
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
COPY sandbox/protocol/ sandbox/protocol/
COPY backend/ backend/
COPY --from=frontend /src/frontend/dist/ backend/internal/web/static/
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/server ./backend/cmd/server
# The final image has no shell, curl or chown, so the health check and setup need their own program.
COPY <<'GO' /helper/main.go
package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func main() {
	switch os.Args[1] {
	case "health": // URL
		response, err := (&http.Client{Timeout: 4 * time.Second}).Get(os.Args[2])
		if err != nil || response.StatusCode != http.StatusOK {
			os.Exit(1)
		}
	case "chown": // UID GID FOLDER
		uid, err := strconv.Atoi(os.Args[2])
		check(err)
		gid, err := strconv.Atoi(os.Args[3])
		check(err)
		check(filepath.WalkDir(os.Args[4], func(path string, _ fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			return os.Lchown(path, uid, gid)
		}))
	default:
		log.Fatal("unknown command")
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
GO
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/helper /helper/main.go
RUN mkdir -p /out/data

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG APP_UID=65532
ARG APP_GID=65532
WORKDIR /app
COPY --from=server /out/server /out/helper /
COPY config/ config/
COPY content/ content/
# A new volume takes its owner from this folder.
COPY --from=server --chown=${APP_UID}:${APP_GID} /out/data/ /data/
USER ${APP_UID}:${APP_GID}
EXPOSE 8080
ENTRYPOINT ["/server"]
