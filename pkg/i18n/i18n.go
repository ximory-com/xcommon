package i18n

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

/*
用法速记
  _ = i18n.Init()                     // 先初始化（会加载内置 embed 的 locales/*.yaml）
  i18n.SetLang("zh")                  // 可选：手动切换语言；默认会按环境自动检测
  fmt.Println(i18n.T("help"))         // => "帮助"（在 zh 下）
  fmt.Println(i18n.T("hi", "name", "River"))  // 支持 {name} / {{.name}} 插值

外部覆盖（可选）
  运行时会额外尝试从以下路径加载 zh.yaml / en.yaml，并按 key 覆盖内置值：
    $XCFG_HOME/xcommon/i18n
    $XDG_CONFIG_HOME/xcommon/i18n
    $UserConfigDir/xcommon/i18n

重要
  需要在本目录放置：
    pkg/i18n/locales/en.yaml
    pkg/i18n/locales/zh.yaml
  它们会被 go:embed 打包进二进制。
*/

type Dict map[string]string
type Bundle map[string]Dict

var (
	mu       sync.RWMutex
	bundle   = make(Bundle)
	current  = "en"                 // 当前语言（默认 en）
	fallback = []string{}           // 回退链（Init 后会设置）
	onMiss   func(lang, key string) // 缺失 key 回调（可选）
)

/* ───────────────────────────────
   初始化与加载
   ─────────────────────────────── */

// Init 载入内置 YAML（embed），自动检测语言，并加载外部覆盖。
func Init() error {
	// 1) 先加载内置 YAML
	if err := loadFromFS(embeddedFS, "locales"); err != nil {
		return err
	}

	// 2) 自动检测语言（未手动 SetLang 时）
	AutoDetectLang()

	// 3) 外部覆盖：从常见路径加载 zh.yaml / en.yaml
	for _, dir := range searchPaths() {
		_ = LoadDir(dir)
	}

	// 4) 默认回退链（可根据需要调整优先顺序）
	//    偏向中文项目：优先 zh，其次 en；如需相反，可改为 SetFallback("en","zh")
	SetFallback("zh", "en")
	return nil
}

// LoadDir 从目录中加载 *.yaml（文件名 zh.yaml / en.yaml），合并到 bundle。
func LoadDir(dir string) error {
	ents, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // 配置目录不存在时静默忽略
		}
		return err
	}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		lang := strings.TrimSuffix(e.Name(), ".yaml")
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		if err := mergeYAML(lang, b); err != nil {
			return err
		}
	}
	return nil
}

// 从任意 fs.FS 读取 locales 目录下的 YAML
func loadFromFS(fsys fs.FS, dir string) error {
	ents, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		lang := strings.TrimSuffix(e.Name(), ".yaml")
		b, err := fs.ReadFile(fsys, filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		if err := mergeYAML(lang, b); err != nil {
			return err
		}
	}
	return nil
}

func mergeYAML(lang string, raw []byte) error {
	var m map[string]string
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return fmt.Errorf("i18n: decode %s: %w", lang, err)
	}
	mu.Lock()
	defer mu.Unlock()
	lang = normalize(lang)
	if bundle[lang] == nil {
		bundle[lang] = Dict{}
	}
	for k, v := range m {
		bundle[lang][k] = v // 外部/后加载的覆盖先前值
	}
	return nil
}

/* ───────────────────────────────
   语言设定与回退链
   ─────────────────────────────── */

func SetLang(lang string) {
	lang = normalize(lang)
	if lang == "" {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	current = lang
}

func Lang() string {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

func SetFallback(chain ...string) {
	mu.Lock()
	defer mu.Unlock()
	fallback = fallback[:0]
	for _, v := range chain {
		v = normalize(v)
		if v != "" {
			fallback = append(fallback, v)
		}
	}
}

// OnMissing 设置缺失 key 回调（可选）
func OnMissing(h func(lang, key string)) { onMiss = h }

// AutoDetectLang 根据环境变量自动设置语言（若之前未显式 SetLang）
func AutoDetectLang() {
	// 显式环境变量优先
	if v := os.Getenv("XCOMMON_LANG"); v != "" {
		SetLang(v)
		return
	}
	// 常见 locale 变量
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			SetLang(v)
			return
		}
	}
}

/* ───────────────────────────────
   查询与插值
   ─────────────────────────────── */

// T 返回翻译字符串；kv 为成对的占位符替换参数：("name","River"...)
// 同时支持 {name} 与 {{.name}} 两种占位形式。
func T(key string, kv ...any) string {
	mu.RLock()
	lang := current
	mu.RUnlock()

	if v, ok := get(lang, key); ok {
		return interpolate(v, kv...)
	}
	// 回退链
	mu.RLock()
	chain := append([]string(nil), fallback...)
	mu.RUnlock()
	for _, f := range chain {
		if vv, ok := get(f, key); ok {
			return interpolate(vv, kv...)
		}
	}
	if onMiss != nil {
		onMiss(lang, key)
	}
	return "[missing:" + lang + ":" + key + "]"
}

// Tf = fmt.Sprintf(T(key), args...)
func Tf(key string, args ...any) string {
	return fmt.Sprintf(T(key), args...)
}

func get(lang, key string) (string, bool) {
	mu.RLock()
	defer mu.RUnlock()
	if d, ok := bundle[lang]; ok {
		v, ok := d[key]
		return v, ok
	}
	return "", false
}

// 占位符替换：{key} 与 {{.key}}
func interpolate(s string, kv ...any) string {
	if len(kv) >= 2 {
		for i := 0; i+1 < len(kv); i += 2 {
			k, ok := kv[i].(string)
			if !ok {
				continue
			}
			v := fmt.Sprint(kv[i+1])
			s = strings.ReplaceAll(s, "{"+k+"}", v)    // {key}
			s = strings.ReplaceAll(s, "{{."+k+"}}", v) // {{.key}}
		}
	}
	return s
}

/* ───────────────────────────────
   工具
   ─────────────────────────────── */

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case s == "zh" || strings.HasPrefix(s, "zh_") || strings.HasPrefix(s, "zh-"):
		return "zh"
	case s == "en" || strings.HasPrefix(s, "en_") || strings.HasPrefix(s, "en-"):
		return "en"
	default:
		return s
	}
}

func searchPaths() []string {
	var out []string
	if p := os.Getenv("XCFG_HOME"); p != "" {
		out = append(out, filepath.Join(p, "xcommon", "i18n"))
	}
	if p := os.Getenv("XDG_CONFIG_HOME"); p != "" {
		out = append(out, filepath.Join(p, "xcommon", "i18n"))
	}
	if p, err := os.UserConfigDir(); err == nil && p != "" {
		out = append(out, filepath.Join(p, "xcommon", "i18n"))
	}
	return out
}
