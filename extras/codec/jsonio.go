package codec

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/ximory-com/xcommon/extras/fsx"
)

func DecodeJSON(data []byte, out any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(out)
}

func EncodeJSON(v any) ([]byte, error) {
	buf := &bytes.Buffer{}
	enc := json.NewEncoder(buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil { return nil, err }
	return buf.Bytes(), nil
}

func ReadJSON(path string, out any) error {
	b, err := os.ReadFile(path); if err != nil { return err }
	return DecodeJSON(b, out)
}

func WriteJSONAtomic(path string, v any, perm os.FileMode) error {
	b, err := EncodeJSON(v); if err != nil { return err }
	if err := fsx.EnsureDir(filepath.Dir(path), 0o755); err != nil { return err }
	return fsx.WriteFileAtomic(path, b, perm)
}
