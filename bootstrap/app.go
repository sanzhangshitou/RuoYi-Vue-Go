// Package bootstrap 应用启动引导（对应 Java 版 SpringApplication + 各类 @Configuration）。
package bootstrap

import (
	"os"

	"github.com/gin-gonic/gin"

	console "ruoyi/app/Console"
	"ruoyi/app/Infrastructure/db"
	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/logger"
	"ruoyi/app/Support/netx"
	"ruoyi/config"
)

// Bootstrap 初始化应用并返回 gin 引擎
func Bootstrap() *gin.Engine {
	// 加载配置
	config.Load()
	// 初始化日志
	app := config.AppConfig()
	logger.Init(app.Log.Level, app.Log.Path)
	// IP 归属地查询开关
	netx.AddressEnabled = app.Ruoyi.AddressEnabled
	// 上传目录
	_ = os.MkdirAll(app.Ruoyi.Profile, os.ModePerm)

	// 初始化数据库与 Redis
	db.Init()
	redisx.Init()

	// 初始化定时任务调度器（对应 SysJobServiceImpl.init 的 @PostConstruct）
	console.Init()

	// gin 引擎（对应 Spring MVC + Security 过滤器链）
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.LoggerWithWriter(os.Stdout), gin.Recovery(), exception.Handler())

	// 静态资源映射（对应 ResourcesConfig /profile/**）
	engine.Static("/profile", app.Ruoyi.Profile)

	return engine
}
