package config

import "sync"

var (
	app      *App
	database *Database
	redisCfg *Redis
	token    *Token
	once     sync.Once
)

// Load 初始化加载全部配置，仅需调用一次。
// 加载顺序：本包默认值 -> 项目根目录 .env -> 操作系统环境变量。
func Load() {
	once.Do(func() {
		// 1. 默认值（config/*.go）
		app = DefaultApp()
		database = DefaultDatabase()
		redisCfg = DefaultRedis()
		token = DefaultToken()

		// 2. 载入根目录 .env（若存在）
		loadEnvFile(".env")

		// 3. 环境变量覆盖
		applyEnv()
	})
}

// applyEnv 使用环境变量覆盖配置（对应 .env 中的键）
func applyEnv() {
	// 应用
	envStr("APP_NAME", &app.Ruoyi.Name)
	envStr("APP_VERSION", &app.Ruoyi.Version)
	envStr("APP_COPYRIGHT_YEAR", &app.Ruoyi.CopyrightYear)
	envStr("APP_PROFILE", &app.Ruoyi.Profile)
	envBool("APP_ADDRESS_ENABLED", &app.Ruoyi.AddressEnabled)
	envStr("APP_CAPTCHA_TYPE", &app.Ruoyi.CaptchaType)
	envInt("SERVER_PORT", &app.Server.Port)
	envInt("PASSWORD_MAX_RETRY_COUNT", &app.User.Password.MaxRetryCount)
	envInt("PASSWORD_LOCK_TIME", &app.User.Password.LockTime)
	envBool("REFERER_ENABLED", &app.Referer.Enabled)
	envStr("REFERER_ALLOWED_DOMAINS", &app.Referer.AllowedDomain)
	envBool("XSS_ENABLED", &app.Xss.Enabled)
	envStr("XSS_EXCLUDES", &app.Xss.Excludes)
	envStr("XSS_URL_PATTERNS", &app.Xss.UrlPatterns)
	envStr("LOG_LEVEL", &app.Log.Level)
	envStr("LOG_PATH", &app.Log.Path)

	// 数据库
	envStr("DB_HOST", &database.Master.Host)
	envInt("DB_PORT", &database.Master.Port)
	envStr("DB_DATABASE", &database.Master.Database)
	envStr("DB_USERNAME", &database.Master.Username)
	envStr("DB_PASSWORD", &database.Master.Password)
	envInt("DB_MAX_OPEN_CONNS", &database.Master.MaxOpenConns)
	envInt("DB_MAX_IDLE_CONNS", &database.Master.MaxIdleConns)
	envInt("DB_CONN_MAX_LIFETIME", &database.Master.ConnMaxLifetime)
	envBool("DB_LOG_MODE", &database.Master.LogMode)

	// Redis
	envStr("REDIS_HOST", &redisCfg.Host)
	envInt("REDIS_PORT", &redisCfg.Port)
	envInt("REDIS_DATABASE", &redisCfg.Database)
	envStr("REDIS_PASSWORD", &redisCfg.Password)
	envInt("REDIS_TIMEOUT", &redisCfg.Timeout)
	envInt("REDIS_POOL_MAX_IDLE", &redisCfg.Pool.MaxIdle)
	envInt("REDIS_POOL_MAX_ACTIVE", &redisCfg.Pool.MaxActive)

	// 令牌
	envStr("TOKEN_HEADER", &token.Header)
	envStr("TOKEN_SECRET", &token.Secret)
	envInt("TOKEN_EXPIRE_TIME", &token.ExpireTime)
}

// AppConfig 项目配置
func AppConfig() *App { return app }

// DbConfig 数据源配置
func DbConfig() *Database { return database }

// RedisConfig redis 配置
func RedisConfig() *Redis { return redisCfg }

// TokenConfig 令牌配置
func TokenConfig() *Token { return token }
