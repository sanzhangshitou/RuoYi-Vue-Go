// Package controllers 控制器层。
// 本文件对应 Java 版 com.ruoyi.web.controller.system.SysUserController。
package controllers

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Http/Middleware"
	"ruoyi/app/Infrastructure/excel"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"
	"ruoyi/app/Support/response"

	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/System"
)

// excelSheet 导出/导入工作表名（excelize 新建文件默认工作表）
const excelSheet = "Sheet1"

// toAjax 操作结果响应（对应 BaseController.toAjax）
func toAjax(rows int64) response.Ajax {
	if rows > 0 {
		return response.Success()
	}
	return response.ErrorMsg("操作失败")
}

// toAjaxInt 操作结果响应（int 版本）
func toAjaxInt(rows int) response.Ajax {
	if rows > 0 {
		return response.Success()
	}
	return response.ErrorMsg("操作失败")
}

// warn 警告响应（对应 BaseController.warn）
func warn(message string) response.Ajax {
	return response.WarnMsg(message)
}

// bindQueryParams 绑定 params[beginTime]/params[endTime] 附加参数（对应 BaseEntity.params）
func bindQueryParams(c *gin.Context, b *models.Base) {
	beginTime := queryValue(c, "params[beginTime]")
	endTime := queryValue(c, "params[endTime]")
	if beginTime != "" || endTime != "" {
		if b.Params == nil {
			b.Params = map[string]any{}
		}
		if beginTime != "" {
			b.Params["beginTime"] = beginTime
		}
		if endTime != "" {
			b.Params["endTime"] = endTime
		}
	}
}

// queryValue 读取请求参数（URL 查询串优先，POST 表单兜底）
func queryValue(c *gin.Context, key string) string {
	if v := c.Query(key); v != "" {
		return v
	}
	return c.PostForm(key)
}

// pathInt64 路径参数转 int64（非法时返回 0）
func pathInt64(c *gin.Context, name string) int64 {
	v, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// pathInt64List 逗号分隔的路径参数转 int64 切片（对应 Java Long[] 路径变量）
func pathInt64List(c *gin.Context, name string) []int64 {
	parts := strings.Split(c.Param(name), ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil && part != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// queryInt64List 逗号分隔的查询参数转 int64 切片（对应 Java Long[] 表单参数）
func queryInt64List(c *gin.Context, key string) []int64 {
	raw := queryValue(c, key)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// containsInt64 集合包含判断（对应 ArrayUtils.contains）
func containsInt64(list []int64, v int64) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// parseInt64 字符串转 int64
func parseInt64(s string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(s), 10, 64)
}

// SysUserList 获取用户列表（对应 SysUserController.list：GET /system/user/list）
func SysUserList(c *gin.Context) {
	var user models.SysUser
	_ = c.ShouldBind(&user)
	bindQueryParams(c, &user.Base)
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewSysUserService()
	pd := page.StartPage(c)
	list, total, err := svc.SelectUserList(&user, loginUser.User, pd)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Table(list, total).WriteJson(c)
}

// SysUserExport 导出用户数据（对应 SysUserController.export：POST /system/user/export）
func SysUserExport(c *gin.Context) {
	var user models.SysUser
	_ = c.ShouldBind(&user)
	bindQueryParams(c, &user.Base)
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewSysUserService()
	list, _, err := svc.SelectUserList(&user, loginUser.User, nil)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if err := excel.Export(c, svc.BuildUserExportRows(list), excelSheet, "用户数据"); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysUserImport 导入用户数据（对应 SysUserController.importData：POST /system/user/importData）
func SysUserImport(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		panic(exception.NewBizError("上传文件不能为空"))
	}
	updateSupport := queryValue(c, "updateSupport") == "true"
	rows, err := excel.Import[services.UserImportRow](file, excelSheet)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	operName := middleware.GetLoginUser(c).User.UserName

	loginUser := middleware.GetLoginUser(c)
	userList := make([]models.SysUser, 0, len(rows))
	for _, row := range rows {
		userList = append(userList, row.ToSysUser())
	}
	svc := services.NewSysUserService()
	msg := svc.ImportUser(userList, updateSupport, operName, loginUser.User)
	response.SuccessMsg(msg).WriteJson(c)
}

// SysUserImportTemplate 下载用户导入模板（对应 SysUserController.importTemplate：POST /system/user/importTemplate）
func SysUserImportTemplate(c *gin.Context) {
	// 空列表仅输出表头（对应 importTemplateExcel）
	rows := []services.UserImportRow{}
	if err := excel.Export(c, rows, excelSheet, "用户数据"); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
}

// SysUserGetInfo 根据用户编号获取详细信息（对应 SysUserController.getInfo：GET /system/user/{userId}）
func SysUserGetInfo(c *gin.Context) {
	loginUser := middleware.GetLoginUser(c)
	userSvc := services.NewSysUserService()
	roleSvc := services.NewSysRoleService()
	postSvc := services.NewSysPostService()

	ajax := response.Success()
	userIdStr := c.Param("userId")
	var userId int64
	if userIdStr != "" {
		userId = pathInt64(c, "userId")
		userSvc.CheckUserDataScope(userId, loginUser.User)
		sysUser, err := userSvc.SelectUserById(userId)
		if err != nil {
			panic(exception.NewBizError(err.Error()))
		}
		if sysUser != nil {
			ajax.With("data", sysUser)
			postIds, _ := postSvc.SelectPostListByUserId(userId)
			ajax.With("postIds", postIds)
			roleIds := make([]int64, 0, len(sysUser.Roles))
			for _, role := range sysUser.Roles {
				roleIds = append(roleIds, role.RoleId)
			}
			ajax.With("roleIds", roleIds)
		}
	}
	roles, err := roleSvc.SelectRoleAll(loginUser.User)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	// SecurityUtils.isAdmin(userId)：目标用户是管理员时返回全部角色，否则过滤管理员角色
	if userId != 1 {
		filtered := make([]models.SysRole, 0, len(roles))
		for _, role := range roles {
			if !role.IsAdmin() {
				filtered = append(filtered, role)
			}
		}
		roles = filtered
	}
	ajax.With("roles", roles)
	posts, err := postSvc.SelectPostAll()
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	ajax.With("posts", posts)
	ajax.WriteJson(c)
}

// SysUserAdd 新增用户（对应 SysUserController.add：POST /system/user）
func SysUserAdd(c *gin.Context) {
	var user models.SysUser
	if err := c.ShouldBindJSON(&user); err != nil {
		panic(exception.NewBizError("用户信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	userSvc := services.NewSysUserService()
	deptSvc := services.NewSysDeptService()
	roleSvc := services.NewSysRoleService()

	userSvc.ValidateUser(&user)
	deptSvc.CheckDeptDataScope(derefUserDeptId(&user), loginUser.User)
	roleSvc.CheckRoleDataScope(user.RoleIds, loginUser.User)
	if !userSvc.CheckUserNameUnique(&user) {
		response.ErrorMsg("新增用户'" + user.UserName + "'失败，登录账号已存在").WriteJson(c)
		return
	} else if user.Phonenumber != "" && !userSvc.CheckPhoneUnique(&user) {
		response.ErrorMsg("新增用户'" + user.UserName + "'失败，手机号码已存在").WriteJson(c)
		return
	} else if user.Email != "" && !userSvc.CheckEmailUnique(&user) {
		response.ErrorMsg("新增用户'" + user.UserName + "'失败，邮箱账号已存在").WriteJson(c)
		return
	}
	user.CreateBy = loginUser.User.UserName
	user.Password = services.EncryptPassword(user.Password)
	rows, err := userSvc.InsertUser(&user)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysUserEdit 修改用户（对应 SysUserController.edit：PUT /system/user）
func SysUserEdit(c *gin.Context) {
	var user models.SysUser
	if err := c.ShouldBindJSON(&user); err != nil {
		panic(exception.NewBizError("用户信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	userSvc := services.NewSysUserService()
	deptSvc := services.NewSysDeptService()
	roleSvc := services.NewSysRoleService()

	userSvc.ValidateUser(&user)
	userSvc.CheckUserAllowed(&user)
	userSvc.CheckUserDataScope(user.UserId, loginUser.User)
	deptSvc.CheckDeptDataScope(derefUserDeptId(&user), loginUser.User)
	roleSvc.CheckRoleDataScope(user.RoleIds, loginUser.User)
	if !userSvc.CheckUserNameUnique(&user) {
		response.ErrorMsg("修改用户'" + user.UserName + "'失败，登录账号已存在").WriteJson(c)
		return
	} else if user.Phonenumber != "" && !userSvc.CheckPhoneUnique(&user) {
		response.ErrorMsg("修改用户'" + user.UserName + "'失败，手机号码已存在").WriteJson(c)
		return
	} else if user.Email != "" && !userSvc.CheckEmailUnique(&user) {
		response.ErrorMsg("修改用户'" + user.UserName + "'失败，邮箱账号已存在").WriteJson(c)
		return
	}
	user.UpdateBy = loginUser.User.UserName
	rows, err := userSvc.UpdateUser(&user)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysUserRemove 删除用户（对应 SysUserController.remove：DELETE /system/user/{userIds}）
func SysUserRemove(c *gin.Context) {
	userIds := pathInt64List(c, "userIds")
	loginUser := middleware.GetLoginUser(c)
	// 当前用户不能删除
	if containsInt64(userIds, loginUser.UserId) {
		response.ErrorMsg("当前用户不能删除").WriteJson(c)
		return
	}
	svc := services.NewSysUserService()
	rows, err := svc.DeleteUserByIds(userIds, loginUser.User)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysUserResetPwd 重置密码（对应 SysUserController.resetPwd：PUT /system/user/resetPwd）
func SysUserResetPwd(c *gin.Context) {
	var user models.SysUser
	if err := c.ShouldBindJSON(&user); err != nil {
		panic(exception.NewBizError("用户信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	userSvc := services.NewSysUserService()

	userSvc.CheckUserAllowed(&user)
	userSvc.CheckUserDataScope(user.UserId, loginUser.User)
	user.Password = services.EncryptPassword(user.Password)
	user.UpdateBy = loginUser.User.UserName
	rows, err := userSvc.ResetPwd(&user)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysUserChangeStatus 状态修改（对应 SysUserController.changeStatus：PUT /system/user/changeStatus）
func SysUserChangeStatus(c *gin.Context) {
	var user models.SysUser
	if err := c.ShouldBindJSON(&user); err != nil {
		panic(exception.NewBizError("用户信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	userSvc := services.NewSysUserService()

	userSvc.CheckUserAllowed(&user)
	userSvc.CheckUserDataScope(user.UserId, loginUser.User)
	user.UpdateBy = loginUser.User.UserName
	rows, err := userSvc.UpdateUserStatus(&user)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysUserAuthRole 根据用户编号获取授权角色（对应 SysUserController.authRole：GET /system/user/authRole/{userId}）
func SysUserAuthRole(c *gin.Context) {
	userId := pathInt64(c, "userId")
	loginUser := middleware.GetLoginUser(c)
	userSvc := services.NewSysUserService()
	roleSvc := services.NewSysRoleService()

	user, err := userSvc.SelectUserById(userId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	roles, err := roleSvc.SelectRolesByUserId(userId, loginUser.User)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	// 目标用户是管理员时返回全部角色，否则过滤管理员角色
	if userId != 1 {
		filtered := make([]models.SysRole, 0, len(roles))
		for _, role := range roles {
			if !role.IsAdmin() {
				filtered = append(filtered, role)
			}
		}
		roles = filtered
	}
	ajax := response.Success()
	ajax.With("user", user)
	ajax.With("roles", roles)
	ajax.WriteJson(c)
}

// SysUserInsertAuthRole 用户授权角色（对应 SysUserController.insertAuthRole：PUT /system/user/authRole）
func SysUserInsertAuthRole(c *gin.Context) {
	userId, _ := strconv.ParseInt(queryValue(c, "userId"), 10, 64)
	roleIds := queryInt64List(c, "roleIds")
	loginUser := middleware.GetLoginUser(c)
	userSvc := services.NewSysUserService()
	roleSvc := services.NewSysRoleService()

	userSvc.CheckUserDataScope(userId, loginUser.User)
	roleSvc.CheckRoleDataScope(roleIds, loginUser.User)
	if err := userSvc.InsertUserAuth(userId, roleIds); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Success().WriteJson(c)
}

// SysUserDeptTree 获取部门树列表（对应 SysUserController.deptTree：GET /system/user/deptTree）
func SysUserDeptTree(c *gin.Context) {
	var dept models.SysDept
	_ = c.ShouldBind(&dept)
	loginUser := middleware.GetLoginUser(c)

	deptSvc := services.NewSysDeptService()
	trees, err := deptSvc.SelectDeptTreeList(&dept, loginUser.User)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(trees).WriteJson(c)
}

// derefUserDeptId 解引用用户部门ID（nil 转 0）
func derefUserDeptId(user *models.SysUser) int64 {
	if user.DeptId == nil {
		return 0
	}
	return *user.DeptId
}
