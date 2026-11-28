// Package controllers 控制器层。
// 本文件对应 Java 版 com.ruoyi.web.controller.system.SysDeptController。
package controllers

import (
	"strings"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Http/Middleware"
	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/System"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/response"
)

// SysDeptList 获取部门列表（对应 SysDeptController.list：GET /system/dept/list）
func SysDeptList(c *gin.Context) {
	var dept models.SysDept
	_ = c.ShouldBind(&dept)
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewSysDeptService()
	depts, err := svc.SelectDeptList(&dept, loginUser.User)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(depts).WriteJson(c)
}

// SysDeptExcludeChild 查询部门列表（排除节点）（对应 excludeChild：GET /system/dept/list/exclude/{deptId}）
func SysDeptExcludeChild(c *gin.Context) {
	deptId := pathInt64(c, "deptId")
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewSysDeptService()
	depts, err := svc.SelectDeptList(&models.SysDept{}, loginUser.User)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	// 排除自己以及所有子孙节点（对应 depts.removeIf(...)）
	filtered := make([]models.SysDept, 0, len(depts))
	for _, d := range depts {
		if d.DeptId == deptId {
			continue
		}
		if containsString(strings.Split(d.Ancestors, ","), itoa64(deptId)) {
			continue
		}
		filtered = append(filtered, d)
	}
	response.SuccessData(filtered).WriteJson(c)
}

// SysDeptGetInfo 根据部门编号获取详细信息（对应 getInfo：GET /system/dept/{deptId}）
func SysDeptGetInfo(c *gin.Context) {
	deptId := pathInt64(c, "deptId")
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysDeptService()

	svc.CheckDeptDataScope(deptId, loginUser.User)
	dept, err := svc.SelectDeptById(deptId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(dept).WriteJson(c)
}

// SysDeptAdd 新增部门（对应 add：POST /system/dept）
func SysDeptAdd(c *gin.Context) {
	var dept models.SysDept
	if err := c.ShouldBindJSON(&dept); err != nil {
		panic(exception.NewBizError("部门信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysDeptService()

	svc.ValidateDept(&dept)
	if !svc.CheckDeptNameUnique(&dept) {
		response.ErrorMsg("新增部门'" + dept.DeptName + "'失败，部门名称已存在").WriteJson(c)
		return
	}
	dept.CreateBy = loginUser.User.UserName
	rows, err := svc.InsertDept(&dept)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysDeptEdit 修改部门（对应 edit：PUT /system/dept）
func SysDeptEdit(c *gin.Context) {
	var dept models.SysDept
	if err := c.ShouldBindJSON(&dept); err != nil {
		panic(exception.NewBizError("部门信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysDeptService()

	svc.ValidateDept(&dept)
	svc.CheckDeptDataScope(dept.DeptId, loginUser.User)
	if !svc.CheckDeptNameUnique(&dept) {
		response.ErrorMsg("修改部门'" + dept.DeptName + "'失败，部门名称已存在").WriteJson(c)
		return
	} else if dept.ParentId == dept.DeptId {
		response.ErrorMsg("修改部门'" + dept.DeptName + "'失败，上级部门不能是自己").WriteJson(c)
		return
	} else if dept.Status == "1" {
		// 停用前检查是否存在未停用的子部门
		children, err := svc.SelectNormalChildrenDeptById(dept.DeptId)
		if err != nil {
			panic(exception.NewBizError(err.Error()))
		}
		if children > 0 {
			response.ErrorMsg("该部门包含未停用的子部门！").WriteJson(c)
			return
		}
	}
	dept.UpdateBy = loginUser.User.UserName
	rows, err := svc.UpdateDept(&dept)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysDeptUpdateSort 保存部门排序（对应 updateSort：PUT /system/dept/updateSort）
func SysDeptUpdateSort(c *gin.Context) {
	var body struct {
		DeptIds   string `json:"deptIds"`
		OrderNums string `json:"orderNums"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		panic(exception.NewBizError("参数不完整"))
	}
	svc := services.NewSysDeptService()
	if err := svc.UpdateDeptSort(strings.Split(body.DeptIds, ","), strings.Split(body.OrderNums, ",")); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Success().WriteJson(c)
}

// SysDeptRemove 删除部门（对应 remove：DELETE /system/dept/{deptId}）
func SysDeptRemove(c *gin.Context) {
	deptId := pathInt64(c, "deptId")
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysDeptService()

	if svc.HasChildByDeptId(deptId) {
		warn("存在下级部门,不允许删除").WriteJson(c)
		return
	}
	if svc.CheckDeptExistUser(deptId) {
		warn("部门存在用户,不允许删除").WriteJson(c)
		return
	}
	svc.CheckDeptDataScope(deptId, loginUser.User)
	rows, err := svc.DeleteDeptById(deptId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// containsString 字符串集合包含判断
func containsString(list []string, v string) bool {
	for _, item := range list {
		if strings.TrimSpace(item) == v {
			return true
		}
	}
	return false
}

// itoa64 int64 转字符串
func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
