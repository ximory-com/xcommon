# 🌱 xcommon

🌱 **xcommon** — Lightweight common library for Go projects · Go 项目的轻量级公共库  

---

## ✧ Features 功能特性

### Core Modules 核心模块
- **cli** — CLI standard (version/help/json/lang) · 命令行规范（版本/帮助/JSON/语言）
- **i18n** — Built-in i18n dictionary (zh/en) with YAML overrides · 内置国际化字典（中/英，可 YAML 覆盖）
- **log** — Unified logging wrapper (slog-based) · 统一日志封装（基于 slog）
- **cfg** — Configuration path discovery · 配置路径发现（跨平台）
- **errors** — Error codes & handling · 错误码与统一错误处理
- **util** — Common utilities (path, string, time, env) · 常用工具函数（路径/字符串/时间/env）
- **httphelp** — HTTP health/readiness probes · 健康/就绪探针
- **syshelp** — Graceful shutdown via signals · 系统信号优雅退出
- **timex** — Time & timestamp utilities (timezone, conversion) · 时间与时间戳工具（时区转换、格式化）

### Extras (Optional) 扩展模块（可选）
- **fsx** — File system helpers: atomic write, lock, walk, hash, zip, temp  
  文件系统扩展：原子写、文件锁、遍历、哈希、压缩、临时文件
- **codec** — JSON/YAML codecs (atomic write, embed FS support)  
  编解码：JSON/YAML 读写（原子写、支持 embed FS）
- *(Planned)* dbx / redisx / wsx / httpx — Thin wrappers around common libraries  
  计划中：数据库、Redis、WebSocket、HTTP 的轻量封装

---

## ✧ Install 安装

```bash
# 使用 go work 本地开发时无需 go get
go get github.com/ximory-com/xcommon
# optional extras 可选扩展
go get github.com/ximory-com/xcommon/extras/fsx
go get github.com/ximory-com/xcommon/extras/codec
```

---

## ✧ Quick Start 快速上手

### CLI
```go
import "github.com/ximory-com/xcommon/pkg/cli"

func main() {
    cli.AppName = "demo"
    opts := cli.Options{}
    opts.BindFlags()
    if opts.HandleCommon() { return }
}
```

```bash
$ demo -h
$ demo -v
$ demo --lang=zh
```

### File System (fsx)
```go
import "github.com/ximory-com/xcommon/extras/fsx"

// Atomic write 原子写
_ = fsx.WriteFileAtomic("config.json", []byte(`{"ok":true}`), 0o644)

// Walk files 遍历文件
_ = fsx.Walk(".", fsx.WalkOpt{
    IncludeGlobs: []string{"**/*.go"},
    ExcludeGlobs: []string{".git/**","vendor/**"},
}, func(path string, d os.DirEntry) error {
    fmt.Println("found:", path)
    return nil
})
```

### Time & Timestamp (timex)
```go
import "github.com/ximory-com/xcommon/pkg/timex"

// Current time in CN
now := timex.NowIn("Asia/Shanghai")

// Parse US Eastern time string to China time
t, _ := timex.ParseIn("2025-09-27 10:00:00", "America/New_York")
cn := timex.InZone(t, "Asia/Shanghai")

// Timestamp conversions
ts := timex.ToTimestampMs(t)   // time -> ms
t2 := timex.FromTimestampMs(ts) // ms -> time
```

```bash
# CLI 用法示例
$ xcommon time now -tz=cn
$ xcommon time parse -in "2025-09-27 10:00:00" -from=et -to=cn
$ xcommon ts now -unit=ms
$ xcommon ts to -v 1695792000000 -unit=ms -tz=cn
$ xcommon ts from -in "2025-09-27 18:00:00" -tz=cn -unit=sec
```

---

## ✧ Project Structure 项目结构

```
xcommon/
  go.mod
  go.work
  README.md             # 项目说明（本文件）
  pkg/                  # 核心模块（零依赖/轻依赖）
    cli/                # CLI 标准：-h/-v/--json/--lang，多语言支持
    i18n/               # 国际化字典 zh/en，支持外部 YAML 覆盖
    log/                # 统一日志封装（基于 slog）
    cfg/                # 配置文件路径发现（XDG/APPDATA 等）
    errors/             # 错误码与统一错误处理
    util/               # 工具函数（字符串/路径/时间/env）
    httphelp/           # HTTP 健康探针 (/healthz, /ready)
    syshelp/            # 系统信号优雅退出
    timex/              # 时间与时间戳工具
  extras/               # 扩展模块（可能依赖三方库）
    fsx/                # 文件系统增强
    codec/              # 编解码（依赖 fsx 提供原子写）
  cmd/
    xcommon/            # 演示 CLI
```

---

## ✧ Design Principles 设计原则

1. **Core vs Extras 核心与扩展**  
   - `pkg/*` = 项目级别公共规范（零依赖，稳定，所有服务共用）  
   - `extras/*` = 常用扩展功能（可能引入依赖，可按需引用）  

2. **孵化 → 固化**  
   - 新功能先在业务项目中孵化  
   - 复用 ≥2 个项目时抽到 `extras`  
   - 足够基础稳定时升级到 `pkg`  

3. **职责单一**  
   - `fsx` 专注文件系统  
   - `codec` 专注编解码  
   - `i18n` 专注多语言  
   - `timex` 专注时间/时区/时间戳  
   - 模块边界清晰，便于维护与演进  

---

## ✧ Build & Run 构建运行

```bash
# 在仓库根目录
go run ./cmd/xcommon demo fsx
# 或
go build -o xcommon ./cmd/xcommon && ./xcommon demo log
```

---

## ✧ Changelog 更新日志

See [CHANGELOG.md](./CHANGELOG.md) for all notable changes.  
详细变更记录请查看 [CHANGELOG.md](./CHANGELOG.md)。

---

## ✧ License

MIT License · © 2025 XIMORY