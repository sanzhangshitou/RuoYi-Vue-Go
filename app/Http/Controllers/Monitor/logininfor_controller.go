// Package controllers 监控模块控制器（对应 Java 版 com.ruoyi.web.controller.monitor）。
// 本文件对应 SysLogininforController（系统访问记录）。
package controllers

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Infrastructure/excel"
	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/Monitor"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"
	"ruoyi/app/Support/response"
)

// SysLogininforList 查询系统登录日志集合（对应 list：GET /monitor/logininfor/list）
func SysLogininforList(c *gin.Context) {
	q := &models.SysLogininfor{
		Ipaddr:   c.Query("ipaddr"),
		UserName: c.Query("userName"),
		Status:   c.Query("status"),
	}
	params := map[string]string{
		"beginTime": c.Query("params[beginTime]"),
		"endTime":   c.Query("params[endTime]"),
	}

	svc := services.NewSysLogininforService()
	pd := page.StartPage(c)
	list, total, err := svc.SelectLogininforList(q, params, pd)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Table(list, total).WriteJson(c)
}

// SysLogininforExport 导出系统登录日志（对应 export：POST /monitor/logininfor/export）
func SysLogininforExport(c *gin.Context) {
	q := &models.SysLogininfor{
		Ipaddr:   c.Query("ipaddr"),
		UserName: c.Query("userName"),
		Status:   c.Query("status"),
	}
	params := map[string]string{
		"beginTime": c.Query("params[beginTime]"),
		"endTime":   c.Query("params[endTime]"),
	}

	svc := services.NewSysLogininforService()
	list, _, err := svc.SelectLogininforList(q, params, nil)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if err := excel.Export(c, svc.ToExportVo(list), "Sheet1", "登录日志"); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysLogininforRemove 删除系统登录日志（对应 remove：DELETE /monitor/logininfor/{infoIds}）
func SysLogininforRemove(c *gin.Context) {
	ids := splitInt64(c.Param("infoIds"))
	svc := services.NewSysLogininforService()

	rows, err := svc.DeleteLogininforByIds(ids)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if rows > 0 {
		response.Success().WriteJson(c)
		return
	}
	response.ErrorMsg("操作失败").WriteJson(c)
}

// SysLogininforClean 清空系统登录日志（对应 clean：DELETE /monitor/logininfor/clean）
func SysLogininforClean(c *gin.Context) {
	svc := services.NewSysLogininforService()
	if err := svc.CleanLogininfor(); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Success().WriteJson(c)
}

// SysLogininforUnlock 账户解锁（对应 unlock：GET /monitor/logininfor/unlock/{userName}）
func SysLogininforUnlock(c *gin.Context) {
	svc := services.NewSysLogininforService()
	svc.UnlockLogininfor(c.Param("userName"))
	response.Success().WriteJson(c)
}

// splitInt64 逗号分隔字符串转 int64 切片
func splitInt64(raw string) []int64 {
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}
