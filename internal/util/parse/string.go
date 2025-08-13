package parse

import "time"

// 辅助函数，用于转换时间
func FormatTime(t time.Time) string {
	const zeroTimeStr = "0001-01-01 00:00:00"
	formatTime := t.Format("2006-01-02 15:04:05")
	if formatTime == zeroTimeStr {
		return "0000-00-00 00:00:00"
	}
	return formatTime
}
