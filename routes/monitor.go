// Package routes 监控模块路由（对应 Java 版 monitor 控制器的 @RequestMapping 汇总）。
package routes

import (
	"github.com/gin-gonic/gin"

	controllers "ruoyi/app/Http/Controllers/Monitor"
	"ruoyi/app/Http/Middleware"
)

// RegisterMonitorRoutes 注册监控模块路由（登录日志/操作日志/在线用户）
// 服务器监控、缓存监控在 Webman 版本中未实现（对应菜单已隐藏），此处不提供
func RegisterMonitorRoutes(authGroup *gin.RouterGroup) {
	monitor := authGroup.Group("/monitor")

	// ---------------- 登录日志 /monitor/logininfor ----------------
	logininfor := monitor.Group("/logininfor")
	{
		logininfor.GET("/list", middleware.HasPermi("monitor:logininfor:list"), controllers.SysLogininforList)
		logininfor.POST("/export", middleware.HasPermi("monitor:logininfor:export"),
			middleware.Log("登录日志", middleware.BizExport), controllers.SysLogininforExport)
		logininfor.DELETE("/clean", middleware.HasPermi("monitor:logininfor:remove"),
			middleware.Log("登录日志", middleware.BizClean), controllers.SysLogininforClean)
		logininfor.GET("/unlock/:userName", middleware.HasPermi("monitor:logininfor:unlock"),
			middleware.Log("账户解锁", middleware.BizOther), controllers.SysLogininforUnlock)
		logininfor.DELETE("/:infoIds", middleware.HasPermi("monitor:logininfor:remove"),
			middleware.Log("登录日志", middleware.BizDelete), controllers.SysLogininforRemove)
	}

	// ---------------- 操作日志 /monitor/operlog ----------------
	operlog := monitor.Group("/operlog")
	{
		operlog.GET("/list", middleware.HasPermi("monitor:operlog:list"), controllers.SysOperlogList)
		operlog.POST("/export", middleware.HasPermi("monitor:operlog:export"),
			middleware.Log("操作日志", middleware.BizExport), controllers.SysOperlogExport)
		operlog.DELETE("/clean", middleware.HasPermi("monitor:operlog:remove"),
			middleware.Log("操作日志", middleware.BizClean), controllers.SysOperlogClean)
		operlog.DELETE("/:operIds", middleware.HasPermi("monitor:operlog:remove"),
			middleware.Log("操作日志", middleware.BizDelete), controllers.SysOperlogRemove)
	}

	// ---------------- 在线用户 /monitor/online ----------------
	online := monitor.Group("/online")
	{
		online.GET("/list", middleware.HasPermi("monitor:online:list"), controllers.SysUserOnlineList)
		online.DELETE("/:tokenId", middleware.HasPermi("monitor:online:forceLogout"),
			middleware.Log("在线用户", middleware.BizForceLogout), controllers.SysUserOnlineForceLogout)
	}
}
