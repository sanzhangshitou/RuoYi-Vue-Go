package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// loadEnvFile 读取并解析项目根目录 .env 文件（Laravel 风格）。
// 已存在于操作系统环境变量中的键不会被覆盖（系统环境变量优先级最高）。
func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		// .env 不存在时静默跳过：全部使用默认值或系统环境变量
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 兼容 export KEY=VALUE 写法
		line = strings.TrimPrefix(line, "export ")

		idx := strings.Index(line, "=")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		value := parseEnvValue(strings.TrimSpace(line[idx+1:]))
		if key == "" {
			continue
		}
		// 系统环境变量优先：已存在时不覆盖
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		_ = os.Setenv(key, value)
	}
}

// parseEnvValue 处理值中的引号与行内注释
func parseEnvValue(value string) string {
	if len(value) >= 2 {
		// 双引号：支持 \n 转义
		if strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
			return strings.ReplaceAll(value[1:len(value)-1], `\n`, "\n")
		}
		// 单引号：原样保留
		if strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") {
			return value[1 : len(value)-1]
		}
	}
	// 行内注释（空格 + # 之后忽略）
	if idx := strings.Index(value, " #"); idx >= 0 {
		value = strings.TrimSpace(value[:idx])
	}
	return value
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
