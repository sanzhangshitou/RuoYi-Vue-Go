// Package controllers 控制器层。
// 本文件对应 Java 版 SysNoticeController（通知公告 + 公告已读）。
package controllers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Http/Middleware"
	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/System"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"
	"ruoyi/app/Support/response"
)

// SysNoticeList 获取通知公告列表（对应 list：GET /system/notice/list）
func SysNoticeList(c *gin.Context) {
	var q models.SysNotice
	_ = c.ShouldBind(&q)
	params := map[string]string{
		"beginTime": c.Query("params[beginTime]"),
		"endTime":   c.Query("params[endTime]"),
	}

	svc := services.NewSysNoticeService()
	list, err := svc.SelectNoticeList(&q, params)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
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

// SysNoticeGetInfo 根据公告编号获取详细信息（对应 getInfo：GET /system/notice/{noticeId}）
func SysNoticeGetInfo(c *gin.Context) {
	noticeId := pathInt64(c, "noticeId")
	svc := services.NewSysNoticeService()

	n, err := svc.SelectNoticeById(noticeId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(n).WriteJson(c)
}

// SysNoticeAdd 新增通知公告（对应 add：POST /system/notice）
func SysNoticeAdd(c *gin.Context) {
	var n models.SysNotice
	if err := c.ShouldBindJSON(&n); err != nil {
		panic(exception.NewBizError("公告信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysNoticeService()

	n.CreateBy = loginUser.User.UserName
	rows, err := svc.InsertNotice(&n)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysNoticeEdit 修改通知公告（对应 edit：PUT /system/notice）
func SysNoticeEdit(c *gin.Context) {
	var n models.SysNotice
	if err := c.ShouldBindJSON(&n); err != nil {
		panic(exception.NewBizError("公告信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysNoticeService()

	n.UpdateBy = loginUser.User.UserName
	rows, err := svc.UpdateNotice(&n)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysNoticeListTop 首页顶部公告列表（对应 listTop：GET /system/notice/listTop，最多5条带已读标记）
func SysNoticeListTop(c *gin.Context) {
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysNoticeReadService()

	list, err := svc.SelectNoticeListWithReadStatus(loginUser.UserId, 5)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	unreadCount := 0
	for _, n := range list {
		if !n.IsRead {
			unreadCount++
		}
	}
	ajax := response.SuccessData(list)
	ajax.With("unreadCount", unreadCount)
	ajax.WriteJson(c)
}

// SysNoticeMarkRead 标记公告已读（对应 markRead：POST /system/notice/markRead）
func SysNoticeMarkRead(c *gin.Context) {
	noticeId, _ := strconv.ParseInt(queryValue(c, "noticeId"), 10, 64)
	loginUser := middleware.GetLoginUser(c)

	services.NewSysNoticeReadService().MarkRead(noticeId, loginUser.UserId)
	response.Success().WriteJson(c)
}

// SysNoticeMarkReadAll 批量标记已读（对应 markReadAll：POST /system/notice/markReadAll）
func SysNoticeMarkReadAll(c *gin.Context) {
	ids := queryInt64List(c, "ids")
	loginUser := middleware.GetLoginUser(c)

	services.NewSysNoticeReadService().MarkReadBatch(loginUser.UserId, ids)
	response.Success().WriteJson(c)
}

// SysNoticeReadUsers 已读用户列表数据（对应 readUsersList：GET /system/notice/readUsers/list）
func SysNoticeReadUsers(c *gin.Context) {
	noticeId, _ := strconv.ParseInt(queryValue(c, "noticeId"), 10, 64)
	searchValue := queryValue(c, "searchValue")

	svc := services.NewSysNoticeReadService()
	list, err := svc.SelectReadUsersByNoticeId(noticeId, searchValue)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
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

// SysNoticeRemove 删除通知公告（对应 remove：DELETE /system/notice/{noticeIds}）
func SysNoticeRemove(c *gin.Context) {
	noticeIds := pathInt64List(c, "noticeIds")

	// 删除公告时先清理已读记录（对应 noticeReadService.deleteByNoticeIds）
	services.NewSysNoticeReadService().DeleteByNoticeIds(noticeIds)
	rows, err := services.NewSysNoticeService().DeleteNoticeByIds(noticeIds)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}
