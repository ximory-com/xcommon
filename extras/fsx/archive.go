package fsx

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
)

func ZipDir(srcDir, dstZip string) error {
	if err := EnsureDir(filepath.Dir(dstZip), 0o755); err != nil { return err }
	out, err := os.Create(dstZip); if err != nil { return err }
	defer out.Close()
	zw := zip.NewWriter(out); defer zw.Close()

	base := filepath.Clean(srcDir)
	return filepath.Walk(base, func(p string, info os.FileInfo, err error) error {
		if err != nil { return err }
		if info.IsDir() { return nil }
		rel, _ := filepath.Rel(base, p)
		fh, err := zip.FileInfoHeader(info); if err != nil { return err }
		fh.Name, fh.Method = filepath.ToSlash(rel), zip.Deflate
		w, err := zw.CreateHeader(fh); if err != nil { return err }
		in, err := os.Open(p); if err != nil { return err }
		defer in.Close()
		_, err = io.Copy(w, in)
		return err
	})
}
