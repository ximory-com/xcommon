package cfg

import (
	"os"
	"path/filepath"
	"runtime"
)

type Path struct {
	Dir  string
	File string
}

// DiscoverPath determines a config directory and file path by app name and file name.
// Priority: XCFG_HOME > XDG_CONFIG_HOME > OS default user config dir.
// Returns Dir and File (Dir/fileName). It does not create directories.
func DiscoverPath(appName, fileName string) (Path, error) {
	// Highest: XCFG_HOME
	if base := os.Getenv("XCFG_HOME"); base != "" {
		dir := filepath.Join(base, appName)
		return Path{Dir: dir, File: filepath.Join(dir, fileName)}, nil
	}
	// XDG_CONFIG_HOME or platform default
	if base := os.Getenv("XDG_CONFIG_HOME"); base != "" {
		dir := filepath.Join(base, appName)
		return Path{Dir: dir, File: filepath.Join(dir, fileName)}, nil
	}
	// User config dir (~/Library/Application Support, %AppData%, ~/.config)
	if base, err := os.UserConfigDir(); err == nil && base != "" {
		dir := filepath.Join(base, appName)
		return Path{Dir: dir, File: filepath.Join(dir, fileName)}, nil
	}
	// Fallback: home directory
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		dir := filepath.Join(home, "Library", "Application Support", appName)
		return Path{Dir: dir, File: filepath.Join(dir, fileName)}, nil
	default:
		dir := filepath.Join(home, ".config", appName)
		return Path{Dir: dir, File: filepath.Join(dir, fileName)}, nil
	}
}
