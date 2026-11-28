package identity

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"
)

// FastUUID 生成 UUID（对应 IdUtils.fastSimpleUUID）
func FastUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// 设置版本号与变体位（RFC 4122 v4）
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// SeqId 生成序列号（对应 IdUtils.simpleUUID / Seq 工具，这里用时间戳+随机数）
func SeqId() string {
	return fmt.Sprintf("%d%04d", time.Now().UnixNano()/1e6, time.Now().Nanosecond()%10000)
}

// NowTime 当前时间
func NowTime() time.Time { return time.Now() }

// NowDateTimeStr 当前时间字符串 yyyy-MM-dd HH:mm:ss（Java 版 jackson 时间格式）
func NowDateTimeStr() string { return time.Now().Format("2006-01-02 15:04:05") }

// DateTimeStr 时间格式化 yyyy-MM-dd HH:mm:ss
func DateTimeStr(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

// DateStr 日期格式化 yyyy-MM-dd
func DateStr(t time.Time) string { return t.Format("2006-01-02") }

// ParseDateTime 解析 yyyy-MM-dd HH:mm:ss
func ParseDateTime(s string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
}

// DaysBetween 计算两个日期相差天数（对应 DateUtils.differentDaysByMillisecond 语义：now - past）
func DaysBetween(now, past time.Time) int {
	if past.IsZero() {
		return 1 << 30 // 从未修改过密码视为极大
	}
	hours := now.Sub(past).Hours()
	if hours < 0 {
		return 0
	}
	return int(hours / 24)
}

// TrimColon 去除冒号等符号
func TrimSpecial(s string) string { return strings.TrimSpace(s) }
