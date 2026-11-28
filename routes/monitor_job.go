// Package routes 定时任务调度路由（对应 SysJobController / SysJobLogController 的 @RequestMapping）。
//
// ⚠️ 调度器初始化入口：需要在 bootstrap（应用启动）中调用
//
//	console.Init()
//
// 该函数对应 Java 版 SysJobServiceImpl.init 的 @PostConstruct
// （项目启动时从 sys_job 装载任务并启动调度），本模块不修改 bootstrap，
// 由调用方在路由注册前后自行挂载（建议在 db.Init() 之后调用）。
package routes

import (
	"github.com/gin-gonic/gin"

	controllers "ruoyi/app/Http/Controllers/Monitor"
	"ruoyi/app/Http/Middleware"
)

// RegisterJobRoutes 注册定时任务与调度日志路由（传入需认证的路由组）
func RegisterJobRoutes(authGroup *gin.RouterGroup) {
	monitor := authGroup.Group("/monitor")

	// ---------------- 定时任务（对应 SysJobController @RequestMapping("/monitor/job")） ----------------
	job := monitor.Group("/job")
	{
		// 查询定时任务列表
		job.GET("/list", middleware.HasPermi("monitor:job:list"), controllers.SysJobList)
		// 导出定时任务列表
		job.POST("/export", middleware.HasPermi("monitor:job:export"),
			middleware.Log("定时任务", middleware.BizExport), controllers.SysJobExport)
		// 获取定时任务详细信息
		job.GET("/:jobId", middleware.HasPermi("monitor:job:query"), controllers.SysJobInfo)
		// 新增定时任务
		job.POST("", middleware.HasPermi("monitor:job:add"),
			middleware.Log("定时任务", middleware.BizInsert), controllers.SysJobAdd)
		// 修改定时任务
		job.PUT("", middleware.HasPermi("monitor:job:edit"),
			middleware.Log("定时任务", middleware.BizUpdate), controllers.SysJobEdit)
		// 定时任务状态修改
		job.PUT("/changeStatus", middleware.HasPermi("monitor:job:changeStatus"),
			middleware.Log("定时任务", middleware.BizUpdate), controllers.SysJobChangeStatus)
		// 定时任务立即执行一次
		job.PUT("/run", middleware.HasPermi("monitor:job:changeStatus"),
			middleware.Log("定时任务", middleware.BizUpdate), controllers.SysJobRun)
		// 删除定时任务
		job.DELETE("/:jobIds", middleware.HasPermi("monitor:job:remove"),
			middleware.Log("定时任务", middleware.BizDelete), controllers.SysJobRemove)
	}

	// ---------------- 调度日志（对应 SysJobLogController @RequestMapping("/monitor/jobLog")） ----------------
	jobLog := monitor.Group("/jobLog")
	{
		// 查询定时任务调度日志列表
		jobLog.GET("/list", middleware.HasPermi("monitor:job:list"), controllers.SysJobLogList)
		// 导出定时任务调度日志列表
		jobLog.POST("/export", middleware.HasPermi("monitor:job:export"),
			middleware.Log("任务调度日志", middleware.BizExport), controllers.SysJobLogExport)
		// 根据调度编号获取详细信息
		jobLog.GET("/:jobLogId", middleware.HasPermi("monitor:job:query"), controllers.SysJobLogInfo)
		// 删除定时任务调度日志
		jobLog.DELETE("/:jobLogIds", middleware.HasPermi("monitor:job:remove"),
			middleware.Log("定时任务调度日志", middleware.BizDelete), controllers.SysJobLogRemove)
		// 清空定时任务调度日志
		jobLog.DELETE("/clean", middleware.HasPermi("monitor:job:remove"),
			middleware.Log("调度日志", middleware.BizClean), controllers.SysJobLogClean)
	}
}
