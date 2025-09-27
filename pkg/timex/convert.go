package timex

import "time"

// 语义化的便捷转换（美东/美西/中国/UTC 之间）

// USA（美东）→ 中国
func USEastToChina(t time.Time) time.Time { return t.In(LocChina) }

// USA（美西）→ 中国
func USWestToChina(t time.Time) time.Time { return t.In(LocChina) }

// 中国 → 美东
func ChinaToUSEast(t time.Time) time.Time { return t.In(LocUSEast) }

// 中国 → 美西
func ChinaToUSWest(t time.Time) time.Time { return t.In(LocUSWest) }

// 美国任意（传入 loc）→ UTC
func USAToUTC(t time.Time) time.Time { return t.In(LocUTC) }

// UTC → 中国
func UTCToChina(t time.Time) time.Time { return t.In(LocChina) }

// 墙上时间来源 + 目标：用于“美国时间字符串”直接转中国时间
func WallClockToChina(year int, month time.Month, day, hour, min, sec int, fromUS *time.Location) time.Time {
	return ConvertFromWallClock(year, month, day, hour, min, sec, 0, fromUS, LocChina)
}
