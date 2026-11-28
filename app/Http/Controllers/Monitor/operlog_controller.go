// Package controllers 监控模块控制器。
// 本文件对应 SysOperlogController（操作日志记录）。
package controllers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Infrastructure/excel"
	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/Monitor"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"
	"ruoyi/app/Support/response"
)

// SysOperlogList 查询操作日志列表（对应 list：GET /monitor/operlog/list）
func SysOperlogList(c *gin.Context) {
	q := &models.SysOperLog{
		Title:         c.Query("title"),
		OperName:      c.Query("operName"),
		BusinessType:  queryIntValue(c, "businessType"),
		OperIp:        c.Query("operIp"),
		OperUrl:       c.Query("operUrl"),
		RequestMethod: c.Query("requestMethod"),
		OperatorType:  queryIntValue(c, "operatorType"),
	}
	if s := c.Query("status"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			q.Status = &n
		}
	}
	params := map[string]string{
		"beginTime": c.Query("params[beginTime]"),
		"endTime":   c.Query("params[endTime]"),
	}

	svc := services.NewSysOperLogService()
	pd := page.StartPage(c)
	list, total, err := svc.SelectOperLogList(q, params, pd)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Table(list, total).WriteJson(c)
}

// SysOperlogExport 导出操作日志（对应 export：POST /monitor/operlog/export）
func SysOperlogExport(c *gin.Context) {
	q := &models.SysOperLog{
		Title:         c.Query("title"),
		OperName:      c.Query("operName"),
		BusinessType:  queryIntValue(c, "businessType"),
		OperIp:        c.Query("operIp"),
		OperUrl:       c.Query("operUrl"),
		RequestMethod: c.Query("requestMethod"),
		OperatorType:  queryIntValue(c, "operatorType"),
	}
	if s := c.Query("status"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			q.Status = &n
		}
	}
	params := map[string]string{
		"beginTime": c.Query("params[beginTime]"),
		"endTime":   c.Query("params[endTime]"),
	}

	svc := services.NewSysOperLogService()
	list, _, err := svc.SelectOperLogList(q, params, nil)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if err := excel.Export(c, svc.ToExportVo(list), "Sheet1", "操作日志"); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysOperlogRemove 删除操作日志（对应 remove：DELETE /monitor/operlog/{operIds}）
func SysOperlogRemove(c *gin.Context) {
	ids := splitInt64(c.Param("operIds"))
	svc := services.NewSysOperLogService()

	rows, err := svc.DeleteOperLogByIds(ids)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if rows > 0 {
		response.Success().WriteJson(c)
		return
	}
	response.ErrorMsg("操作失败").WriteJson(c)
}

// SysOperlogClean 清空操作日志（对应 clean：DELETE /monitor/operlog/clean）
func SysOperlogClean(c *gin.Context) {
	svc := services.NewSysOperLogService()
	if err := svc.CleanOperLog(); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Success().WriteJson(c)
}

// queryIntValue 查询参数转 int
func queryIntValue(c *gin.Context, key string) int {
	n, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return 0
	}
	return n
}
