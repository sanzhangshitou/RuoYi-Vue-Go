// Package controllers 控制器层（对应 Java 版 com.ruoyi.web.controller）。
package controllers

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/identity"
	"ruoyi/app/Support/response"
	"ruoyi/app/Support/text"

	"ruoyi/app/Http/Middleware"
	asyncsvc "ruoyi/app/Services/Async"
	auth "ruoyi/app/Services/Auth"
	services "ruoyi/app/Services/System"
)

// LoginBody 登录请求（对应 common/core/domain/model/LoginBody）
type LoginBody struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Code     string `json:"code"`
	Uuid     string `json:"uuid"`
}

// Login 登录方法（对应 SysLoginController.login：POST /login）
func Login(c *gin.Context) {
	var body LoginBody
	if err := c.ShouldBindJSON(&body); err != nil {
		panic(exception.NewBizError("用户名/密码必须填写"))
	}
	token, err := auth.LoginSvc.Login(body.Username, body.Password, body.Code, body.Uuid, c)
	if err != nil {
		panic(err)
	}
	response.Success().With(auth.TokenTag, token).WriteJson(c)
}

// Logout 退出登录（对应 SysLoginController.logout：POST /logout）
func Logout(c *gin.Context) {
	if loginUser := middleware.GetLoginUser(c); loginUser != nil {
		// 记录用户退出日志
		asyncsvc.LogoutRecord(loginUser.User.UserName, loginUser.Ipaddr, loginUser.LoginLocation, loginUser.Browser, loginUser.Os)
		// 删除用户缓存
		auth.TokenSvc.DelLoginUser(loginUser.Token)
	}
	response.SuccessMsg("退出成功").WriteJson(c)
}

// GetInfo 获取用户信息（对应 SysLoginController.getInfo：GET /getInfo）
func GetInfo(c *gin.Context) {
	loginUser := middleware.GetLoginUser(c)
	user := loginUser.User
	// 角色集合
	roles := auth.PermissionSvc.GetRolePermission(user)
	// 权限集合
	permissions := auth.PermissionSvc.GetMenuPermission(user)
	if !permissionsEqual(loginUser.Permissions, permissions) {
		loginUser.Permissions = permissions
		auth.TokenSvc.RefreshToken(loginUser)
	}
	ajax := response.Success()
	ajax.With("user", user)
	ajax.With("roles", roles)
	ajax.With("permissions", permissions)
	ajax.With("pwdChrtype", getSysAccountChrtype())
	ajax.With("isDefaultModifyPwd", initPasswordIsModify(user.PwdUpdateDate))
	ajax.With("isPasswordExpired", passwordIsExpiration(user.PwdUpdateDate))
	ajax.WriteJson(c)
}

// UnlockScreen 解锁屏幕（对应 SysIndexController.unlockScreen：POST /unlockscreen）
func UnlockScreen(c *gin.Context) {
	var body struct {
		Password string `json:"password"`
	}
	_ = c.ShouldBindJSON(&body)
	if body.Password == "" {
		response.ErrorMsg("密码不能为空").WriteJson(c)
		return
	}
	loginUser := middleware.GetLoginUser(c)
	user, err := services.NewSysUserService().SelectUserByUserName(loginUser.User.UserName)
	if err != nil || user == nil {
		response.ErrorMsg("服务器超时，请重新登录").WriteJson(c)
		return
	}
	if !auth.Matches(body.Password, user.Password) {
		response.ErrorMsg("密码错误，请重新输入").WriteJson(c)
		return
	}
	response.SuccessMsg("解锁成功").WriteJson(c)
}

// GetRouters 获取路由信息（对应 SysLoginController.getRouters：GET /getRouters）
func GetRouters(c *gin.Context) {
	loginUser := middleware.GetLoginUser(c)
	menuService := services.NewMenuService()
	menus, err := menuService.SelectMenuTreeByUserId(loginUser.UserId)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	response.SuccessData(menuService.BuildMenus(menus)).WriteJson(c)
}

// getSysAccountChrtype 获取用户密码自定义配置规则
func getSysAccountChrtype() string {
	return text.Nvl(services.ConfigServiceInstance().SelectConfigByKey("sys.account.chrtype"), "0")
}

// initPasswordIsModify 检查初始密码是否提醒修改
func initPasswordIsModify(pwdUpdateDate *time.Time) bool {
	initPasswordModify := toInt(services.ConfigServiceInstance().SelectConfigByKey("sys.account.initPasswordModify"))
	return initPasswordModify == 1 && pwdUpdateDate == nil
}

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// passwordIsExpiration 检查密码是否过期
func passwordIsExpiration(pwdUpdateDate *time.Time) bool {
	passwordValidateDays := toInt(services.ConfigServiceInstance().SelectConfigByKey("sys.account.passwordValidateDays"))
	if passwordValidateDays > 0 {
		if pwdUpdateDate == nil {
			// 如果从未修改过初始密码，直接提醒过期
			return true
		}
		return identity.DaysBetween(identity.NowTime(), *pwdUpdateDate) > passwordValidateDays
	}
	return false
}

// Register 注册（对应 SysRegisterController.register：POST /register）
func Register(c *gin.Context) {
	var body auth.RegisterBody
	if err := c.ShouldBindJSON(&body); err != nil {
		panic(exception.NewBizError("注册信息不完整"))
	}
	// 是否开启注册功能（对应 sys.account.registerUser 配置）
	if !registerEnabled() {
		panic(exception.NewBizError("当前系统没有开启注册功能！"))
	}
	msg := auth.RegisterSvc.Register(&body, c)
	if msg != "" {
		response.ErrorMsg(msg).WriteJson(c)
		return
	}
	response.Success().WriteJson(c)
}

func registerEnabled() bool {
	return services.ConfigServiceInstance().SelectConfigByKey("sys.account.registerUser") == "true"
}

// permissionsEqual 判断权限集合是否一致（对应 loginUser.getPermissions().equals(permissions)）
func permissionsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	set := make(map[string]struct{}, len(a))
	for _, v := range a {
		set[v] = struct{}{}
	}
	for _, v := range b {
		if _, ok := set[v]; !ok {
			return false
		}
	}
	return true
}
