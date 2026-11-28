// RuoYi-Go 后台管理框架（对应 Java 版 RuoYiApplication）
package main

import (
	"fmt"
	"net"
	"os"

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

	addr := fmt.Sprintf(":%d", config.AppConfig().Server.Port)
	// 先绑定端口：端口被占用时明确报错退出，而不是静默结束
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error(fmt.Sprintf("服务启动失败：端口 %s 可能已被占用，%v", addr, err))
		os.Exit(1)
	}
	logger.Info(fmt.Sprintf("系统启动成功，监听端口: %d", config.AppConfig().Server.Port))
	if err := engine.RunListener(listener); err != nil {
		logger.Error("服务运行异常: " + err.Error())
		os.Exit(1)
	}
}
