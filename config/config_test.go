package config

import "testing"

// TestLoad 验证配置加载顺序：默认值 -> .env -> 系统环境变量
func TestLoad(t *testing.T) {
	// 切换到临时目录，避免受项目根目录 .env 影响，专注验证默认值与环境变量覆盖
	t.Chdir(t.TempDir())

	// 系统环境变量优先级最高：覆盖 .env 与默认值
	t.Setenv("DB_PORT", "3310")
	t.Setenv("SERVER_PORT", "9090")

	Load()

	// 默认值
	if got := DbConfig().Master.Host; got != "localhost" {
		t.Errorf("DB_HOST 期望 localhost，实际 %q", got)
	}
	if got := DbConfig().Master.MaxOpenConns; got != 20 {
		t.Errorf("DB_MAX_OPEN_CONNS 期望 20，实际 %d", got)
	}
	// 环境变量覆盖
	if got := DbConfig().Master.Port; got != 3310 {
		t.Errorf("DB_PORT 期望 3310（环境变量覆盖），实际 %d", got)
	}
	if got := AppConfig().Server.Port; got != 9090 {
		t.Errorf("SERVER_PORT 期望 9090（环境变量覆盖），实际 %d", got)
	}
	// 其他配置项
	if got := TokenConfig().Header; got != "Authorization" {
		t.Errorf("TOKEN_HEADER 期望 Authorization，实际 %q", got)
	}
	if got := RedisConfig().Port; got != 6379 {
		t.Errorf("REDIS_PORT 期望 6379，实际 %d", got)
	}
	if got := AppConfig().Ruoyi.CaptchaType; got != "math" {
		t.Errorf("APP_CAPTCHA_TYPE 期望 math，实际 %q", got)
	}
}

// TestParseEnvValue 验证 .env 值解析
func TestParseEnvValue(t *testing.T) {
	cases := map[string]string{
		"plain":      "plain",
		`"quoted"`:   "quoted",
		`'single'`:   "single",
		"value # 注释": "value",
		`"a\nb"`:     "a\nb",
	}
	for input, expect := range cases {
		if got := parseEnvValue(input); got != expect {
			t.Errorf("parseEnvValue(%q) = %q，期望 %q", input, got, expect)
		}
	}
}
