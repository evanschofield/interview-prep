#!/usr/bin/env bash
# Installs the pinned developer tools into .tools/ of the main checkout. Changes nothing outside that folder.
# Works on Linux, macOS and Windows (Git Bash). Then run `. scripts/dev-env.sh` to put the tools on PATH.
set -euo pipefail

GO=1.27.5 UV=0.14.0 JUST=1.60.0 GOLANGCI=2.16.0 GITLEAKS=8.30.1 SQLC=1.32.0
GITHUB=https://github.com

die() { printf 'Error: %s\n' "$*" >&2; exit 1; }

# Prints "tool version url sha256" for one platform. A new version needs new checksums from its release page.
manifest() {
  case "$1" in
    linux-amd64) cat <<LIST ;;
go $GO https://go.dev/dl/go$GO.linux-amd64.tar.gz 174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
uv $UV $GITHUB/astral-sh/uv/releases/download/$UV/uv-x86_64-unknown-linux-gnu.tar.gz 5ef099434875a9c9178db4c6d058b829f9b0619aaf9258ee38dec848acc216b9
just $JUST $GITHUB/casey/just/releases/download/$JUST/just-$JUST-x86_64-unknown-linux-musl.tar.gz c8f0c3c43a4ad4061857a491dce23427f2828f24cff2ebb6dd8d8024ba79a131
golangci-lint $GOLANGCI $GITHUB/golangci/golangci-lint/releases/download/v$GOLANGCI/golangci-lint-$GOLANGCI-linux-amd64.tar.gz 9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758
gitleaks $GITLEAKS $GITHUB/gitleaks/gitleaks/releases/download/v$GITLEAKS/gitleaks_${GITLEAKS}_linux_x64.tar.gz 551f6fc83ea457d62a0d98237cbad105af8d557003051f41f3e7ca7b3f2470eb
sqlc $SQLC $GITHUB/sqlc-dev/sqlc/releases/download/v$SQLC/sqlc_${SQLC}_linux_amd64.tar.gz 5e7d5d0b13627b92b57f742a7ffeec3bcbf55ffbd99d7df3b70db4a38546fd91
LIST
    linux-arm64) cat <<LIST ;;
go $GO https://go.dev/dl/go$GO.linux-arm64.tar.gz 6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb
uv $UV $GITHUB/astral-sh/uv/releases/download/$UV/uv-aarch64-unknown-linux-gnu.tar.gz 8c02faed8eca1fba99194a9ee56c4795ff78d894bb28559cc2898257d7a88fef
just $JUST $GITHUB/casey/just/releases/download/$JUST/just-$JUST-aarch64-unknown-linux-musl.tar.gz 0f87f3faa0b6de4316e75e599543d9011476299702015191ad085870466125ca
golangci-lint $GOLANGCI $GITHUB/golangci/golangci-lint/releases/download/v$GOLANGCI/golangci-lint-$GOLANGCI-linux-arm64.tar.gz 528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066
gitleaks $GITLEAKS $GITHUB/gitleaks/gitleaks/releases/download/v$GITLEAKS/gitleaks_${GITLEAKS}_linux_arm64.tar.gz e4a487ee7ccd7d3a7f7ec08657610aa3606637dab924210b3aee62570fb4b080
sqlc $SQLC $GITHUB/sqlc-dev/sqlc/releases/download/v$SQLC/sqlc_${SQLC}_linux_arm64.tar.gz ee7d51e5c61fe5dc8a55d86b783c5bc4a9a9f6537c0222380221fb9c51825c5b
LIST
    darwin-arm64) cat <<LIST ;;
go $GO https://go.dev/dl/go$GO.darwin-arm64.tar.gz fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0
uv $UV $GITHUB/astral-sh/uv/releases/download/$UV/uv-aarch64-apple-darwin.tar.gz 9f29a3f22aff771cb5695eb5e3f77e359177e6d09ea0278b0aa3928ec6b63fb1
just $JUST $GITHUB/casey/just/releases/download/$JUST/just-$JUST-aarch64-apple-darwin.tar.gz e106705404a9d8a6309378437503bc32d5e81c60afb194996ea8079f0936debd
golangci-lint $GOLANGCI $GITHUB/golangci/golangci-lint/releases/download/v$GOLANGCI/golangci-lint-$GOLANGCI-darwin-arm64.tar.gz 8f3104e0d219eab74e020263cc3b7a19f5b8868bbf4778ccce2eaaa86bfe5bcf
gitleaks $GITLEAKS $GITHUB/gitleaks/gitleaks/releases/download/v$GITLEAKS/gitleaks_${GITLEAKS}_darwin_arm64.tar.gz b40ab0ae55c505963e365f271a8d3846efbc170aa17f2607f13df610a9aeb6a5
sqlc $SQLC $GITHUB/sqlc-dev/sqlc/releases/download/v$SQLC/sqlc_${SQLC}_darwin_arm64.tar.gz 24aaddc2fc89f51d041d124b2a11941b88b66ddec31360d616b2b8112c1f2f88
LIST
    darwin-amd64) cat <<LIST ;;
go $GO https://go.dev/dl/go$GO.darwin-amd64.tar.gz 830cfc7aa9cac957f03908131bee2a0e0e5d5b22f1596e2b5dcdd8740e1ee597
uv $UV $GITHUB/astral-sh/uv/releases/download/$UV/uv-x86_64-apple-darwin.tar.gz 07fdb9ee2c47f75a690aa112499a47795d16f4d4c6003e1fb039d129a7f75f45
just $JUST $GITHUB/casey/just/releases/download/$JUST/just-$JUST-x86_64-apple-darwin.tar.gz b6eb1eac785f2cde6257b5414848e45402151b491ca1fa18db622c7c8554eb77
golangci-lint $GOLANGCI $GITHUB/golangci/golangci-lint/releases/download/v$GOLANGCI/golangci-lint-$GOLANGCI-darwin-amd64.tar.gz 7710ab59de86192b35ec8426689c2f872a76ee4bd9bb32d1b5250a46bcdbe073
gitleaks $GITLEAKS $GITHUB/gitleaks/gitleaks/releases/download/v$GITLEAKS/gitleaks_${GITLEAKS}_darwin_x64.tar.gz dfe101a4db2255fc85120ac7f3d25e4342c3c20cf749f2c20a18081af1952709
sqlc $SQLC $GITHUB/sqlc-dev/sqlc/releases/download/v$SQLC/sqlc_${SQLC}_darwin_amd64.tar.gz 55161761d83de672a0ab072073c0957747dcc17ed69d6e9f696ab2c42a93d597
LIST
    windows-amd64) cat <<LIST ;;
go $GO https://go.dev/dl/go$GO.windows-amd64.zip d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847
uv $UV $GITHUB/astral-sh/uv/releases/download/$UV/uv-x86_64-pc-windows-msvc.zip 4599e5fcab7f4eb1c1524c2ead0a95f825971b5d32015cdc22477193b4b7e27f
just $JUST $GITHUB/casey/just/releases/download/$JUST/just-$JUST-x86_64-pc-windows-msvc.zip a23fd42ff359286f4e5144c95d577c5dcda5f8ad4087c0c57ed03178c71adec0
golangci-lint $GOLANGCI $GITHUB/golangci/golangci-lint/releases/download/v$GOLANGCI/golangci-lint-$GOLANGCI-windows-amd64.zip 56481aba18cd0c47d93598c85e369090375e83c0ee1da0b4e08f381d6cec8219
gitleaks $GITLEAKS $GITHUB/gitleaks/gitleaks/releases/download/v$GITLEAKS/gitleaks_${GITLEAKS}_windows_x64.zip d29144deff3a68aa93ced33dddf84b7fdc26070add4aa0f4513094c8332afc4e
sqlc $SQLC $GITHUB/sqlc-dev/sqlc/releases/download/v$SQLC/sqlc_${SQLC}_windows_amd64.zip 18cd7fc354f8c46fd0a2d1c66c13747793237c3788984706394a2233696bfc57
LIST
    *) die "There are no pinned tools for $1." ;;
  esac
}

platform() {
  local os arch
  case "$(uname -s)" in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    MINGW* | MSYS*) os=windows ;;
    *) os="$(uname -s)" ;;
  esac
  case "$(uname -m)" in
    x86_64 | amd64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *) arch="$(uname -m)" ;;
  esac
  echo "$os-$arch"
}

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum <"$1"; else shasum -a 256 <"$1"; fi | cut -d ' ' -f 1
}

unpack() {
  case "$1" in
    *.zip)
      if command -v unzip >/dev/null 2>&1; then unzip -q "$1" -d "$2"; else "$SYSTEMROOT/System32/tar.exe" -xf "$(cygpath -w "$1")" -C "$(cygpath -w "$2")"; fi
      ;;
    *) tar -xzf "$1" -C "$2" ;;
  esac
}

install_tool() {
  local tool="$1" version="$2" url="$3" sha256="$4" stamp="$TOOLS/.versions/$1" work="$TOOLS/dl/$1" archive file
  if [ "$(cat "$stamp" 2>/dev/null)" = "$version" ]; then
    printf '%-14s %s is already installed\n' "$tool" "$version"
    return
  fi
  printf '%-14s installing %s\n' "$tool" "$version"
  rm -rf "$work"
  mkdir -p "$work/files"
  archive="$work/${url##*/}"
  curl --fail --location --silent --show-error --retry 3 --output "$archive" "$url"
  [ "$(sha256_of "$archive")" = "$sha256" ] || { rm -rf "$work"; die "The checksum of $url doesn't match."; }
  unpack "$archive" "$work/files"
  if [ "$tool" = go ]; then
    rm -rf "$TOOLS/go"
    mv "$work/files/go" "$TOOLS/go"
  else
    # Archives differ in layout. uv also contains uvx.
    find "$work/files" -type f \( -name "$tool" -o -name "$tool.exe" -o -name "${tool}x" -o -name "${tool}x.exe" \) |
      while IFS= read -r file; do
        chmod +x "$file"
        mv -f "$file" "$TOOLS/bin/"
      done
    [ -e "$TOOLS/bin/$tool" ] || [ -e "$TOOLS/bin/$tool.exe" ] || die "$tool isn't in $url."
  fi
  rm -rf "$work"
  echo "$version" >"$stamp"
}

main() {
  local list tool version url sha256
  case "${1:-}" in
    '') TOOLS="$(cd "$(git -C "$(dirname "${BASH_SOURCE[0]}")" rev-parse --path-format=absolute --git-common-dir)/.." && pwd)/.tools" ;;
    --dir) [ -n "${2:-}" ] || die "--dir needs a folder."; mkdir -p "$2"; TOOLS="$(cd "$2" && pwd)" ;;
    *) echo "Usage: scripts/dev-tools.sh [--dir FOLDER]"; [ "$1" = --help ] || exit 2; exit 0 ;;
  esac
  list="$(manifest "$(platform)")"
  mkdir -p "$TOOLS/bin" "$TOOLS/dl" "$TOOLS/.versions"
  while read -r tool version url sha256; do
    install_tool "$tool" "$version" "$url" "$sha256" </dev/null
  done <<<"$list"
  echo "The tools are in $TOOLS."
}

if [ "${BASH_SOURCE[0]}" = "$0" ]; then main "$@"; fi
