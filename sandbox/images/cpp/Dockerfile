FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS runner
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download golang.org/x/sys
COPY sandbox/protocol ./sandbox/protocol
COPY sandbox/runner ./sandbox/runner
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /runner ./sandbox/runner

# The official image has every GCC language and is over a gigabyte. This stage picks what C++ needs. Everything comes
# from the pinned image, so the result doesn't depend on a package mirror. The package records in status.d let a scanner
# see what was copied.
FROM gcc:15-trixie@sha256:3a120d6c620cdd4d7d7a1e431383f78b33ceba3750b181343309219504f12bab AS gcc
RUN set -eu; mkdir /root-fs; cd /; \
    { dpkg-query -W -f '${db:Status-Abbrev} ${binary:Package}\n' 'binutils*' 'libbinutils*' 'libctf*' 'libgprofng*' 'libsframe*' 'libjansson4*' \
        'zlib1g' 'libzstd1' 'libc6' 'libc6-dev' 'libc-dev-bin' 'linux-libc-dev' 'libcrypt-dev' 'libgmp10' 'libmpfr6' 'libmpc3' \
        'libisl23' 2>/dev/null || true; } | awk '/^ii/ { print $2 }' > /tmp/packages; test -s /tmp/packages; \
    mkdir -p /root-fs/var/lib/dpkg/status.d; \
    while read -r p; do dpkg -s "$p" > "/root-fs/var/lib/dpkg/status.d/${p%%:*}"; done < /tmp/packages; \
    xargs dpkg -L < /tmp/packages \
      | sort -u | grep -vE '^/usr/share/(doc|man|locale|info|lintian)' \
      | while read -r f; do if [ -L "$f" ] || [ -f "$f" ]; then echo "$f"; fi; done > /tmp/files; \
    v="$(basename "$(dirname "$(g++ -print-libgcc-file-name)")")"; \
    find /usr/local/bin/g++ /usr/local/include/c++ /usr/local/lib/gcc /usr/local/libexec/gcc /usr/local/lib64 /etc/ld.so.conf.d \
      \( -type f -o -type l \) \
      ! -name 'cc1' ! -name 'cc1obj*' ! -name 'f951' ! -name 'go1' ! -name 'd21' ! -name 'gnat1' ! -name 'crab1' ! -name 'cobol1' \
      ! -name 'lto1' ! -name 'lto-wrapper' ! -name 'g++-mapper-server' ! -name 'vet' ! -name 'cgo' ! -name 'buildid' ! -name 'test2json' \
      ! -name 'libgfortran*' ! -name 'libgo.*' ! -name 'libgobegin*' ! -name 'libgolibbegin*' ! -name 'libgphobos*' ! -name 'libgdruntime*' \
      ! -name 'libasan*' ! -name 'libtsan*' ! -name 'liblsan*' ! -name 'libhwasan*' ! -name 'libubsan*' ! -name 'libobjc*' ! -name 'libgcobol*' \
      ! -path '*/plugin/*' ! -path '*/finclude/*' ! -path '*/go/*' ! -name 'libcaf*' ! -name 'libgccjit*' ! -name 'libgm2*' ! -path '*/m2/*' \
      >> /tmp/files; \
    tar -cf - -T /tmp/files | tar -xf - -C /root-fs; echo "GCC $v"

FROM debian:trixie-slim@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979
COPY --from=gcc /root-fs /
COPY sandbox/images/cpp/prelude.hpp /opt/sandbox/prelude.hpp
# The precompiled header saves several seconds per submission. Its flags must match those in sandbox/runner/plan.go.
RUN ldconfig && g++ -std=c++23 -O2 -g1 -D_GLIBCXX_ASSERTIONS -w -o /opt/sandbox/prelude.hpp.gch /opt/sandbox/prelude.hpp
COPY --from=runner /runner /usr/local/bin/runner
USER 65532:65532
WORKDIR /work
ENTRYPOINT ["/usr/local/bin/runner"]
