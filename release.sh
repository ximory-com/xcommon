#!/usr/bin/env bash
# release.sh — create a baseline release commit & tag, then push with CHANGELOG update
# Usage:
#   ./release.sh v0.1.0

set -euo pipefail

REMOTE="${REMOTE:-origin}"
BRANCH="${BRANCH:-$(git rev-parse --abbrev-ref HEAD)}"

VERSION="${1:-}"
if [[ -z "${VERSION}" ]]; then
  echo "❌ 请提供版本号：例如 ./release.sh v0.1.0"
  exit 1
fi

if [[ ! "${VERSION}" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "❌ 版本号不合法：${VERSION} ；需要形如 v0.1.0"
  exit 1
fi

git rev-parse --git-dir >/dev/null 2>&1 || {
  echo "❌ 当前目录不是 Git 仓库"
  exit 1
}

git fetch --tags "${REMOTE}" --quiet || true

if git show-ref --tags --quiet --verify "refs/tags/${VERSION}"; then
  echo "❌ 本地已存在 tag ${VERSION}"
  exit 1
fi
if git ls-remote --tags "${REMOTE}" "refs/tags/${VERSION}" | grep -q .; then
  echo "❌ 远程 ${REMOTE} 已存在 tag ${VERSION}"
  exit 1
fi

# ---- Preflight build check ----
echo "🔍 正在执行 preflight 编译检查…"
if go build ./...; then
  echo "✅ go build 成功"
else
  echo "❌ go build 失败，终止发布"
  exit 1
fi

# ---- Generate changelog section ----
echo "📝 生成 CHANGELOG..."
LAST_TAG=$(git describe --tags --abbrev=0 2>/dev/null || echo "")
DATE=$(date +"%Y-%m-%d")

if [[ -n "$LAST_TAG" ]]; then
  GIT_LOG_RANGE="${LAST_TAG}..HEAD"
else
  GIT_LOG_RANGE="HEAD"
fi

CHANGES=$(git log --pretty=format:"- %s (%h)" $GIT_LOG_RANGE)

CHANGELOG_ENTRY=$(cat <<EOF
## ${VERSION} - ${DATE}

${CHANGES}

---
EOF
)

# prepend to CHANGELOG.md
if [[ -f CHANGELOG.md ]]; then
  echo -e "${CHANGELOG_ENTRY}\n$(cat CHANGELOG.md)" > CHANGELOG.md
else
  echo -e "# Changelog\n\n${CHANGELOG_ENTRY}" > CHANGELOG.md
fi

git add CHANGELOG.md

# ---- Commit if changes exist ----
if ! git diff --quiet || ! git diff --cached --quiet; then
  echo "📝 检测到改动，准备提交…"
  git add -A
  COMMIT_MSG=$(cat <<EOF
feat: release ${VERSION} 🎉

🌱 xcommon baseline ${VERSION}
- Core: cli, i18n, log, cfg, errors, util, httphelp, syshelp, timex
- Extras: fsx, codec
- demo CLI under cmd/xcommon
- bilingual README

🌱 xcommon 基线版本 ${VERSION}
- 核心：cli, i18n, log, cfg, errors, util, httphelp, syshelp, timex
- 扩展：fsx, codec
- 演示 CLI：cmd/xcommon
- 双语 README

Changelog 已更新。
EOF
)
  git commit -m "${COMMIT_MSG}"
else
  echo "ℹ️ 工作区无改动，跳过 commit。"
fi

# ---- Create annotated tag ----
TAG_MSG=$(cat <<EOF
xcommon ${VERSION}

Baseline release / 基线版本
- Core: cli, i18n, log, cfg, errors, util, httphelp, syshelp, timex
- Extras: fsx, codec
EOF
)
git tag -a "${VERSION}" -m "${TAG_MSG}"

# ---- Push branch & tag ----
echo "⬆️  推送分支 ${BRANCH} 到 ${REMOTE}…"
if git rev-parse --abbrev-ref --symbolic-full-name @{u} >/dev/null 2>&1; then
  git push "${REMOTE}" "${BRANCH}"
else
  git push -u "${REMOTE}" "${BRANCH}"
fi

echo "🏷️  推送 tag ${VERSION} 到 ${REMOTE}…"
git push "${REMOTE}" "${VERSION}"

echo "✅ 发布完成：${VERSION}"