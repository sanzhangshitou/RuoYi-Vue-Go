// Package routes 系统管理扩展模块路由（字典/参数/公告/个人中心）。
// 对应 Java 版 SysDictTypeController / SysDictDataController / SysConfigController /
// SysNoticeController / SysProfileController 的 @RequestMapping。
package routes

import (
	"github.com/gin-gonic/gin"

	controllers "ruoyi/app/Http/Controllers/System"
	"ruoyi/app/Http/Middleware"
)

// RegisterSystemExtraRoutes 注册字典/参数/公告/个人中心路由
func RegisterSystemExtraRoutes(authGroup *gin.RouterGroup) {
	// ---------------- 字典类型 /system/dict/type ----------------
	dictType := authGroup.Group("/system/dict/type")
	{
		dictType.GET("/list", middleware.HasPermi("system:dict:list"), controllers.SysDictTypeList)
		dictType.POST("/export", middleware.HasPermi("system:dict:export"),
			middleware.Log("字典类型", middleware.BizExport), controllers.SysDictTypeExport)
		dictType.GET("/optionselect", controllers.SysDictTypeOptionSelect)
		dictType.DELETE("/refreshCache", middleware.HasPermi("system:dict:remove"),
			middleware.Log("字典类型", middleware.BizClean), controllers.SysDictTypeRefreshCache)
		dictType.GET("/:dictId", middleware.HasPermi("system:dict:query"), controllers.SysDictTypeGetInfo)
		dictType.POST("", middleware.HasPermi("system:dict:add"),
			middleware.Log("字典类型", middleware.BizInsert), middleware.RepeatSubmit(5000), controllers.SysDictTypeAdd)
		dictType.PUT("", middleware.HasPermi("system:dict:edit"),
			middleware.Log("字典类型", middleware.BizUpdate), middleware.RepeatSubmit(5000), controllers.SysDictTypeEdit)
		dictType.DELETE("/:dictIds", middleware.HasPermi("system:dict:remove"),
			middleware.Log("字典类型", middleware.BizDelete), controllers.SysDictTypeRemove)
	}

	// ---------------- 字典数据 /system/dict/data ----------------
	dictData := authGroup.Group("/system/dict/data")
	{
		dictData.GET("/list", middleware.HasPermi("system:dict:list"), controllers.SysDictDataList)
		dictData.POST("/export", middleware.HasPermi("system:dict:export"),
			middleware.Log("字典数据", middleware.BizExport), controllers.SysDictDataExport)
		dictData.GET("/type/:dictType", controllers.SysDictDataByType)
		dictData.GET("/:dictCode", middleware.HasPermi("system:dict:query"), controllers.SysDictDataGetInfo)
		dictData.POST("", middleware.HasPermi("system:dict:add"),
			middleware.Log("字典数据", middleware.BizInsert), middleware.RepeatSubmit(5000), controllers.SysDictDataAdd)
		dictData.PUT("", middleware.HasPermi("system:dict:edit"),
			middleware.Log("字典数据", middleware.BizUpdate), middleware.RepeatSubmit(5000), controllers.SysDictDataEdit)
		dictData.DELETE("/:dictCodes", middleware.HasPermi("system:dict:remove"),
			middleware.Log("字典类型", middleware.BizDelete), controllers.SysDictDataRemove)
	}

	// ---------------- 参数配置 /system/config ----------------
	config := authGroup.Group("/system/config")
	{
		config.GET("/list", middleware.HasPermi("system:config:list"), controllers.SysConfigList)
		config.POST("/export", middleware.HasPermi("system:config:export"),
			middleware.Log("参数管理", middleware.BizExport), controllers.SysConfigExport)
		config.GET("/configKey/:configKey", controllers.SysConfigGetKey)
		config.DELETE("/refreshCache", middleware.HasPermi("system:config:remove"),
			middleware.Log("参数管理", middleware.BizClean), controllers.SysConfigRefreshCache)
		config.GET("/:configId", middleware.HasPermi("system:config:query"), controllers.SysConfigGetInfo)
		config.POST("", middleware.HasPermi("system:config:add"),
			middleware.Log("参数管理", middleware.BizInsert), middleware.RepeatSubmit(5000), controllers.SysConfigAdd)
		config.PUT("", middleware.HasPermi("system:config:edit"),
			middleware.Log("参数管理", middleware.BizUpdate), middleware.RepeatSubmit(5000), controllers.SysConfigEdit)
		config.DELETE("/:configIds", middleware.HasPermi("system:config:remove"),
			middleware.Log("参数管理", middleware.BizDelete), controllers.SysConfigRemove)
	}

	// ---------------- 通知公告 /system/notice ----------------
	notice := authGroup.Group("/system/notice")
	{
		notice.GET("/list", middleware.HasPermi("system:notice:list"), controllers.SysNoticeList)
		notice.GET("/listTop", controllers.SysNoticeListTop)
		notice.POST("/markRead", controllers.SysNoticeMarkRead)
		notice.POST("/markReadAll", controllers.SysNoticeMarkReadAll)
		notice.GET("/readUsers/list", middleware.HasPermi("system:notice:list"), controllers.SysNoticeReadUsers)
		notice.GET("/:noticeId", controllers.SysNoticeGetInfo)
		notice.POST("", middleware.HasPermi("system:notice:add"),
			middleware.Log("通知公告", middleware.BizInsert), middleware.RepeatSubmit(5000), controllers.SysNoticeAdd)
		notice.PUT("", middleware.HasPermi("system:notice:edit"),
			middleware.Log("通知公告", middleware.BizUpdate), middleware.RepeatSubmit(5000), controllers.SysNoticeEdit)
		notice.DELETE("/:noticeIds", middleware.HasPermi("system:notice:remove"),
			middleware.Log("通知公告", middleware.BizDelete), controllers.SysNoticeRemove)
	}

	// ---------------- 个人信息 /system/user/profile ----------------
	profile := authGroup.Group("/system/user/profile")
	{
		profile.GET("", controllers.SysProfileGet)
		profile.PUT("", middleware.Log("个人信息", middleware.BizUpdate), controllers.SysProfileUpdate)
		profile.PUT("/updatePwd", middleware.Log("个人信息", middleware.BizUpdate), controllers.SysProfileUpdatePwd)
		profile.POST("/avatar", middleware.Log("用户头像", middleware.BizUpdate), controllers.SysProfileAvatar)
	}
}
