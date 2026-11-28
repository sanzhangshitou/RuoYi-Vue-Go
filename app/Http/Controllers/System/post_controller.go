// Package controllers 控制器层。
// 本文件对应 Java 版 com.ruoyi.web.controller.system.SysPostController。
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

// SysPostList 获取岗位列表（对应 SysPostController.list：GET /system/post/list）
func SysPostList(c *gin.Context) {
	var post models.SysPost
	_ = c.ShouldBind(&post)

	svc := services.NewSysPostService()
	pd := page.StartPage(c)
	list, total, err := svc.SelectPostList(&post, pd)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Table(list, total).WriteJson(c)
}

// SysPostExport 导出岗位数据（对应 export：POST /system/post/export）
func SysPostExport(c *gin.Context) {
	var post models.SysPost
	_ = c.ShouldBind(&post)

	svc := services.NewSysPostService()
	list, _, err := svc.SelectPostList(&post, nil)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if err := excel.Export(c, svc.BuildPostExportRows(list), excelSheet, "岗位数据"); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysPostGetInfo 根据岗位编号获取详细信息（对应 getInfo：GET /system/post/{postId}）
func SysPostGetInfo(c *gin.Context) {
	postId := pathInt64(c, "postId")
	svc := services.NewSysPostService()

	post, err := svc.SelectPostById(postId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(post).WriteJson(c)
}

// SysPostAdd 新增岗位（对应 add：POST /system/post）
func SysPostAdd(c *gin.Context) {
	var post models.SysPost
	if err := c.ShouldBindJSON(&post); err != nil {
		panic(exception.NewBizError("岗位信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysPostService()

	svc.ValidatePost(&post)
	if !svc.CheckPostNameUnique(&post) {
		response.ErrorMsg("新增岗位'" + post.PostName + "'失败，岗位名称已存在").WriteJson(c)
		return
	} else if !svc.CheckPostCodeUnique(&post) {
		response.ErrorMsg("新增岗位'" + post.PostName + "'失败，岗位编码已存在").WriteJson(c)
		return
	}
	post.CreateBy = loginUser.User.UserName
	rows, err := svc.InsertPost(&post)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysPostEdit 修改岗位（对应 edit：PUT /system/post）
func SysPostEdit(c *gin.Context) {
	var post models.SysPost
	if err := c.ShouldBindJSON(&post); err != nil {
		panic(exception.NewBizError("岗位信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysPostService()

	svc.ValidatePost(&post)
	if !svc.CheckPostNameUnique(&post) {
		response.ErrorMsg("修改岗位'" + post.PostName + "'失败，岗位名称已存在").WriteJson(c)
		return
	} else if !svc.CheckPostCodeUnique(&post) {
		response.ErrorMsg("修改岗位'" + post.PostName + "'失败，岗位编码已存在").WriteJson(c)
		return
	}
	post.UpdateBy = loginUser.User.UserName
	rows, err := svc.UpdatePost(&post)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysPostRemove 删除岗位（对应 remove：DELETE /system/post/{postIds}）
func SysPostRemove(c *gin.Context) {
	postIds := pathInt64List(c, "postIds")
	svc := services.NewSysPostService()

	rows, err := svc.DeletePostByIds(postIds)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysPostOptionSelect 获取岗位选择框列表（对应 optionselect：GET /system/post/optionselect）
func SysPostOptionSelect(c *gin.Context) {
	svc := services.NewSysPostService()
	posts, err := svc.SelectPostAll()
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(posts).WriteJson(c)
}
