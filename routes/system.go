// Package routes 系统管理模块路由（对应 Java 版 sys 控制器的 @RequestMapping 汇总）。
package routes

import (
	"github.com/gin-gonic/gin"

	controllers "ruoyi/app/Http/Controllers/System"
	"ruoyi/app/Http/Middleware"
)

// RegisterSystemRoutes 注册系统管理模块路由（用户/角色/菜单/部门/岗位）
// authGroup 为需要登录的路由组
func RegisterSystemRoutes(authGroup *gin.RouterGroup) {
	// ---------------- 用户管理 /system/user ----------------
	user := authGroup.Group("/system/user")
	{
		user.GET("/list", middleware.HasPermi("system:user:list"), controllers.SysUserList)
		user.POST("/export", middleware.HasPermi("system:user:export"), middleware.Log("用户管理", middleware.BizExport), controllers.SysUserExport)
		user.POST("/importData", middleware.HasPermi("system:user:import"), middleware.Log("用户管理", middleware.BizImport), controllers.SysUserImport)
		user.POST("/importTemplate", middleware.HasPermi("system:user:import"), controllers.SysUserImportTemplate)
		user.GET("/deptTree", middleware.HasPermi("system:user:list"), controllers.SysUserDeptTree)
		user.GET("/authRole/:userId", middleware.HasPermi("system:user:query"), controllers.SysUserAuthRole)
		user.PUT("/authRole", middleware.HasPermi("system:user:edit"), middleware.Log("用户管理", middleware.BizGrant), controllers.SysUserInsertAuthRole)
		user.PUT("/resetPwd", middleware.HasPermi("system:user:resetPwd"), middleware.Log("用户管理", middleware.BizUpdate), controllers.SysUserResetPwd)
		user.PUT("/changeStatus", middleware.HasPermi("system:user:edit"), middleware.Log("用户管理", middleware.BizUpdate), controllers.SysUserChangeStatus)
		user.GET("/", middleware.HasPermi("system:user:query"), controllers.SysUserGetInfo)
		user.GET("/:userId", middleware.HasPermi("system:user:query"), controllers.SysUserGetInfo)
		user.POST("", middleware.HasPermi("system:user:add"), middleware.Log("用户管理", middleware.BizInsert), middleware.RepeatSubmit(5000), controllers.SysUserAdd)
		user.PUT("", middleware.HasPermi("system:user:edit"), middleware.Log("用户管理", middleware.BizUpdate), middleware.RepeatSubmit(5000), controllers.SysUserEdit)
		user.DELETE("/:userIds", middleware.HasPermi("system:user:remove"), middleware.Log("用户管理", middleware.BizDelete), controllers.SysUserRemove)
	}

	// ---------------- 角色管理 /system/role ----------------
	role := authGroup.Group("/system/role")
	{
		role.GET("/list", middleware.HasPermi("system:role:list"), controllers.SysRoleList)
		role.POST("/export", middleware.HasPermi("system:role:export"), middleware.Log("角色管理", middleware.BizExport), controllers.SysRoleExport)
		role.PUT("/dataScope", middleware.HasPermi("system:role:edit"), middleware.Log("角色管理", middleware.BizUpdate), controllers.SysRoleDataScope)
		role.PUT("/changeStatus", middleware.HasPermi("system:role:edit"), middleware.Log("角色管理", middleware.BizUpdate), controllers.SysRoleChangeStatus)
		role.GET("/optionselect", middleware.HasPermi("system:role:query"), controllers.SysRoleOptionSelect)
		role.GET("/authUser/allocatedList", middleware.HasPermi("system:role:list"), controllers.SysRoleAllocatedList)
		role.GET("/authUser/unallocatedList", middleware.HasPermi("system:role:list"), controllers.SysRoleUnallocatedList)
		role.PUT("/authUser/cancel", middleware.HasPermi("system:role:edit"), middleware.Log("角色管理", middleware.BizGrant), controllers.SysRoleCancelAuthUser)
		role.PUT("/authUser/cancelAll", middleware.HasPermi("system:role:edit"), middleware.Log("角色管理", middleware.BizGrant), controllers.SysRoleCancelAuthUserAll)
		role.PUT("/authUser/selectAll", middleware.HasPermi("system:role:edit"), middleware.Log("角色管理", middleware.BizGrant), controllers.SysRoleSelectAuthUserAll)
		role.GET("/deptTree/:roleId", middleware.HasPermi("system:role:query"), controllers.SysRoleDeptTree)
		role.GET("/:roleId", middleware.HasPermi("system:role:query"), controllers.SysRoleGetInfo)
		role.POST("", middleware.HasPermi("system:role:add"), middleware.Log("角色管理", middleware.BizInsert), middleware.RepeatSubmit(5000), controllers.SysRoleAdd)
		role.PUT("", middleware.HasPermi("system:role:edit"), middleware.Log("角色管理", middleware.BizUpdate), middleware.RepeatSubmit(5000), controllers.SysRoleEdit)
		role.DELETE("/:roleIds", middleware.HasPermi("system:role:remove"), middleware.Log("角色管理", middleware.BizDelete), controllers.SysRoleRemove)
	}

	// ---------------- 菜单管理 /system/menu ----------------
	menu := authGroup.Group("/system/menu")
	{
		menu.GET("/list", middleware.HasPermi("system:menu:list"), controllers.SysMenuList)
		menu.GET("/treeselect", controllers.SysMenuTreeselect)
		menu.GET("/roleMenuTreeselect/:roleId", controllers.SysMenuRoleMenuTreeselect)
		menu.PUT("/updateSort", middleware.HasPermi("system:menu:edit"), middleware.Log("保存菜单排序", middleware.BizUpdate), controllers.SysMenuUpdateSort)
		menu.GET("/:menuId", middleware.HasPermi("system:menu:query"), controllers.SysMenuGetInfo)
		menu.POST("", middleware.HasPermi("system:menu:add"), middleware.Log("菜单管理", middleware.BizInsert), middleware.RepeatSubmit(5000), controllers.SysMenuAdd)
		menu.PUT("", middleware.HasPermi("system:menu:edit"), middleware.Log("菜单管理", middleware.BizUpdate), middleware.RepeatSubmit(5000), controllers.SysMenuEdit)
		menu.DELETE("/:menuId", middleware.HasPermi("system:menu:remove"), middleware.Log("菜单管理", middleware.BizDelete), controllers.SysMenuRemove)
	}

	// ---------------- 部门管理 /system/dept ----------------
	dept := authGroup.Group("/system/dept")
	{
		dept.GET("/list", middleware.HasPermi("system:dept:list"), controllers.SysDeptList)
		dept.GET("/list/exclude/:deptId", middleware.HasPermi("system:dept:list"), controllers.SysDeptExcludeChild)
		dept.PUT("/updateSort", middleware.HasPermi("system:dept:edit"), middleware.Log("保存部门排序", middleware.BizUpdate), controllers.SysDeptUpdateSort)
		dept.GET("/:deptId", middleware.HasPermi("system:dept:query"), controllers.SysDeptGetInfo)
		dept.POST("", middleware.HasPermi("system:dept:add"), middleware.Log("部门管理", middleware.BizInsert), middleware.RepeatSubmit(5000), controllers.SysDeptAdd)
		dept.PUT("", middleware.HasPermi("system:dept:edit"), middleware.Log("部门管理", middleware.BizUpdate), middleware.RepeatSubmit(5000), controllers.SysDeptEdit)
		dept.DELETE("/:deptId", middleware.HasPermi("system:dept:remove"), middleware.Log("部门管理", middleware.BizDelete), controllers.SysDeptRemove)
	}

	// ---------------- 岗位管理 /system/post ----------------
	post := authGroup.Group("/system/post")
	{
		post.GET("/list", middleware.HasPermi("system:post:list"), controllers.SysPostList)
		post.POST("/export", middleware.HasPermi("system:post:export"), middleware.Log("岗位管理", middleware.BizExport), controllers.SysPostExport)
		post.GET("/optionselect", controllers.SysPostOptionSelect)
		post.GET("/:postId", middleware.HasPermi("system:post:query"), controllers.SysPostGetInfo)
		post.POST("", middleware.HasPermi("system:post:add"), middleware.Log("岗位管理", middleware.BizInsert), middleware.RepeatSubmit(5000), controllers.SysPostAdd)
		post.PUT("", middleware.HasPermi("system:post:edit"), middleware.Log("岗位管理", middleware.BizUpdate), middleware.RepeatSubmit(5000), controllers.SysPostEdit)
		post.DELETE("/:postIds", middleware.HasPermi("system:post:remove"), middleware.Log("岗位管理", middleware.BizDelete), controllers.SysPostRemove)
	}
}
