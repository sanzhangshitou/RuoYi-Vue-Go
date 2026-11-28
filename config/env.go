package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// loadEnvFile 读取并解析项目根目录 .env 文件（Laravel 风格，基于 godotenv）。
// godotenv.Load 不会覆盖已存在的操作系统环境变量（系统环境变量优先级最高），
// 且 .env 不存在时返回错误，此处静默跳过：全部使用默认值或系统环境变量。
func loadEnvFile(path string) {
	_ = godotenv.Load(path)
}

// envStr 读取字符串环境变量并覆盖目标值
func envStr(key string, target *string) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		*target = v
	}
}

// envInt 读取整型环境变量并覆盖目标值
func envInt(key string, target *int) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			*target = n
		}
	}
}

// envBool 读取布尔环境变量并覆盖目标值（true/false/1/0/yes/no/on/off）
func envBool(key string, target *bool) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "yes", "on", "y":
			*target = true
		case "0", "false", "no", "off", "n":
			*target = false
		}
	}
}
