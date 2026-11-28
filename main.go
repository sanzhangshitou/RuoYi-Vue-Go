// RuoYi-Go 后台管理框架（对应 Java 版 RuoYiApplication）
package main

import (
	"fmt"

	"ruoyi/app/Support/logger"
	"ruoyi/bootstrap"
	"ruoyi/config"
	"ruoyi/routes"
)

func main() {
	// 初始化配置/日志/数据库/Redis/定时任务，并挂载静态资源 /profile
	engine := bootstrap.Bootstrap()
	// 注册全部路由
	routes.Register(engine)

	port := config.AppConfig().Server.Port
	logger.Info(fmt.Sprintf("系统启动成功，监听端口: %d", port))
	_ = engine.Run(fmt.Sprintf(":%d", port))
}
