package timex

import "time"

// 现在时间戳（秒/毫秒/纳秒）
func NowUnix() int64  { return time.Now().Unix() }
func NowMilli() int64 { return time.Now().UnixMilli() }
func NowNano() int64  { return time.Now().UnixNano() }

// 时间戳 → time.Time
func FromUnix(sec int64) time.Time { return time.Unix(sec, 0).UTC() }
func FromMilli(ms int64) time.Time { return time.UnixMilli(ms).UTC() }
func FromNano(ns int64) time.Time  { return time.Unix(0, ns).UTC() }

// time.Time → 时间戳（以 UTC 基准输出，避免本地化干扰）
func ToUnix(t time.Time) int64  { return t.UTC().Unix() }
func ToMilli(t time.Time) int64 { return t.UTC().UnixMilli() }
func ToNano(t time.Time) int64  { return t.UTC().UnixNano() }
