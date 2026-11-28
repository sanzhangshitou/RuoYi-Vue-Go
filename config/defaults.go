package config

// DefaultApp 项目配置默认值（对应 Java 版 application.yml）
func DefaultApp() *App {
	return &App{
		Ruoyi: Ruoyi{
			Name:          "RuoYi",
			Version:       "3.9.2",
			CopyrightYear: "2026",
			Profile:       "D:/ruoyi/uploadPath",
			CaptchaType:   "math",
		},
		Server: Server{Port: 8080},
		User: User{
			Password: Password{
				MaxRetryCount: 5,
				LockTime:      10,
			},
		},
		Referer: Referer{
			Enabled:       false,
			AllowedDomain: "localhost,127.0.0.1,ruoyi.vip,www.ruoyi.vip",
		},
		Xss: Xss{
			Enabled:     true,
			Excludes:    "/system/notice",
			UrlPatterns: "/system/*,/monitor/*,/tool/*",
		},
		Log: Log{
			Level: "info",
			Path:  "storage/logs",
		},
	}
}

// DefaultDatabase 数据源默认值（对应 Java 版 application-druid.yml）
func DefaultDatabase() *Database {
	return &Database{
		Master: Master{
			Host:            "localhost",
			Port:            3306,
			Username:        "root",
			Password:        "password",
			Database:        "ry-vue",
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 3600,
			LogMode:         false,
		},
	}
}

// DefaultRedis redis 默认值（对应 Java 版 spring.data.redis）
func DefaultRedis() *Redis {
	return &Redis{
		Host:     "localhost",
		Port:     6379,
		Database: 0,
		Timeout:  10,
		Pool: RedisPool{
			MaxIdle:   8,
			MaxActive: 8,
		},
	}
}

// DefaultToken 令牌默认值（对应 Java 版 token 配置）
func DefaultToken() *Token {
	return &Token{
		Header:     "Authorization",
		Secret:     "abcdefghijklmnopqrstuvwxyz",
		ExpireTime: 30,
	}
}
