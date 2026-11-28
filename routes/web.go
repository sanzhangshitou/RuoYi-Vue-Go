// Package routes 路由注册（对应 Java 版各 Controller 的 @RequestMapping 注解，集中式路由表）。
package routes

import (
	"github.com/gin-gonic/gin"

	common "ruoyi/app/Http/Controllers/Common"
	controllers "ruoyi/app/Http/Controllers/System"
	"ruoyi/app/Http/Middleware"
)

// Register 注册全部路由（对应 Spring 的路由映射汇总）
func Register(r *gin.Engine) {
	// 全局中间件
	r.Use(middleware.Cors(), middleware.XssFilter())

	// ---------------- 匿名访问（对应 SecurityConfig permitAll） ----------------
	r.POST("/login", controllers.Login)
	r.POST("/register", controllers.Register)
	r.GET("/captchaImage", common.CaptchaImage)
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"msg": "欢迎使用RuoYi-Go后台管理框架", "code": 200})
	})

	// ---------------- 需认证接口 ----------------
	auth := r.Group("/", middleware.JwtAuthenticationTokenFilter(), middleware.AuthenticationEntryPoint())
	{
		auth.POST("/logout", controllers.Logout)
		auth.GET("/getInfo", controllers.GetInfo)
		auth.GET("getRouters", controllers.GetRouters)
		auth.POST("/unlockscreen", controllers.UnlockScreen)

		// 系统管理（用户/角色/菜单/部门/岗位）
		RegisterSystemRoutes(auth)
		// 系统管理扩展（字典/参数/公告/个人中心）
		RegisterSystemExtraRoutes(auth)
		// 监控（登录日志/操作日志/在线用户）
		RegisterMonitorRoutes(auth)
		// 通用上传下载
		RegisterCommonRoutes(auth)
	}
}
