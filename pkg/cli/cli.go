package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ximory-com/xcommon/pkg/i18n"
)

// AppName 可由主程序设置（默认 "app"）
var AppName = "app"

// 以下三个变量可由主程序设置，或用 -ldflags 注入：
//
//	-X 'github.com/ximory-com/xcommon/pkg/cli.Version=1.2.3'
//	-X 'github.com/ximory-com/xcommon/pkg/cli.Commit=abc1234'
//	-X 'github.com/ximory-com/xcommon/pkg/cli.BuildTime=2025-09-27T05:00:00Z'
var (
	Version   = "dev"
	Commit    = "none"
	BuildTime = "unknown"
)

// Options holds common CLI flags.
type Options struct {
	Help    bool
	Version bool
	JSON    bool
	Lang    string
}

// BindFlags registers standard flags and parses os.Args.
// 关键点：先预扫描 --lang，再初始化 i18n 并注册 flags，确保帮助文案就是目标语言。
func (o *Options) BindFlags() {
	// 1) 预扫描命令行，提取 --lang
	preferLang := preScanLang(os.Args[1:])
	if preferLang == "" {
		preferLang = DetectLang()
	}

	// 2) 初始化 i18n，并设定语言（此时注册的 flag 文案就会是该语言）
	_ = i18n.Init()
	i18n.SetLang(preferLang)

	// 3) 注册 flags（用当前语言的文案）
	flag.BoolVar(&o.Help, "h", false, i18n.T("help"))
	flag.BoolVar(&o.Help, "help", false, i18n.T("help"))
	flag.BoolVar(&o.Version, "v", false, i18n.T("version"))
	flag.BoolVar(&o.Version, "version", false, i18n.T("version"))
	flag.BoolVar(&o.JSON, "json", false, i18n.T("json_output"))
	// 将 -lang 默认值设置为“已预判”的语言，这样 `-h` 里显示的默认值也准确
	o.Lang = preferLang
	flag.StringVar(&o.Lang, "lang", o.Lang, i18n.T("language"))

	// 4) 真正解析
	flag.Parse()

	// 5) 若解析后发现用户显式传了不同语言，则切换运行时语言（flag 文案已定，不再改变）
	if o.Lang != "" && !equalFold(o.Lang, preferLang) {
		i18n.SetLang(o.Lang)
	}
}

// HandleCommon handles -h/-v and returns true if handled.
func (o *Options) HandleCommon() bool {
	if o.Help {
		fmt.Printf("%s - %s\n\n", i18n.T("app.title", "app", AppName), i18n.T("usage.title"))
		flag.PrintDefaults()
		return true
	}
	if o.Version {
		info := map[string]string{
			"name":       AppName,
			"version":    Version,
			"commit":     Commit,
			"build_time": BuildTime,
			"lang":       i18n.Lang(),
		}
		if o.JSON {
			_ = json.NewEncoder(os.Stdout).Encode(info)
		} else {
			// 与 main 的输出风格一致
			fmt.Printf("%s %s\ncommit: %s\nbuilt : %s\n", info["name"], info["version"], info["commit"], info["build_time"])
		}
		return true
	}
	return false
}

/* ---------------- 语言探测与工具 ---------------- */

// DetectLang 自动探测语言，优先级：XCOMMON_LANG > LC_ALL/LC_MESSAGES/LANG > en
func DetectLang() string {
	if v := strings.TrimSpace(os.Getenv("XCOMMON_LANG")); v != "" {
		return normalizeLang(v)
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return normalizeLang(v)
		}
	}
	return "en"
}

// 预扫描命令行参数，提取 --lang 值（在 flag.Parse 之前调用）
func preScanLang(args []string) string {
	for i := 0; i < len(args); i++ {
		a := args[i]
		// 形如 --lang=zh
		if strings.HasPrefix(a, "--lang=") || strings.HasPrefix(a, "-lang=") {
			v := a[strings.Index(a, "=")+1:]
			return normalizeLang(v)
		}
		// 形如 --lang zh 或 -lang zh
		if a == "--lang" || a == "-lang" || a == "lang" {
			if i+1 < len(args) {
				return normalizeLang(args[i+1])
			}
			return "" // 无值则忽略
		}
	}
	return ""
}

// 将多种 locale 表达规整到 en/zh
func normalizeLang(s string) string {
	ls := strings.ToLower(strings.TrimSpace(s))
	switch {
	case ls == "zh" || strings.HasPrefix(ls, "zh_") || strings.HasPrefix(ls, "zh-"):
		return "zh"
	case ls == "en" || strings.HasPrefix(ls, "en_") || strings.HasPrefix(ls, "en-"):
		return "en"
	default:
		return "en" // 其它语言暂时回落英文
	}
}

func equalFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
