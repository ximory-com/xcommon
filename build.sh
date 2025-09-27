#!/usr/bin/env bash
set -euo pipefail

APP=xcommon
PKG=./cmd/xcommon
OUT_LOCAL=bin
OUT_DIST=dist

# ──────────────────────────────
# 版本信息（从 git 获取，失败则回退）
# ──────────────────────────────
VERSION="${VERSION:-$(git describe --tags --always 2>/dev/null || echo dev)}"
COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo 0000000)}"
BUILDTIME="${BUILDTIME:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"

# ldflags 注入版本号
LDFLAGS=${LDFLAGS:-"-s -w -buildid= -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildTime=${BUILDTIME}"}

# ──────────────────────────────
# 平台矩阵（仅在 ALL=1 时启用）
# ──────────────────────────────
MATRIX=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
  "windows/arm64"
)

echo "==> building ${APP} ${VERSION} (${COMMIT}) at ${BUILDTIME}"

if [[ "${ALL:-}" == "1" ]]; then
  # ────────────── CI/CD 模式 ──────────────
  rm -rf "${OUT_DIST}"
  mkdir -p "${OUT_DIST}"

  for triple in "${MATRIX[@]}"; do
    GOOS="${triple%%/*}"
    GOARCH="${triple##*/}"
    EXT=""
    [ "${GOOS}" = "windows" ] && EXT=".exe"

    BIN="${OUT_DIST}/${APP}_${GOOS}_${GOARCH}${EXT}"
    echo " -> ${GOOS}/${GOARCH}"
    CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
      go build -trimpath -ldflags "${LDFLAGS}" -o "${BIN}" "${PKG}"

    # 打包
    ARCHIVE="${BIN%$EXT}.tar.gz"
    tar -C "${OUT_DIST}" -czf "${ARCHIVE}" "$(basename "${BIN}")"
    rm -f "${BIN}" # 只保留打包产物
  done

  # 生成校验和
  (cd "${OUT_DIST}" && sha256sum * > SHA256SUMS)

  echo "==> done. release artifacts in ${OUT_DIST}/"

else
  # ────────────── 本地调试模式 ──────────────
  rm -rf "${OUT_LOCAL}"
  mkdir -p "${OUT_LOCAL}"

  GOOS=$(go env GOOS)
  GOARCH=$(go env GOARCH)
  EXT=""
  [ "${GOOS}" = "windows" ] && EXT=".exe"

  BIN="${OUT_LOCAL}/${APP}${EXT}"
  echo " -> local ${GOOS}/${GOARCH}"
  CGO_ENABLED=0 go build -trimpath -ldflags "${LDFLAGS}" -o "${BIN}" "${PKG}"

  echo "==> done. binary in ${OUT_LOCAL}/"
  "${BIN}" -v || true
fi