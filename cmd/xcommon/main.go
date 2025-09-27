package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ximory-com/xcommon/extras/codec"
	"github.com/ximory-com/xcommon/extras/fsx"
	"github.com/ximory-com/xcommon/pkg/cfg"
	"github.com/ximory-com/xcommon/pkg/cli"
	"github.com/ximory-com/xcommon/pkg/httphelp"
	"github.com/ximory-com/xcommon/pkg/i18n"
	"github.com/ximory-com/xcommon/pkg/log"
	"github.com/ximory-com/xcommon/pkg/timex"
)

// 由 -ldflags 注入
var (
	version   = "dev"
	commit    = "none"
	buildTime = "unknown"
)

func main() {
	cli.AppName = "xcommon"

	// 初始化 i18n
	_ = i18n.Init()

	opts := cli.Options{}
	opts.BindFlags()

	// 如果指定了 --lang
	if opts.Lang != "" {
		i18n.SetLang(opts.Lang)
	}

	// 通用处理（-h/-v）
	if opts.HandleCommon() {
		return
	}

	if flag.NArg() == 0 {
		fmt.Println(i18n.T("usage"))
		os.Exit(2)
	}

	switch strings.ToLower(flag.Arg(0)) {
	case "help", "-h", "--help":
		fmt.Println(i18n.T("usage"))
	case "version", "-version", "--version":
		printVersion()
	case "demo":
		runDemo(flag.Args()[1:])
	case "time":
		runTime(flag.Args()[1:])
	case "ts":
		runTs(flag.Args()[1:])
	default:
		fmt.Println(i18n.T("error_unknown_command", map[string]any{"cmd": flag.Arg(0)}))
		fmt.Println(i18n.T("usage"))
		os.Exit(2)
	}
}

func printVersion() {
	fmt.Printf("xcommon %s\ncommit: %s\nbuilt : %s\n", version, commit, buildTime)
}

// ---------------- demo ----------------

func runDemo(args []string) {
	if len(args) == 0 {
		fmt.Println(i18n.T("error_missing_command"))
		fmt.Println(i18n.T("usage_demo"))
		os.Exit(2)
	}
	section := strings.ToLower(args[0])

	switch section {
	case "cli":
		fmt.Println("CLI demo: try -h / -version / --lang=zh")
	case "i18n":
		_ = i18n.Init()
		fmt.Println("help(en):", i18n.T("help"))
		i18n.SetLang("zh")
		fmt.Println("help(zh):", i18n.T("help"))
	case "log":
		log.InitDefault()
		log.Debug("debug message")
		log.Info("info message", "k", 123)
		log.Warn("warn message")
		log.Error("error message")
	case "cfg":
		p, _ := cfg.DiscoverPath("xcommon-demo", "config.yaml")
		fmt.Println("Config dir :", p.Dir)
		fmt.Println("Config file:", p.File)
	case "fsx":
		tmp, cleanup, _ := fsx.TempFile("", "demo-*.txt")
		defer cleanup()
		_ = fsx.WriteFileAtomic(tmp, []byte("hello"), 0o644)
		sum, _ := fsx.SHA256File(tmp)
		fmt.Println("Temp file:", tmp, "sha256=", sum)
	case "codec":
		type C struct {
			Name string `json:"name" yaml:"name"`
		}
		path := "demo.json"
		_ = codec.WriteJSONAtomic(path, C{Name: "xcommon"}, 0o644)
		var c C
		_ = codec.ReadJSON(path, &c)
		fmt.Println("JSON:", c.Name)
		_ = os.Remove(path)
	case "http":
		h := httphelp.Healthz()
		r := httphelp.Readyz(func() bool { return true })
		_ = h
		_ = r
		fmt.Println("http helpers ready (handlers).")
	default:
		fmt.Println(i18n.T("error_unknown_command", map[string]any{"cmd": section}))
		fmt.Println(i18n.T("usage_demo"))
		os.Exit(2)
	}
}

// ---------------- time ----------------

func runTime(args []string) {
	if len(args) == 0 {
		fmt.Println(i18n.T("error_missing_subcommand", map[string]any{"cmd": "time", "expect": "now|parse"}))
		fmt.Println(i18n.T("usage_time"))
		os.Exit(2)
	}

	switch strings.ToLower(args[0]) {
	case "now":
		fs := flag.NewFlagSet("time now", flag.ExitOnError)
		tz := fs.String("tz", "Asia/Shanghai", "output timezone")
		fmtLayout := fs.String("fmt", timex.LayoutDateTime, "output layout")
		_ = fs.Parse(args[1:])

		loc := mustTZ(*tz)
		now := time.Now().In(loc)
		fmt.Println(now.Format(*fmtLayout))

	case "parse":
		fs := flag.NewFlagSet("time parse", flag.ExitOnError)
		in := fs.String("in", "", "input time string")
		from := fs.String("from", "UTC", "input timezone")
		to := fs.String("to", "Asia/Shanghai", "output timezone")
		fmtLayout := fs.String("fmt", timex.LayoutDateTime, "output layout")
		useFlex := fs.Bool("flex", false, "use flexible parsing")
		layout := fs.String("layout", timex.LayoutDateTime, "exact layout")
		_ = fs.Parse(args[1:])

		if strings.TrimSpace(*in) == "" {
			fmt.Println(i18n.T("error_missing_arg", map[string]any{"arg": "-in"}))
			fmt.Println(i18n.T("usage_time"))
			os.Exit(2)
		}

		fromLoc := mustTZ(*from)
		toLoc := mustTZ(*to)

		var tt time.Time
		var err error
		if *useFlex {
			tt, err = timex.ParseFlexible(*in, fromLoc)
		} else {
			tt, err = timex.ParseIn(*layout, *in, fromLoc)
		}
		if err != nil {
			fmt.Println(i18n.T("error_parse_failed", map[string]any{"err": err}))
			os.Exit(2)
		}
		fmt.Println(tt.In(toLoc).Format(*fmtLayout))

	default:
		fmt.Println(i18n.T("error_unknown_command", map[string]any{"cmd": args[0]}))
		fmt.Println(i18n.T("usage_time"))
		os.Exit(2)
	}
}

// ---------------- ts ----------------

func runTs(args []string) {
	if len(args) == 0 {
		fmt.Println(i18n.T("error_missing_subcommand", map[string]any{"cmd": "ts", "expect": "now|to|from"}))
		fmt.Println(i18n.T("usage_ts"))
		os.Exit(2)
	}

	switch strings.ToLower(args[0]) {
	case "now":
		fs := flag.NewFlagSet("ts now", flag.ExitOnError)
		unit := fs.String("unit", "ms", "sec|ms|ns")
		_ = fs.Parse(args[1:])
		switch normUnit(*unit) {
		case "sec":
			fmt.Println(timex.NowUnix())
		case "ms":
			fmt.Println(timex.NowMilli())
		case "ns":
			fmt.Println(timex.NowNano())
		default:
			fmt.Println(i18n.T("error_invalid_unit"))
			os.Exit(2)
		}

	case "to":
		fs := flag.NewFlagSet("ts to", flag.ExitOnError)
		val := fs.String("v", "", "timestamp")
		unit := fs.String("unit", "ms", "sec|ms|ns")
		tz := fs.String("tz", "Asia/Shanghai", "output timezone")
		fmtLayout := fs.String("fmt", timex.LayoutDateTime, "output layout")
		_ = fs.Parse(args[1:])

		if strings.TrimSpace(*val) == "" {
			fmt.Println(i18n.T("error_missing_arg", map[string]any{"arg": "-v"}))
			os.Exit(2)
		}
		num, err := strconv.ParseInt(*val, 10, 64)
		if err != nil {
			fmt.Println(i18n.T("error_parse_failed", map[string]any{"err": err}))
			os.Exit(2)
		}
		var tt time.Time
		switch normUnit(*unit) {
		case "sec":
			tt = timex.FromUnix(num)
		case "ms":
			tt = timex.FromMilli(num)
		case "ns":
			tt = timex.FromNano(num)
		default:
			fmt.Println(i18n.T("error_invalid_unit"))
			os.Exit(2)
		}
		loc := mustTZ(*tz)
		fmt.Println(tt.In(loc).Format(*fmtLayout))

	case "from":
		fs := flag.NewFlagSet("ts from", flag.ExitOnError)
		in := fs.String("in", "", "input time string")
		tz := fs.String("tz", "Asia/Shanghai", "parse timezone")
		layout := fs.String("layout", timex.LayoutDateTime, "parse layout")
		unit := fs.String("unit", "ms", "sec|ms|ns")
		_ = fs.Parse(args[1:])

		if strings.TrimSpace(*in) == "" {
			fmt.Println(i18n.T("error_missing_arg", map[string]any{"arg": "-in"}))
			os.Exit(2)
		}
		loc := mustTZ(*tz)
		tt, err := time.ParseInLocation(*layout, *in, loc)
		if err != nil {
			fmt.Println(i18n.T("error_parse_failed", map[string]any{"err": err}))
			os.Exit(2)
		}
		switch normUnit(*unit) {
		case "sec":
			fmt.Println(timex.ToUnix(tt))
		case "ms":
			fmt.Println(timex.ToMilli(tt))
		case "ns":
			fmt.Println(timex.ToNano(tt))
		default:
			fmt.Println(i18n.T("error_invalid_unit"))
			os.Exit(2)
		}

	default:
		fmt.Println(i18n.T("error_unknown_command", map[string]any{"cmd": args[0]}))
		fmt.Println(i18n.T("usage_ts"))
		os.Exit(2)
	}
}

// ---------------- 辅助 ----------------

func normUnit(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "s", "sec", "second", "seconds":
		return "sec"
	case "ms", "millisecond", "milliseconds":
		return "ms"
	case "ns", "nano", "nanos", "nanosecond", "nanoseconds":
		return "ns"
	default:
		return s
	}
}

func mustTZ(name string) *time.Location {
	n := strings.ToLower(strings.TrimSpace(name))
	switch n {
	case "cn", "china", "sh", "shanghai":
		return timex.LocChina
	case "utc":
		return timex.LocUTC
	case "et", "est", "edt", "useast", "america/new_york", "new_york", "ny":
		return timex.LocUSEast
	case "pt", "pst", "pdt", "uswest", "america/los_angeles", "los_angeles", "la":
		return timex.LocUSWest
	default:
		loc, err := time.LoadLocation(name)
		if err != nil {
			fmt.Println(i18n.T("error_invalid_timezone", map[string]any{"tz": name}))
			os.Exit(2)
		}
		return loc
	}
}
