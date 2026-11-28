// Package controllers 控制器层。
// 本文件对应 Java 版 com.ruoyi.web.controller.system.SysMenuController。
package controllers

import (
	"strings"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Http/Middleware"
	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/System"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/response"
	"ruoyi/app/Support/text"
)

// SysMenuList 获取菜单列表（对应 SysMenuController.list：GET /system/menu/list）
func SysMenuList(c *gin.Context) {
	var menu models.SysMenu
	_ = c.ShouldBind(&menu)
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewMenuService()
	menus, err := svc.SelectMenuList(&menu, loginUser.UserId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(menus).WriteJson(c)
}

// SysMenuGetInfo 根据菜单编号获取详细信息（对应 getInfo：GET /system/menu/{menuId}）
func SysMenuGetInfo(c *gin.Context) {
	menuId := pathInt64(c, "menuId")
	svc := services.NewMenuService()

	menu, err := svc.SelectMenuById(menuId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(menu).WriteJson(c)
}

// SysMenuTreeselect 获取菜单下拉树列表（对应 treeselect：GET /system/menu/treeselect）
func SysMenuTreeselect(c *gin.Context) {
	var menu models.SysMenu
	_ = c.ShouldBind(&menu)
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewMenuService()
	menus, err := svc.SelectMenuList(&menu, loginUser.UserId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(svc.BuildMenuTreeSelect(menus)).WriteJson(c)
}

// SysMenuRoleMenuTreeselect 加载对应角色菜单列表树（对应 roleMenuTreeselect：GET /system/menu/roleMenuTreeselect/{roleId}）
func SysMenuRoleMenuTreeselect(c *gin.Context) {
	roleId := pathInt64(c, "roleId")
	loginUser := middleware.GetLoginUser(c)

	svc := services.NewMenuService()
	menus, err := svc.SelectMenuList(&models.SysMenu{}, loginUser.UserId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	checkedKeys, err := svc.SelectMenuListByRoleId(roleId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	ajax := response.Success()
	ajax.With("checkedKeys", checkedKeys)
	ajax.With("menus", svc.BuildMenuTreeSelect(menus))
	ajax.WriteJson(c)
}

// SysMenuAdd 新增菜单（对应 add：POST /system/menu）
func SysMenuAdd(c *gin.Context) {
	var menu models.SysMenu
	if err := c.ShouldBindJSON(&menu); err != nil {
		panic(exception.NewBizError("菜单信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewMenuService()

	svc.ValidateMenu(&menu)
	if !svc.CheckMenuNameUnique(&menu) {
		response.ErrorMsg("新增菜单'" + menu.MenuName + "'失败，菜单名称已存在").WriteJson(c)
		return
	} else if menu.IsFrame == "0" && !isHTTPPath(menu.Path) {
		response.ErrorMsg("新增菜单'" + menu.MenuName + "'失败，地址必须以http(s)://开头").WriteJson(c)
		return
	} else if !svc.CheckRouteConfigUnique(&menu) {
		response.ErrorMsg("新增菜单'" + menu.MenuName + "'失败，路由名称或地址已存在").WriteJson(c)
		return
	}
	menu.CreateBy = loginUser.User.UserName
	rows, err := svc.InsertMenu(&menu)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysMenuEdit 修改菜单（对应 edit：PUT /system/menu）
func SysMenuEdit(c *gin.Context) {
	var menu models.SysMenu
	if err := c.ShouldBindJSON(&menu); err != nil {
		panic(exception.NewBizError("菜单信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	svc := services.NewMenuService()

	svc.ValidateMenu(&menu)
	if !svc.CheckMenuNameUnique(&menu) {
		response.ErrorMsg("修改菜单'" + menu.MenuName + "'失败，菜单名称已存在").WriteJson(c)
		return
	} else if menu.IsFrame == "0" && !isHTTPPath(menu.Path) {
		response.ErrorMsg("修改菜单'" + menu.MenuName + "'失败，地址必须以http(s)://开头").WriteJson(c)
		return
	} else if svc.CheckParentCycle(&menu) {
		response.ErrorMsg("修改菜单'" + menu.MenuName + "'失败，上级菜单不能选择自己或自己的子菜单").WriteJson(c)
		return
	} else if !svc.CheckRouteConfigUnique(&menu) {
		response.ErrorMsg("修改菜单'" + menu.MenuName + "'失败，路由名称或地址已存在").WriteJson(c)
		return
	}
	menu.UpdateBy = loginUser.User.UserName
	rows, err := svc.UpdateMenu(&menu)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// SysMenuUpdateSort 保存菜单排序（对应 updateSort：PUT /system/menu/updateSort）
func SysMenuUpdateSort(c *gin.Context) {
	var body struct {
		MenuIds   string `json:"menuIds"`
		OrderNums string `json:"orderNums"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		panic(exception.NewBizError("参数不完整"))
	}
	svc := services.NewMenuService()
	if err := svc.UpdateMenuSort(strings.Split(body.MenuIds, ","), strings.Split(body.OrderNums, ",")); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.Success().WriteJson(c)
}

// SysMenuRemove 删除菜单（对应 remove：DELETE /system/menu/{menuId}）
func SysMenuRemove(c *gin.Context) {
	menuId := pathInt64(c, "menuId")
	svc := services.NewMenuService()

	if svc.HasChildByMenuId(menuId) {
		warn("存在子菜单,不允许删除").WriteJson(c)
		return
	}
	if svc.CheckMenuExistRole(menuId) {
		warn("菜单已分配,不允许删除").WriteJson(c)
		return
	}
	rows, err := svc.DeleteMenuById(menuId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	toAjax(rows).WriteJson(c)
}

// isHTTPPath 是否 http(s) 地址（对应 StringUtils.ishttp）
func isHTTPPath(s string) bool {
	return text.IsNotEmpty(s) && (strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://"))
}
