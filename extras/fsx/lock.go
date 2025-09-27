package fsx

import (
	"errors"
	"os"
	"path/filepath"
)

type FileLock struct{ path string }

func TryLock(dir, name string) (*FileLock, error) {
	if err := EnsureDir(dir, 0o755); err != nil { return nil, err }
	p := filepath.Join(dir, name + ".lock")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if os.IsExist(err) { return nil, errors.New("locked") }
		return nil, err
	}
	_ = f.Close()
	return &FileLock{path: p}, nil
}

func (l *FileLock) Unlock() error {
	if l == nil || l.path == "" { return nil }
	return os.Remove(l.path)
}
