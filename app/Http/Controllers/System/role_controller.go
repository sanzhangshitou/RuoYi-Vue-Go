// Package controllers 控制器层。
// 本文件对应 Java 版 com.ruoyi.web.controller.system.SysRoleController。
package controllers

import (
	"github.com/gin-gonic/gin"

	"ruoyi/app/Http/Middleware"
	"ruoyi/app/Infrastructure/excel"
	models "ruoyi/app/Models/System"
	auth "ruoyi/app/Services/Auth"
	services "ruoyi/app/Services/System"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"
	"ruoyi/app/Support/response"
)

// SysRoleList 获取角色列表（对应 SysRoleController.list：GET /system/role/list）
func SysRoleList(c *gin.Context) {
	var role models.SysRole
	_ = c.ShouldBind(&role)
	bindQueryParams(c, &role.Base)
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewSysRoleService()
	pd := page.StartPage(c)
	list, total, err := svc.SelectRoleList(&role, loginUser.User, pd)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Table(list, total).WriteJson(c)
}

// SysRoleExport 导出角色数据（对应 SysRoleController.export：POST /system/role/export）
func SysRoleExport(c *gin.Context) {
	var role models.SysRole
	_ = c.ShouldBind(&role)
	bindQueryParams(c, &role.Base)
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewSysRoleService()
	list, _, err := svc.SelectRoleList(&role, loginUser.User, nil)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if err := excel.Export(c, svc.BuildRoleExportRows(list), excelSheet, "角色数据"); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysRoleGetInfo 根据角色编号获取详细信息（对应 SysRoleController.getInfo：GET /system/role/{roleId}）
func SysRoleGetInfo(c *gin.Context) {
	roleId := pathInt64(c, "roleId")
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewSysRoleService()
	svc.CheckRoleDataScope([]int64{roleId}, loginUser.User)
	role, err := svc.SelectRoleById(roleId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(role).WriteJson(c)
}

// SysRoleAdd 新增角色（对应 SysRoleController.add：POST /system/role）
func SysRoleAdd(c *gin.Context) {
	var role models.SysRole
	if err := c.ShouldBindJSON(&role); err != nil {
		panic(exception.NewBizError("角色信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysRoleService()

	svc.ValidateRole(&role)
	if !svc.CheckRoleNameUnique(&role) {
		response.ErrorMsg("新增角色'" + role.RoleName + "'失败，角色名称已存在").WriteJson(c)
		return
	} else if !svc.CheckRoleKeyUnique(&role) {
		response.ErrorMsg("新增角色'" + role.RoleName + "'失败，角色权限已存在").WriteJson(c)
		return
	}
	role.CreateBy = loginUser.User.UserName
	rows, err := svc.InsertRole(&role)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysRoleEdit 修改保存角色（对应 SysRoleController.edit：PUT /system/role）
func SysRoleEdit(c *gin.Context) {
	var role models.SysRole
	if err := c.ShouldBindJSON(&role); err != nil {
		panic(exception.NewBizError("角色信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysRoleService()

	svc.ValidateRole(&role)
	svc.CheckRoleAllowed(&role)
	svc.CheckRoleDataScope([]int64{role.RoleId}, loginUser.User)
	if !svc.CheckRoleNameUnique(&role) {
		response.ErrorMsg("修改角色'" + role.RoleName + "'失败，角色名称已存在").WriteJson(c)
		return
	} else if !svc.CheckRoleKeyUnique(&role) {
		response.ErrorMsg("修改角色'" + role.RoleName + "'失败，角色权限已存在").WriteJson(c)
		return
	}
	role.UpdateBy = loginUser.User.UserName

	rows, err := svc.UpdateRole(&role)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if rows > 0 {
		// 刷新所有持有该角色的在线用户权限
		auth.RefreshPermissionByRoleId(role.RoleId)
		response.Success().WriteJson(c)
		return
	}
	response.ErrorMsg("修改角色'" + role.RoleName + "'失败，请联系管理员").WriteJson(c)
}

// SysRoleDataScope 修改保存数据权限（对应 SysRoleController.dataScope：PUT /system/role/dataScope）
func SysRoleDataScope(c *gin.Context) {
	var role models.SysRole
	if err := c.ShouldBindJSON(&role); err != nil {
		panic(exception.NewBizError("角色信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysRoleService()

	svc.CheckRoleAllowed(&role)
	svc.CheckRoleDataScope([]int64{role.RoleId}, loginUser.User)
	rows, err := svc.AuthDataScope(&role)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysRoleChangeStatus 状态修改（对应 SysRoleController.changeStatus：PUT /system/role/changeStatus）
func SysRoleChangeStatus(c *gin.Context) {
	var role models.SysRole
	if err := c.ShouldBindJSON(&role); err != nil {
		panic(exception.NewBizError("角色信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysRoleService()

	svc.CheckRoleAllowed(&role)
	svc.CheckRoleDataScope([]int64{role.RoleId}, loginUser.User)
	role.UpdateBy = loginUser.User.UserName
	rows, err := svc.UpdateRoleStatus(&role)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysRoleRemove 删除角色（对应 SysRoleController.remove：DELETE /system/role/{roleIds}）
func SysRoleRemove(c *gin.Context) {
	roleIds := pathInt64List(c, "roleIds")
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysRoleService()

	rows, err := svc.DeleteRoleByIds(roleIds, loginUser.User)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysRoleOptionSelect 获取角色选择框列表（对应 SysRoleController.optionselect：GET /system/role/optionselect）
func SysRoleOptionSelect(c *gin.Context) {
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysRoleService()

	roles, err := svc.SelectRoleAll(loginUser.User)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(roles).WriteJson(c)
}

// SysRoleAllocatedList 查询已分配用户角色列表（对应 allocatedList：GET /system/role/authUser/allocatedList）
func SysRoleAllocatedList(c *gin.Context) {
	var user models.SysUser
	_ = c.ShouldBind(&user)
	bindQueryParams(c, &user.Base)
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewSysUserService()
	pd := page.StartPage(c)
	list, total, err := svc.SelectAllocatedList(&user, loginUser.User, pd)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Table(list, total).WriteJson(c)
}

// SysRoleUnallocatedList 查询未分配用户角色列表（对应 unallocatedList：GET /system/role/authUser/unallocatedList）
func SysRoleUnallocatedList(c *gin.Context) {
	var user models.SysUser
	_ = c.ShouldBind(&user)
	bindQueryParams(c, &user.Base)
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewSysUserService()
	pd := page.StartPage(c)
	list, total, err := svc.SelectUnallocatedList(&user, loginUser.User, pd)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Table(list, total).WriteJson(c)
}

// sysUserRoleBody 用户角色关联请求体（对应 Java 版 SysUserRole）
type sysUserRoleBody struct {
	UserId int64 `json:"userId"`
	RoleId int64 `json:"roleId"`
}

// SysRoleCancelAuthUser 取消授权用户（对应 cancelAuthUser：PUT /system/role/authUser/cancel）
func SysRoleCancelAuthUser(c *gin.Context) {
	var body sysUserRoleBody
	if err := c.ShouldBindJSON(&body); err != nil {
		panic(exception.NewBizError("参数不完整"))
	}
	svc := services.NewSysRoleService()
	rows, err := svc.DeleteAuthUser(body.UserId, body.RoleId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysRoleCancelAuthUserAll 批量取消授权用户（对应 cancelAuthUserAll：PUT /system/role/authUser/cancelAll）
func SysRoleCancelAuthUserAll(c *gin.Context) {
	roleId, _ := parseInt64(queryValue(c, "roleId"))
	userIds := queryInt64List(c, "userIds")
	svc := services.NewSysRoleService()

	rows, err := svc.DeleteAuthUsers(roleId, userIds)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysRoleSelectAuthUserAll 批量选择用户授权（对应 selectAuthUserAll：PUT /system/role/authUser/selectAll）
func SysRoleSelectAuthUserAll(c *gin.Context) {
	roleId, _ := parseInt64(queryValue(c, "roleId"))
	userIds := queryInt64List(c, "userIds")
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewSysRoleService()

	svc.CheckRoleDataScope([]int64{roleId}, loginUser.User)
	rows, err := svc.InsertAuthUsers(roleId, userIds)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysRoleDeptTree 获取对应角色部门树列表（对应 deptTree：GET /system/role/deptTree/{roleId}）
func SysRoleDeptTree(c *gin.Context) {
	roleId := pathInt64(c, "roleId")
	loginUser := middleware.GetLoginUser(c)
	deptSvc := services.NewSysDeptService()

	checkedKeys, err := deptSvc.SelectDeptListByRoleId(roleId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	depts, err := deptSvc.SelectDeptTreeList(&models.SysDept{}, loginUser.User)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	ajax := response.Success()
	ajax.With("checkedKeys", checkedKeys)
	ajax.With("depts", depts)
	ajax.WriteJson(c)
}
