// Package controllers 控制器层。
// 本文件对应 Java 版 SysDictTypeController + SysDictDataController。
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

// rangeQueryParams 查询附加时间参数（对应 params[beginTime]/params[endTime]）
func rangeQueryParams(c *gin.Context) map[string]string {
	return map[string]string{
		"beginTime": c.Query("params[beginTime]"),
		"endTime":   c.Query("params[endTime]"),
	}
}

// SysDictTypeList 查询字典类型列表（对应 list：GET /system/dict/type/list）
func SysDictTypeList(c *gin.Context) {
	var q models.SysDictType
	_ = c.ShouldBind(&q)

	svc := services.NewDictTypeService()
	list, err := svc.SelectDictTypeList(&q, rangeQueryParams(c))
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	// 对应 startPage() 分页（内存分页以保持与 Java 一致的返回结构）
	pd := page.StartPage(c)
	total := int64(len(list))
	start := pd.Offset()
	if start > len(list) {
		start = len(list)
	}
	end := start + pd.Limit()
	if pd.PageNum > 0 && end > len(list) {
		end = len(list)
	}
	rows := list
	if pd.PageNum > 0 {
		rows = list[start:end]
	}
	response.Table(rows, total).WriteJson(c)
}

// SysDictTypeExport 导出字典类型（对应 export：POST /system/dict/type/export）
func SysDictTypeExport(c *gin.Context) {
	var q models.SysDictType
	_ = c.ShouldBind(&q)

	svc := services.NewDictTypeService()
	list, err := svc.SelectDictTypeList(&q, rangeQueryParams(c))
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if err := excel.Export(c, svc.BuildDictTypeExportRows(list), excelSheet, "字典类型"); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysDictTypeGetInfo 查询字典类型详细（对应 getInfo：GET /system/dict/type/{dictId}）
func SysDictTypeGetInfo(c *gin.Context) {
	dictId := pathInt64(c, "dictId")
	svc := services.NewDictTypeService()

	t, err := svc.SelectDictTypeById(dictId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(t).WriteJson(c)
}

// SysDictTypeAdd 新增字典类型（对应 add：POST /system/dict/type）
func SysDictTypeAdd(c *gin.Context) {
	var t models.SysDictType
	if err := c.ShouldBindJSON(&t); err != nil {
		panic(exception.NewBizError("字典信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewDictTypeService()

	if !svc.CheckDictTypeUnique(&t) {
		response.ErrorMsg("新增字典'" + t.DictName + "'失败，字典类型已存在").WriteJson(c)
		return
	}
	t.CreateBy = loginUser.User.UserName
	rows, err := svc.InsertDictType(&t)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysDictTypeEdit 修改字典类型（对应 edit：PUT /system/dict/type）
func SysDictTypeEdit(c *gin.Context) {
	var t models.SysDictType
	if err := c.ShouldBindJSON(&t); err != nil {
		panic(exception.NewBizError("字典信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewDictTypeService()

	if !svc.CheckDictTypeUnique(&t) {
		response.ErrorMsg("修改字典'" + t.DictName + "'失败，字典类型已存在").WriteJson(c)
		return
	}
	t.UpdateBy = loginUser.User.UserName
	rows, err := svc.UpdateDictType(&t)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysDictTypeRemove 删除字典类型（对应 remove：DELETE /system/dict/type/{dictIds}）
func SysDictTypeRemove(c *gin.Context) {
	dictIds := pathInt64List(c, "dictIds")
	svc := services.NewDictTypeService()

	if err := svc.DeleteDictTypeByIds(dictIds); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Success().WriteJson(c)
}

// SysDictTypeRefreshCache 刷新字典缓存（对应 refreshCache：DELETE /system/dict/type/refreshCache）
func SysDictTypeRefreshCache(c *gin.Context) {
	svc := services.NewDictTypeService()
	svc.ResetDictCache()
	response.Success().WriteJson(c)
}

// SysDictTypeOptionSelect 获取字典选择框列表（对应 optionselect：GET /system/dict/type/optionselect）
func SysDictTypeOptionSelect(c *gin.Context) {
	svc := services.NewDictTypeService()
	list, err := svc.SelectDictTypeAll()
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(list).WriteJson(c)
}

// SysDictDataList 查询字典数据列表（对应 SysDictDataController.list：GET /system/dict/data/list）
func SysDictDataList(c *gin.Context) {
	var q models.SysDictData
	_ = c.ShouldBind(&q)

	svc := services.NewDictDataService()
	list, err := svc.SelectDictDataList(&q)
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

// SysDictDataExport 导出字典数据（对应 export：POST /system/dict/data/export）
func SysDictDataExport(c *gin.Context) {
	var q models.SysDictData
	_ = c.ShouldBind(&q)

	svc := services.NewDictDataService()
	list, err := svc.SelectDictDataList(&q)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if err := excel.Export(c, svc.BuildDictDataExportRows(list), excelSheet, "字典数据"); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysDictDataGetInfo 查询字典数据详细（对应 getInfo：GET /system/dict/data/{dictCode}）
func SysDictDataGetInfo(c *gin.Context) {
	dictCode := pathInt64(c, "dictCode")
	svc := services.NewDictDataService()

	d, err := svc.SelectDictDataById(dictCode)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(d).WriteJson(c)
}

// SysDictDataByType 根据字典类型查询字典数据（对应 dictType：GET /system/dict/data/type/{dictType}）
func SysDictDataByType(c *gin.Context) {
	dictType := c.Param("dictType")
	svc := services.NewDictTypeService()

	data := svc.SelectDictDataByType(dictType)
	if data == nil {
		data = []models.SysDictData{}
	}
	response.SuccessData(data).WriteJson(c)
}

// SysDictDataAdd 新增字典数据（对应 add：POST /system/dict/data）
func SysDictDataAdd(c *gin.Context) {
	var d models.SysDictData
	if err := c.ShouldBindJSON(&d); err != nil {
		panic(exception.NewBizError("字典数据不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewDictDataService()

	d.CreateBy = loginUser.User.UserName
	rows, err := svc.InsertDictData(&d)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysDictDataEdit 修改字典数据（对应 edit：PUT /system/dict/data）
func SysDictDataEdit(c *gin.Context) {
	var d models.SysDictData
	if err := c.ShouldBindJSON(&d); err != nil {
		panic(exception.NewBizError("字典数据不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewDictDataService()

	d.UpdateBy = loginUser.User.UserName
	rows, err := svc.UpdateDictData(&d)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysDictDataRemove 删除字典数据（对应 remove：DELETE /system/dict/data/{dictCodes}）
func SysDictDataRemove(c *gin.Context) {
	dictCodes := pathInt64List(c, "dictCodes")
	svc := services.NewDictDataService()

	if err := svc.DeleteDictDataByIds(dictCodes); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Success().WriteJson(c)
}
