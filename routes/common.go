// Package routes 通用模块路由（对应 Java 版 CommonController 的 @RequestMapping）。
package routes

import (
	"github.com/gin-gonic/gin"

	common "ruoyi/app/Http/Controllers/Common"
)

// RegisterCommonRoutes 注册通用上传下载路由（需登录，与 Java SecurityConfig 一致）
func RegisterCommonRoutes(authGroup *gin.RouterGroup) {
	commonGroup := authGroup.Group("/common")
	{
		commonGroup.GET("/download", common.CommonDownload)
		commonGroup.GET("/download/resource", common.CommonDownloadResource)
		commonGroup.POST("/upload", common.CommonUpload)
		commonGroup.POST("/uploads", common.CommonUploads)
	}
}
