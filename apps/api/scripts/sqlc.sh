#!/bin/sh
# Reproducible pinned sqlc runner for apps/api (Etappe 4.0).
# Usage: ./scripts/sqlc.sh compile | ./scripts/sqlc.sh generate | ./scripts/sqlc.sh version
set -eu

SQLC_VERSION="1.32.0"
EXPECTED="v${SQLC_VERSION}"
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
API_DIR=$(CDPATH= cd -- "${SCRIPT_DIR}/.." && pwd)
LOCAL_BIN="${API_DIR}/.tools/sqlc-${EXPECTED}"

check_bin() {
  bin="$1"
  if [ -x "$bin" ]; then
    got=$("$bin" version 2>/dev/null || true)
    if [ "$got" = "$EXPECTED" ]; then
      printf '%s\n' "$bin"
      return 0
    fi
  fi
  return 1
}

resolve_bin() {
  if [ -n "${SQLC_BIN:-}" ]; then
    if check_bin "$SQLC_BIN"; then return 0; fi
    echo "SQLC_BIN=${SQLC_BIN} does not match pinned version ${EXPECTED}" >&2
    return 1
  fi
  if check_bin "$LOCAL_BIN"; then return 0; fi
  if command -v sqlc >/dev/null 2>&1; then
    if check_bin "$(command -v sqlc)"; then return 0; fi
  fi
  if check_bin "/tmp/radix-sqlc-1.32/sqlc"; then return 0; fi

  os=$(uname -s | tr '[:upper:]' '[:lower:]')
  arch=$(uname -m)
  case "$arch" in
    x86_64) arch="amd64" ;;
    arm64|aarch64) arch="arm64" ;;
    *) echo "Unsupported architecture for pinned sqlc download: ${arch}" >&2; return 1 ;;
  esac
  case "${os}_${arch}" in
    darwin_arm64) sha="24aaddc2fc89f51d041d124b2a11941b88b66ddec31360d616b2b8112c1f2f88" ;;
    darwin_amd64|linux_amd64|linux_arm64) sha="" ;;
    *) echo "Unsupported OS/arch for pinned sqlc download: ${os}_${arch}" >&2; return 1 ;;
  esac

  url="https://github.com/sqlc-dev/sqlc/releases/download/${EXPECTED}/sqlc_${SQLC_VERSION}_${os}_${arch}.tar.gz"
  mkdir -p "${API_DIR}/.tools"
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  curl -fsSL "$url" -o "${tmp}/sqlc.tar.gz"
  if [ -n "$sha" ]; then
    got_sha=$(shasum -a 256 "${tmp}/sqlc.tar.gz" | awk '{print $1}')
    if [ "$got_sha" != "$sha" ]; then
      echo "Checksum mismatch for sqlc ${EXPECTED}: got ${got_sha}, want ${sha}" >&2
      return 1
    fi
  fi
  tar -xzf "${tmp}/sqlc.tar.gz" -C "$tmp" sqlc
  mv "${tmp}/sqlc" "$LOCAL_BIN"
  chmod +x "$LOCAL_BIN"
  check_bin "$LOCAL_BIN"
}

BIN=$(resolve_bin)
cd "$API_DIR"
exec "$BIN" "$@"
