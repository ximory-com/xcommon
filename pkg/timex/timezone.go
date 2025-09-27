package timex

import (
	"time"
)

// 统一管理常用时区，并提供带 panic 的 MustLoad，便于在包级变量中安全使用。

// MustLoad 返回指定 IANA 时区，失败时 panic（用于常量级全局变量初始化）
func MustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// 常用时区（中国、美东、美西、UTC）
var (
	LocUTC    = time.UTC
	LocChina  = MustLoad("Asia/Shanghai")
	LocUSEast = MustLoad("America/New_York")    // 美东（EST/EDT）
	LocUSWest = MustLoad("America/Los_Angeles") // 美西（PST/PDT）
)

// In 将时间转换到指定时区（保持绝对时刻不变，仅改变显示/地点）
func In(t time.Time, loc *time.Location) time.Time {
	return t.In(loc)
}

// WithTZ 按给定 IANA 名称返回同一绝对时刻的本地化时间
func WithTZ(t time.Time, tz string) (time.Time, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.Time{}, err
	}
	return t.In(loc), nil
}

// Convert 在两个时区之间转换（如果 t 本身已经带 fromLoc，可直接 t.In(toLoc)；
// 若 t 没带/来源不确定，可用 ConvertFromWallClock）
func Convert(t time.Time, toLoc *time.Location) time.Time {
	return t.In(toLoc)
}

// ConvertFromWallClock：当你拿到的是“某地墙上时间”（年月日时分秒+来源时区）而非
// 绝对时刻时，用该来源时区重建绝对时刻，再转换到目标时区。
func ConvertFromWallClock(year int, month time.Month, day, hour, min, sec, nsec int, fromLoc, toLoc *time.Location) time.Time {
	tt := time.Date(year, month, day, hour, min, sec, nsec, fromLoc)
	return tt.In(toLoc)
}

// DayStart 返回某天在 loc 时区的 00:00:00
func DayStart(t time.Time, loc *time.Location) time.Time {
	tt := t.In(loc)
	y, m, d := tt.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// DayEnd 返回某天在 loc 时区的 23:59:59.999999999
func DayEnd(t time.Time, loc *time.Location) time.Time {
	return DayStart(t, loc).Add(24*time.Hour - time.Nanosecond)
}
