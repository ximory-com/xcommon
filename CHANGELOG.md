## v0.1.0 - 2025-09-27

- chore: init repo (c7e3007)

---
# Changelog

All notable changes to this project will be documented in this file.
This project adheres to [Semantic Versioning](https://semver.org/) and follows a simplified "Keep a Changelog" style.

项目的所有重要变更都会记录在本文件中。
本项目遵循 [语义化版本](https://semver.org/lang/zh-CN/) 并参考简化的 Keep a Changelog 规范。

---

## v0.1.0 — 2025-09-27

### 🚀 Baseline Release / 基线版本

- Initial baseline of **xcommon** as a lightweight common library for Go projects.  
  将 **xcommon** 作为 Go 项目的轻量级公共库进行首次基线发布。

### 📦 Core Modules / 核心模块
- `cli` — CLI standard: help/version/json/lang（多语言）
- `i18n` — Built-in zh/en with YAML overrides（内置中英，支持外部 YAML 覆盖）
- `log` — Unified logging wrapper based on slog（统一日志封装）
- `cfg` — Cross-platform config path discovery（配置路径发现）
- `errors` — Error codes & helpers（错误码与处理）
- `util` — Common utilities: path/string/time/env（通用工具）
- `httphelp` — Health/Ready probe handlers（健康/就绪探针）
- `syshelp` — Graceful shutdown via OS signals（优雅退出）
- `timex` — Time & timestamp utils: timezone/format/convert（时间与时间戳工具）

### 🧩 Extras
- `fsx` — File system helpers: atomic write / lock / walk / hash / zip / temp
- `codec` — JSON/YAML codecs with atomic write & embed FS support

### 🛠️ CLI Demo
- `cmd/xcommon` demo application with subcommands:
  - `demo` (cli/i18n/log/cfg/fsx/codec/http)
  - `time` (`now`, `parse`)
  - `ts` (`now`, `to`, `from`)

### 📚 Docs
- Added bilingual **README.md** (EN/中文).  
  增加了双语 **README.md**，涵盖安装、结构与快速上手。

---

### Notes / 说明
- i18n 内置词典通过 `go:embed` 打包（`pkg/i18n/locales/*.yaml`），并支持以下路径的外部覆盖：
  `$XCFG_HOME/xcommon/i18n`、`$XDG_CONFIG_HOME/xcommon/i18n`、`$UserConfigDir/xcommon/i18n`。
- 推荐以 `release.sh` 执行提交、打 tag 与推送（包含 preflight 构建检查与 CHANGELOG 自动更新）。
