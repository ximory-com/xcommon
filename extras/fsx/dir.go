package fsx

import (
	"os"
	"path/filepath"
)

func EnsureDir(dir string, perm os.FileMode) error { return os.MkdirAll(dir, perm) }

type WalkOpt struct {
	IncludeGlobs []string
	ExcludeGlobs []string
}

func Walk(root string, opt WalkOpt, fn func(path string, d os.DirEntry) error) error {
	match := func(p string, globs []string) bool {
		if len(globs) == 0 { return true }
		ps := filepath.ToSlash(p)
		for _, g := range globs {
			if ok, _ := filepath.Match(g, ps); ok { return true }
		}
		return false
	}
	return filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil { return err }
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		for _, g := range opt.ExcludeGlobs {
			if ok, _ := filepath.Match(g, rel); ok {
				if d.IsDir() { return filepath.SkipDir }
				return nil
			}
		}
		if !d.IsDir() && match(rel, opt.IncludeGlobs) { return fn(p, d) }
		return nil
	})
}
