package domain

import "time"

// ShanghaiLoc fixes daily quota boundaries to Asia/Shanghai regardless of host TZ.
var ShanghaiLoc = time.FixedZone("Asia/Shanghai", 8*3600)

func TodayShanghai() time.Time {
	now := time.Now().In(ShanghaiLoc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, ShanghaiLoc)
}

func TodayShanghaiStr() string {
	return TodayShanghai().Format("2006-01-02")
}

func NextMidnightShanghaiUnix() int64 {
	return TodayShanghai().Add(24 * time.Hour).Unix()
}

func ComputeAge(birthday *time.Time) int {
	if birthday == nil || birthday.IsZero() {
		return 0
	}
	now := time.Now().In(ShanghaiLoc)
	age := now.Year() - birthday.Year()
	if now.Month() < birthday.Month() || (now.Month() == birthday.Month() && now.Day() < birthday.Day()) {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}

func MaskWechat(wechat string) string {
	if wechat == "" {
		return ""
	}
	return "*******"
}

func NormalizePage(page, pageSize int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize, (page - 1) * pageSize
}
