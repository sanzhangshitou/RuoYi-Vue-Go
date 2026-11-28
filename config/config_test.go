package config

import (
	"os"
	"testing"
)

// TestLoad 验证配置加载顺序：默认值 -> .env（godotenv 解析）-> 系统环境变量
func TestLoad(t *testing.T) {
	// 切换到临时目录，避免受项目根目录 .env 影响
	t.Chdir(t.TempDir())

	// 写入临时 .env：应覆盖默认值，但不得覆盖已存在的系统环境变量
	envContent := "# 临时 .env\nDB_HOST=env-host\nDB_DATABASE=env_db\nDB_PORT=3399\nAPP_CAPTCHA_TYPE=char\n"
	if err := os.WriteFile(".env", []byte(envContent), 0o644); err != nil {
		t.Fatalf("写入临时 .env 失败: %v", err)
	}

	// 系统环境变量优先级最高：覆盖 .env 与默认值
	t.Setenv("DB_PORT", "3310")
	t.Setenv("SERVER_PORT", "9090")

	Load()

	// .env 覆盖默认值
	if got := DbConfig().Master.Host; got != "env-host" {
		t.Errorf("DB_HOST 期望 env-host（.env 覆盖），实际 %q", got)
	}
	if got := DbConfig().Master.Database; got != "env_db" {
		t.Errorf("DB_DATABASE 期望 env_db（.env 覆盖），实际 %q", got)
	}
	if got := AppConfig().Ruoyi.CaptchaType; got != "char" {
		t.Errorf("APP_CAPTCHA_TYPE 期望 char（.env 覆盖），实际 %q", got)
	}
	// 默认值
	if got := DbConfig().Master.MaxOpenConns; got != 20 {
		t.Errorf("DB_MAX_OPEN_CONNS 期望 20，实际 %d", got)
	}
	if got := TokenConfig().Header; got != "Authorization" {
		t.Errorf("TOKEN_HEADER 期望 Authorization，实际 %q", got)
	}
	if got := RedisConfig().Port; got != 6379 {
		t.Errorf("REDIS_PORT 期望 6379，实际 %d", got)
	}
	// 系统环境变量覆盖 .env
	if got := DbConfig().Master.Port; got != 3310 {
		t.Errorf("DB_PORT 期望 3310（系统环境变量覆盖），实际 %d", got)
	}
	if got := AppConfig().Server.Port; got != 9090 {
		t.Errorf("SERVER_PORT 期望 9090（系统环境变量覆盖），实际 %d", got)
	}
}
