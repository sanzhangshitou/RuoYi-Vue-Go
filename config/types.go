// Package config 项目配置（对应 Java 版 Spring 的配置注入，Laravel 风格按模块拆分）。
// 优先级（后者覆盖前者）：本包默认值 -> 项目根目录 .env -> 操作系统环境变量。
package config

// App 项目相关配置（对应 Java 版 RuoYiConfig）
type App struct {
	Ruoyi   Ruoyi
	Server  Server
	User    User
	Referer Referer
	Xss     Xss
	Log     Log
}

// Ruoyi 项目基础信息（对应 Java 版 ruoyi.* 配置）
type Ruoyi struct {
	Name           string // 名称
	Version        string // 版本
	CopyrightYear  string // 版权年份
	Profile        string // 文件上传根路径
	AddressEnabled bool   // 获取 IP 归属地开关
	CaptchaType    string // 验证码类型 math 数字计算 / char 字符验证
}

// Server 服务配置
type Server struct {
	Port int // 服务端口
}

// User 用户配置
type User struct {
	Password Password
}

// Password 登录密码策略（对应 Java 版 user.password）
type Password struct {
	MaxRetryCount int // 密码最大错误次数
	LockTime      int // 密码锁定时间（分钟）
}

// Referer 防盗链配置
type Referer struct {
	Enabled       bool   // 防盗链开关
	AllowedDomain string // 允许的域名列表（逗号分隔）
}

// Xss 防止 XSS 攻击配置
type Xss struct {
	Enabled     bool   // 过滤开关
	Excludes    string // 排除链接（逗号分隔）
	UrlPatterns string // 匹配链接（逗号分隔）
}

// Log 日志配置
type Log struct {
	Level string // 日志级别 debug/info/warn/error
	Path  string // 日志目录
}

// Database 数据源配置（对应 Java 版 application-druid.yml）
type Database struct {
	Master Master
}

// Master 主库连接配置
type Master struct {
	Host            string
	Port            int
	Username        string
	Password        string
	Database        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int  // 连接最大存活时间（秒）
	LogMode         bool // 是否打印 SQL
}

// Redis redis 配置（对应 Java 版 spring.data.redis）
type Redis struct {
	Host     string
	Port     int
	Database int
	Password string
	Timeout  int // 连接超时时间（秒）
	Pool     RedisPool
}

// RedisPool redis 连接池配置
type RedisPool struct {
	MaxIdle   int
	MaxActive int
}

// Token 令牌配置（对应 Java 版 token 配置）
type Token struct {
	Header     string // 令牌自定义标识
	Secret     string // 令牌密钥
	ExpireTime int    // 令牌有效期（分钟）
}
