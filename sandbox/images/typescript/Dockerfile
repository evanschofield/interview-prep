FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS runner
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download golang.org/x/sys
COPY sandbox/protocol ./sandbox/protocol
COPY sandbox/runner ./sandbox/runner
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /runner ./sandbox/runner

FROM node:24-trixie-slim@sha256:fc3d17e5f2086c620cceb5410af6a7b1e44e6e3079865fbd991101784c896fe6 AS node
WORKDIR /opt/sandbox
COPY sandbox/images/typescript/package.json sandbox/images/typescript/package-lock.json ./
# The compiler is a native binary next to its library files. The rest of the package is an API that nothing here uses.
RUN npm ci --ignore-scripts --no-audit --no-fund \
 && mv node_modules/@typescript/typescript-linux-*/lib /opt/tsc \
 && rm -rf node_modules/typescript node_modules/@typescript node_modules/.bin \
 && mkdir /libs && cp -L $(ldd /usr/local/bin/node | awk '/libstdc|libgcc_s|libatomic/ { print $3 }') /libs/ \
 && mkdir /status.d && for p in libstdc++6 libgcc-s1 libatomic1; do dpkg -s "$p" > "/status.d/$p" || rm "/status.d/$p"; done

FROM debian:trixie-slim@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979
COPY --from=node /libs/ /usr/local/lib/
# The package records let a scanner see the copied libraries.
COPY --from=node /status.d/ /var/lib/dpkg/status.d/
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /opt/tsc /opt/tsc
COPY --from=node /opt/sandbox/node_modules /opt/sandbox/node_modules
RUN ldconfig && ln -s /opt/tsc/tsc /usr/local/bin/tsc && node --version && tsc --version
COPY sandbox/images/typescript/stdio.cjs /opt/sandbox/stdio.cjs
COPY --from=runner /runner /usr/local/bin/runner
USER 65532:65532
WORKDIR /work
ENTRYPOINT ["/usr/local/bin/runner"]
