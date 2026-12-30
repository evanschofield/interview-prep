FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS runner
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download golang.org/x/sys
COPY sandbox/protocol ./sandbox/protocol
COPY sandbox/runner ./sandbox/runner
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /runner ./sandbox/runner

# A trimmed JDK with only the modules that solutions and lessons need. It is a fifth of the full size.
FROM eclipse-temurin:25-jdk-noble@sha256:4b8048a40721206a8880e8cd3a6a699fb3d94be4afb5c8ff587bbd8b303149a1 AS jdk
RUN jlink --add-modules java.base,java.compiler,java.logging,jdk.compiler --strip-debug --no-man-pages --no-header-files \
      --generate-cds-archive --output /opt/jdk

FROM debian:trixie-slim@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979
COPY --from=jdk /opt/jdk /opt/java
ENV JAVA_HOME=/opt/java PATH=/opt/java/bin:/usr/local/bin:/usr/bin:/bin
# The ahead-of-time cache cuts javac's start to a third. Its JVM flags must match those in sandbox/runner/plan.go.
COPY sandbox/images/java/Train.java /tmp/train/Train.java
RUN mkdir -p /opt/sandbox \
 && javac -J-XX:AOTCacheOutput=/opt/sandbox/javac.aot -J-XX:+UseSerialGC -J-XX:TieredStopAtLevel=1 -J-XX:-UsePerfData \
      -J-Xmx512m -encoding UTF-8 -Xlint:none -nowarn -g -proc:none -d /tmp/train/out /tmp/train/Train.java \
 && test -s /opt/sandbox/javac.aot && chmod 0644 /opt/sandbox/javac.aot && rm -rf /tmp/train /tmp/hsperfdata*
COPY --from=runner /runner /usr/local/bin/runner
USER 65532:65532
WORKDIR /work
ENTRYPOINT ["/usr/local/bin/runner"]
