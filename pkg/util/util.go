package util

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
	"time"
)

// Env returns env var or default if empty.
func Env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" { return v }
	return def
}

// ParseDurationOr returns parsed duration or default if invalid.
func ParseDurationOr(s string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(strings.TrimSpace(s)); err == nil {
		return d
	}
	return def
}

// RandID returns a hex random id of n bytes (2n hex chars).
func RandID(n int) string {
	if n <= 0 { n = 8 }
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
