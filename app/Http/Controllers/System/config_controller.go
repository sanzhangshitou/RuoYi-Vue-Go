// Package controllers 控制器层。
// 本文件对应 Java 版 SysConfigController（参数配置）。
package controllers

import (
	"github.com/gin-gonic/gin"

	"ruoyi/app/Http/Middleware"
	"ruoyi/app/Infrastructure/excel"
	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/System"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"
	"ruoyi/app/Support/response"
)

// SysConfigList 获取参数配置列表（对应 list：GET /system/config/list）
func SysConfigList(c *gin.Context) {
	var q models.SysConfig
	_ = c.ShouldBind(&q)

	svc := services.ConfigServiceInstance()
	list, err := svc.SelectConfigList(&q, rangeQueryParams(c))
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	// 分页（与 Java startPage 一致的返回结构）
	pd := page.StartPage(c)
	total := int64(len(list))
	start := pd.Offset()
	if start > len(list) {
		start = len(list)
	}
	end := start + pd.Limit()
	if end > len(list) {
		end = len(list)
	}
	rows := list
	if pd.PageNum > 0 {
		rows = list[start:end]
	}
	response.Table(rows, total).WriteJson(c)
}

// SysConfigExport 导出参数配置（对应 export：POST /system/config/export）
func SysConfigExport(c *gin.Context) {
	var q models.SysConfig
	_ = c.ShouldBind(&q)

	svc := services.ConfigServiceInstance()
	list, err := svc.SelectConfigList(&q, rangeQueryParams(c))
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if err := excel.Export(c, svc.BuildConfigExportRows(list), excelSheet, "参数数据"); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysConfigGetInfo 根据参数编号获取详细信息（对应 getInfo：GET /system/config/{configId}）
func SysConfigGetInfo(c *gin.Context) {
	configId := pathInt64(c, "configId")
	svc := services.ConfigServiceInstance()

	cfg, err := svc.SelectConfigById(configId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(cfg).WriteJson(c)
}

// SysConfigGetKey 根据参数键名查询参数值（对应 getConfigKey：GET /system/config/configKey/{configKey}）
// Java 版 success(String) 命中 msg 重载，前端读取的是 response.msg，此处保持一致
func SysConfigGetKey(c *gin.Context) {
	svc := services.ConfigServiceInstance()
	response.SuccessMsg(svc.SelectConfigByKey(c.Param("configKey"))).WriteJson(c)
}

// SysConfigAdd 新增参数配置（对应 add：POST /system/config）
func SysConfigAdd(c *gin.Context) {
	var cfg models.SysConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		panic(exception.NewBizError("参数信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.ConfigServiceInstance()

	if !svc.CheckConfigKeyUnique(&cfg) {
		response.ErrorMsg("新增参数'" + cfg.ConfigName + "'失败，参数键名已存在").WriteJson(c)
		return
	}
	cfg.CreateBy = loginUser.User.UserName
	if err := svc.InsertConfig(&cfg); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	svc.ClearConfigCache()
	response.Success().WriteJson(c)
}

// SysConfigEdit 修改参数配置（对应 edit：PUT /system/config）
func SysConfigEdit(c *gin.Context) {
	var cfg models.SysConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		panic(exception.NewBizError("参数信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.ConfigServiceInstance()

	if !svc.CheckConfigKeyUnique(&cfg) {
		response.ErrorMsg("修改参数'" + cfg.ConfigName + "'失败，参数键名已存在").WriteJson(c)
		return
	}
	cfg.UpdateBy = loginUser.User.UserName
	if err := svc.UpdateConfig(&cfg); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	svc.ClearConfigCache()
	response.Success().WriteJson(c)
}

// SysConfigRemove 删除参数配置（对应 remove：DELETE /system/config/{configIds}）
func SysConfigRemove(c *gin.Context) {
	configIds := pathInt64List(c, "configIds")
	svc := services.ConfigServiceInstance()

	if err := svc.DeleteConfigByIds(configIds); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	svc.ClearConfigCache()
	response.Success().WriteJson(c)
}

// SysConfigRefreshCache 刷新参数缓存（对应 refreshCache：DELETE /system/config/refreshCache）
func SysConfigRefreshCache(c *gin.Context) {
	services.ConfigServiceInstance().ResetConfigCache()
	response.Success().WriteJson(c)
}
