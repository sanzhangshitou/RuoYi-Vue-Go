// Package controllers 监控模块控制器（对应 Java 版 com.ruoyi.web.controller.monitor）。
// 本文件对应 SysJobLogController（调度日志操作处理）。
package controllers

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Infrastructure/excel"
	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/Quartz"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"
	"ruoyi/app/Support/response"
)

// jobLogListQuery 列表查询参数（对应 SysJobLog 作为查询入参时的过滤字段与 BaseEntity.params 时间范围）
type jobLogListQuery struct {
	JobName      string `form:"jobName"`
	JobGroup     string `form:"jobGroup"`
	Status       string `form:"status"`
	InvokeTarget string `form:"invokeTarget"`
	BeginTime    string `form:"params[beginTime]"`
	EndTime      string `form:"params[endTime]"`
}

// jobLogExportRow 导出行（对应 SysJobLog 上的 @Excel 注解；readConverterExp 的字典转换在构造时完成）
type jobLogExportRow struct {
	JobLogId      int64  `excel:"日志序号"`
	JobName       string `excel:"任务名称"`
	JobGroup      string `excel:"任务组名"`
	InvokeTarget  string `excel:"调用目标字符串"`
	JobMessage    string `excel:"日志信息"`
	Status        string `excel:"执行状态"`
	ExceptionInfo string `excel:"异常信息"`
}

// jobLogStatusText 执行状态字典（对应 @Excel readConverterExp = "0=正常,1=失败"）
var jobLogStatusText = map[string]string{"0": "正常", "1": "失败"}

// SysJobLogList 查询定时任务调度日志列表（对应 SysJobLogController.list：GET /monitor/jobLog/list）
func SysJobLogList(c *gin.Context) {
	q, params := jobLogParseQuery(c)
	list, total, err := services.JobLogServiceInstance().SelectJobLogPageList(q, params, page.StartPage(c))
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Table(list, total).WriteJson(c)
}

// SysJobLogExport 导出定时任务调度日志列表（对应 SysJobLogController.export：POST /monitor/jobLog/export）
func SysJobLogExport(c *gin.Context) {
	q, params := jobLogParseQuery(c)
	list, err := services.JobLogServiceInstance().SelectJobLogList(q, params)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	rows := make([]jobLogExportRow, 0, len(list))
	for i := range list {
		rows = append(rows, jobLogExportRow{
			JobLogId:      list[i].JobLogId,
			JobName:       list[i].JobName,
			JobGroup:      list[i].JobGroup,
			InvokeTarget:  list[i].InvokeTarget,
			JobMessage:    list[i].JobMessage,
			Status:        jobTextOrRaw(jobLogStatusText, list[i].Status),
			ExceptionInfo: list[i].ExceptionInfo,
		})
	}
	filename := "调度日志_" + time.Now().Format("20060102150405")
	if err := excel.Export(c, rows, "调度日志", filename); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysJobLogInfo 根据调度编号获取详细信息（对应 SysJobLogController.getInfo：GET /monitor/jobLog/{jobLogId}）
func SysJobLogInfo(c *gin.Context) {
	jobLogId, _ := strconv.ParseInt(c.Param("jobLogId"), 10, 64)
	log, err := services.JobLogServiceInstance().SelectJobLogById(jobLogId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(log).WriteJson(c)
}

// SysJobLogRemove 删除定时任务调度日志（对应 SysJobLogController.remove：DELETE /monitor/jobLog/{jobLogIds}）
func SysJobLogRemove(c *gin.Context) {
	jobLogIds, err := jobParseIds(c.Param("jobLogIds"))
	if err != nil {
		panic(exception.NewBizError("参数不合法"))
	}
	rows, err := services.JobLogServiceInstance().DeleteJobLogByIds(jobLogIds)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	jobToAjax(rows).WriteJson(c)
}

// SysJobLogClean 清空定时任务调度日志（对应 SysJobLogController.clean：DELETE /monitor/jobLog/clean）
func SysJobLogClean(c *gin.Context) {
	if err := services.JobLogServiceInstance().CleanJobLog(); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Success().WriteJson(c)
}

// jobLogParseQuery 解析列表查询参数（过滤字段 + params.beginTime/params.endTime）
func jobLogParseQuery(c *gin.Context) (*models.SysJobLog, map[string]string) {
	var query jobLogListQuery
	_ = c.ShouldBindQuery(&query)
	q := &models.SysJobLog{
		JobName:      query.JobName,
		JobGroup:     query.JobGroup,
		Status:       query.Status,
		InvokeTarget: query.InvokeTarget,
	}
	params := map[string]string{
		"beginTime": query.BeginTime,
		"endTime":   query.EndTime,
	}
	return q, params
}
