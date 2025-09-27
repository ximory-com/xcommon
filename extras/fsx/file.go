package fsx

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

func ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// WriteFileAtomic writes to .tmp then renames, for crash-safe semantics.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	if err := EnsureDir(filepath.Dir(path), 0o755); err != nil { return err }
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil { return err }
	return os.Rename(tmp, path)
}

func CopyFile(src, dst string, perm os.FileMode) error {
	if err := EnsureDir(filepath.Dir(dst), 0o755); err != nil { return err }
	in, err := os.Open(src); if err != nil { return err }
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil { return err }
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func Move(src, dst string) error {
	if err := EnsureDir(filepath.Dir(dst), 0o755); err != nil { return err }
	return os.Rename(src, dst)
}

// RemoveAllSafe only removes path if under guardRoot, to avoid accidents.
func RemoveAllSafe(path, guardRoot string) error {
	absP, _ := filepath.Abs(path)
	absG, _ := filepath.Abs(guardRoot)
	if absG == "" { return errors.New("guardRoot required") }
	rel, err := filepath.Rel(absG, absP)
	if err != nil || rel == ".." || filepath.IsAbs(rel) || startsWithDotDot(rel) {
		return errors.New("refuse to remove outside guardRoot")
	}
	return os.RemoveAll(path)
}

func startsWithDotDot(s string) bool { return len(s) >= 2 && s[:2] == ".." }
