package codec

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ximory-com/xcommon/extras/fsx"
	"gopkg.in/yaml.v3"
)

func DecodeYAML(data []byte, out any) error { return yaml.Unmarshal(data, out) }
func EncodeYAML(v any) ([]byte, error)      { return yaml.Marshal(v) }

func ReadYAML(path string, out any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return DecodeYAML(b, out)
}

func WriteYAMLAtomic(path string, v any, perm os.FileMode) error {
	b, err := EncodeYAML(v)
	if err != nil {
		return err
	}
	if err := fsx.EnsureDir(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return fsx.WriteFileAtomic(path, b, perm)
}

func ReadYAMLFromFS(fsys fs.FS, name string, out any) error {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}
	return DecodeYAML(b, out)
}

// MergeStringMap overlays src onto dst (used by i18n).
func MergeStringMap(dst, src map[string]string) map[string]string {
	if dst == nil {
		dst = map[string]string{}
	}
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
