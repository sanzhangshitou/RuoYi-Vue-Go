// Package controllers 监控模块控制器（对应 Java 版 com.ruoyi.web.controller.monitor）。
// 本文件对应 SysJobController（定时任务信息操作处理）。
package controllers

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Console"
	tasks "ruoyi/app/Console/Tasks"
	"ruoyi/app/Http/Middleware"
	"ruoyi/app/Infrastructure/excel"
	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/Quartz"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"
	"ruoyi/app/Support/response"
)

// 调用目标校验常量（对应 com.ruoyi.common.constant.Constants）
var (
	jobLookupRmi   = "rmi:"
	jobLookupLdap  = "ldap:"
	jobLookupLdaps = "ldaps:"
	jobHttp        = "http://"
	jobHttps       = "https://"
	// 定时任务违规的字符（对应 Constants.JOB_ERROR_STR）
	jobErrorStrs = []string{
		"java.net.URL", "javax.naming.InitialContext", "org.yaml.snakeyaml",
		"org.springframework", "org.apache", "com.ruoyi.common.utils.file",
		"com.ruoyi.common.config", "com.ruoyi.generator",
	}
)

// jobListQuery 列表查询参数（对应 SysJob 作为查询入参时的过滤字段）
type jobListQuery struct {
	JobName      string `form:"jobName"`
	JobGroup     string `form:"jobGroup"`
	Status       string `form:"status"`
	InvokeTarget string `form:"invokeTarget"`
}

// jobExportRow 导出行（对应 SysJob 上的 @Excel 注解；readConverterExp 的字典转换在构造时完成）
type jobExportRow struct {
	JobId          int64  `excel:"任务序号"`
	JobName        string `excel:"任务名称"`
	JobGroup       string `excel:"任务组名"`
	InvokeTarget   string `excel:"调用目标字符串"`
	CronExpression string `excel:"执行表达式"`
	MisfirePolicy  string `excel:"计划策略"`
	Concurrent     string `excel:"并发执行"`
	Status         string `excel:"任务状态"`
}

// readConverterExp 字典（对应 SysJob 各字段的 readConverterExp 配置）
var (
	jobMisfirePolicyText = map[string]string{"0": "默认", "1": "立即触发执行", "2": "触发一次执行", "3": "不触发立即执行"}
	jobConcurrentText    = map[string]string{"0": "允许", "1": "禁止"}
	jobStatusText        = map[string]string{"0": "正常", "1": "暂停"}
)

// SysJobList 查询定时任务列表（对应 SysJobController.list：GET /monitor/job/list）
func SysJobList(c *gin.Context) {
	var query jobListQuery
	_ = c.ShouldBindQuery(&query)
	q := &models.SysJob{
		JobName:      query.JobName,
		JobGroup:     query.JobGroup,
		Status:       query.Status,
		InvokeTarget: query.InvokeTarget,
	}
	list, total, err := services.JobServiceInstance().SelectJobPageList(q, page.StartPage(c))
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Table(list, total).WriteJson(c)
}

// SysJobExport 导出定时任务列表（对应 SysJobController.export：POST /monitor/job/export）
func SysJobExport(c *gin.Context) {
	var query jobListQuery
	_ = c.ShouldBindQuery(&query)
	q := &models.SysJob{
		JobName:      query.JobName,
		JobGroup:     query.JobGroup,
		Status:       query.Status,
		InvokeTarget: query.InvokeTarget,
	}
	list, err := services.JobServiceInstance().SelectJobList(q)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	rows := make([]jobExportRow, 0, len(list))
	for i := range list {
		rows = append(rows, newJobExportRow(&list[i]))
	}
	filename := "定时任务_" + time.Now().Format("20060102150405")
	if err := excel.Export(c, rows, "定时任务", filename); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysJobInfo 获取定时任务详细信息（对应 SysJobController.getInfo：GET /monitor/job/{jobId}）
func SysJobInfo(c *gin.Context) {
	jobId, _ := strconv.ParseInt(c.Param("jobId"), 10, 64)
	job, err := services.JobServiceInstance().SelectJobById(jobId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	ajax := response.SuccessData(job)
	if job != nil && job.CronExpression != "" {
		// 对应 SysJob.getNextValidTime（@JsonFormat yyyy-MM-dd HH:mm:ss）
		if next, err := console.CronNextTime(job.CronExpression); err == nil {
			ajax = ajax.With("nextValidTime", next.Format("2006-01-02 15:04:05"))
		}
	}
	ajax.WriteJson(c)
}

// SysJobAdd 新增定时任务（对应 SysJobController.add：POST /monitor/job）
func SysJobAdd(c *gin.Context) {
	var job models.SysJob
	if err := c.ShouldBindJSON(&job); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if msg := jobValidate("新增任务", &job); msg != "" {
		response.ErrorMsg(msg).WriteJson(c)
		return
	}
	job.CreateBy = jobCurrentUsername(c)
	rows, err := services.JobServiceInstance().InsertJob(&job)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	jobToAjax(rows).WriteJson(c)
}

// SysJobEdit 修改定时任务（对应 SysJobController.edit：PUT /monitor/job）
func SysJobEdit(c *gin.Context) {
	var job models.SysJob
	if err := c.ShouldBindJSON(&job); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if msg := jobValidate("修改任务", &job); msg != "" {
		response.ErrorMsg(msg).WriteJson(c)
		return
	}
	job.UpdateBy = jobCurrentUsername(c)
	rows, err := services.JobServiceInstance().UpdateJob(&job)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	jobToAjax(rows).WriteJson(c)
}

// SysJobChangeStatus 定时任务状态修改（对应 SysJobController.changeStatus：PUT /monitor/job/changeStatus）
func SysJobChangeStatus(c *gin.Context) {
	var body models.SysJob
	if err := c.ShouldBindJSON(&body); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	newJob, err := services.JobServiceInstance().SelectJobById(body.JobId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if newJob == nil {
		response.ErrorMsg("操作失败").WriteJson(c)
		return
	}
	newJob.Status = body.Status
	rows, err := services.JobServiceInstance().ChangeStatus(newJob)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	jobToAjax(rows).WriteJson(c)
}

// SysJobRun 定时任务立即执行一次（对应 SysJobController.run：PUT /monitor/job/run）
func SysJobRun(c *gin.Context) {
	var body models.SysJob
	if err := c.ShouldBindJSON(&body); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if services.JobServiceInstance().Run(&body) {
		response.Success().WriteJson(c)
		return
	}
	response.ErrorMsg("任务不存在或已过期！").WriteJson(c)
}

// SysJobRemove 删除定时任务（对应 SysJobController.remove：DELETE /monitor/job/{jobIds}）
func SysJobRemove(c *gin.Context) {
	jobIds, err := jobParseIds(c.Param("jobIds"))
	if err != nil {
		panic(exception.NewBizError("参数不合法"))
	}
	if err := services.JobServiceInstance().DeleteJobByIds(jobIds); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Success().WriteJson(c)
}

// jobValidate 新增/修改任务校验链（对应 SysJobController.add/edit 中的顺序校验，返回空串表示通过）
func jobValidate(action string, job *models.SysJob) string {
	// Cron 表达式校验（对应 CronUtils.isValid）
	if !console.CronIsValid(job.CronExpression) {
		return action + "'" + job.JobName + "'失败，Cron表达式不正确"
	}
	target := job.InvokeTarget
	// 目标字符串不允许 rmi 调用
	if jobContainsIgnoreCase(target, jobLookupRmi) {
		return action + "'" + job.JobName + "'失败，目标字符串不允许'rmi'调用"
	}
	// 目标字符串不允许 ldap(s) 调用
	if jobContainsAnyIgnoreCase(target, jobLookupLdap, jobLookupLdaps) {
		return action + "'" + job.JobName + "'失败，目标字符串不允许'ldap(s)'调用"
	}
	// 目标字符串不允许 http(s) 调用
	if jobContainsAnyIgnoreCase(target, jobHttp, jobHttps) {
		return action + "'" + job.JobName + "'失败，目标字符串不允许'http(s)'调用"
	}
	// 目标字符串存在违规（对应 Constants.JOB_ERROR_STR）
	if jobContainsAnyIgnoreCase(target, jobErrorStrs...) {
		return action + "'" + job.JobName + "'失败，目标字符串存在违规"
	}
	// 白名单校验（对应 ScheduleUtils.whiteList）
	if !tasks.WhiteList(target) {
		return action + "'" + job.JobName + "'失败，目标字符串不在白名单内"
	}
	return ""
}

// jobToAjax 操作结果响应（对应 BaseController.toAjax）
func jobToAjax(rows int64) response.Ajax {
	if rows > 0 {
		return response.Success()
	}
	return response.ErrorMsg("操作失败")
}

// jobCurrentUsername 当前登录用户名（对应 BaseController.getUsername）
func jobCurrentUsername(c *gin.Context) string {
	if loginUser := middleware.GetLoginUser(c); loginUser != nil && loginUser.User != nil {
		return loginUser.User.UserName
	}
	return ""
}

// jobParseIds 解析逗号分隔的路径参数 ID 列表
func jobParseIds(s string) ([]int64, error) {
	var ids []int64
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// jobContainsIgnoreCase 忽略大小写包含（对应 StringUtils.containsIgnoreCase）
func jobContainsIgnoreCase(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

// jobContainsAnyIgnoreCase 任一忽略大小写包含（对应 StringUtils.containsAnyIgnoreCase）
func jobContainsAnyIgnoreCase(s string, subs ...string) bool {
	for _, sub := range subs {
		if jobContainsIgnoreCase(s, sub) {
			return true
		}
	}
	return false
}

// newJobExportRow 构造导出行（对应 ExcelUtil readConverterExp 转换）
func newJobExportRow(j *models.SysJob) jobExportRow {
	return jobExportRow{
		JobId:          j.JobId,
		JobName:        j.JobName,
		JobGroup:       j.JobGroup,
		InvokeTarget:   j.InvokeTarget,
		CronExpression: j.CronExpression,
		MisfirePolicy:  jobTextOrRaw(jobMisfirePolicyText, j.MisfirePolicy),
		Concurrent:     jobTextOrRaw(jobConcurrentText, j.Concurrent),
		Status:         jobTextOrRaw(jobStatusText, j.Status),
	}
}

// jobTextOrRaw 字典转换，无匹配时返回原值（对应 ExcelUtil.convertByExp）
func jobTextOrRaw(m map[string]string, v string) string {
	if t, ok := m[v]; ok {
		return t
	}
	return v
}
