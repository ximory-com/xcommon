package fsx

import (
	"os"
	"path/filepath"
)

func WithTempDir(prefix string, fn func(dir string) error) error {
	dir, err := os.MkdirTemp("", prefix)
	if err != nil { return err }
	defer os.RemoveAll(dir)
	return fn(dir)
}

func TempFile(dir, pattern string) (string, func() error, error) {
	if dir == "" { dir = os.TempDir() }
	if err := EnsureDir(dir, 0o755); err != nil { return "", nil, err }
	f, err := os.CreateTemp(dir, pattern)
	if err != nil { return "", nil, err }
	_ = f.Close()
	cleanup := func() error { return os.Remove(f.Name()) }
	return filepath.Clean(f.Name()), cleanup, nil
}
