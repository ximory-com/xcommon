package timex

import (
	"errors"
	"time"
)

// 常用布局
const (
	LayoutDate        = "2006-01-02"
	LayoutTime        = "15:04:05"
	LayoutDateTime    = "2006-01-02 15:04:05"
	LayoutDateTimeMS  = "2006-01-02 15:04:05.000"
	LayoutRFC3339     = time.RFC3339
	LayoutRFC3339Nano = time.RFC3339Nano
)

// 常用“容错解析”布局池（会从前到后依次尝试）
var flexibleLayouts = []string{
	LayoutRFC3339Nano,
	LayoutRFC3339,
	LayoutDateTimeMS,
	LayoutDateTime,
	LayoutDate,
	"2006/01/02 15:04:05",
	"2006/1/2 15:04:05",
	"2006/01/02",
	"2006/1/2",
}

// FormatIn：以指定时区格式化输出
func FormatIn(t time.Time, layout string, loc *time.Location) string {
	return t.In(loc).Format(layout)
}

// ParseIn：以指定时区解析字符串（把字符串理解为该时区的“墙上时间”）
func ParseIn(layout, s string, loc *time.Location) (time.Time, error) {
	return time.ParseInLocation(layout, s, loc)
}

// ParseFlexible：在指定时区下，使用一组常见布局进行“容错解析”
func ParseFlexible(s string, loc *time.Location) (time.Time, error) {
	var lastErr error
	for _, layout := range flexibleLayouts {
		if tt, err := time.ParseInLocation(layout, s, loc); err == nil {
			return tt, nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = errors.New("no layout tried")
	}
	return time.Time{}, lastErr
}
