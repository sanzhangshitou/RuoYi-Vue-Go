// Package middleware HTTP 中间件（对应 Java 版 Spring Security 过滤器链 + AOP 切面）。
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Services/Auth"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/response"
)

const loginUserInfoKey = "LOGIN_USER"

// JwtAuthenticationTokenFilter JWT 认证过滤器（对应 JwtAuthenticationTokenFilter）
// 从请求头解析 token 并加载 LoginUser 到上下文，剩余不足20分钟自动续期
func JwtAuthenticationTokenFilter() gin.HandlerFunc {
	return func(c *gin.Context) {
		loginUser, ok := auth.TokenSvc.GetLoginUser(c)
		if ok && loginUser != nil {
			// 验证令牌有效期并自动续期
			auth.TokenSvc.VerifyToken(loginUser)
			c.Set(loginUserInfoKey, loginUser)
		}
		c.Next()
	}
}

// GetLoginUser 从上下文获取登录用户（对应 SecurityUtils.getLoginUser）
func GetLoginUser(c *gin.Context) *auth.LoginUser {
	v, exists := c.Get(loginUserInfoKey)
	if !exists {
		return nil
	}
	lu, _ := v.(*auth.LoginUser)
	return lu
}

// AuthenticationEntryPoint 认证失败处理（对应 AuthenticationEntryPointImpl：401）
func AuthenticationEntryPoint() gin.HandlerFunc {
	return func(c *gin.Context) {
		if GetLoginUser(c) == nil {
			c.AbortWithStatusJSON(http.StatusOK,
				response.Ajax{response.CodeTag: http.StatusUnauthorized, response.MsgTag: "请求访问：" + c.Request.RequestURI + "，认证失败，无法访问系统资源"})
			return
		}
		c.Next()
	}
}

// HasPermi 校验用户是否具备某权限（对应 @ss.hasPermi('xxx')）
func HasPermi(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		loginUser := GetLoginUser(c)
		if loginUser == nil {
			c.AbortWithStatusJSON(http.StatusOK,
				response.Ajax{response.CodeTag: http.StatusUnauthorized, response.MsgTag: "认证失败，无法访问系统资源"})
			return
		}
		if !hasPermissions(loginUser.Permissions, permission) {
			panic(exception.NewBizErrorCode(response.Forbidden, "没有权限，请联系管理员授权"))
		}
		c.Next()
	}
}

// HasAnyPermi 校验用户是否具备以下任意一个权限（对应 @ss.hasAnyPermi）
func HasAnyPermi(permissions string) gin.HandlerFunc {
	return func(c *gin.Context) {
		loginUser := GetLoginUser(c)
		if loginUser == nil {
			c.AbortWithStatusJSON(http.StatusOK,
				response.Ajax{response.CodeTag: http.StatusUnauthorized, response.MsgTag: "认证失败，无法访问系统资源"})
			return
		}
		for _, permission := range splitComma(permissions) {
			if hasPermissions(loginUser.Permissions, permission) {
				c.Next()
				return
			}
		}
		panic(exception.NewBizErrorCode(response.Forbidden, "没有权限，请联系管理员授权"))
	}
}

// HasRole 校验用户是否拥有某个角色（对应 @ss.hasRole）
func HasRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		loginUser := GetLoginUser(c)
		if loginUser == nil || loginUser.User == nil || len(loginUser.User.Roles) == 0 {
			c.AbortWithStatusJSON(http.StatusOK,
				response.Ajax{response.CodeTag: http.StatusForbidden, response.MsgTag: "没有权限，请联系管理员授权"})
			return
		}
		for _, sysRole := range loginUser.User.Roles {
			if sysRole.RoleKey == auth.SuperAdminRole || sysRole.RoleKey == role {
				c.Next()
				return
			}
		}
		panic(exception.NewBizErrorCode(response.Forbidden, "没有权限，请联系管理员授权"))
	}
}

func hasPermissions(permissions []string, permission string) bool {
	for _, p := range permissions {
		if p == auth.AllPermission || p == permission {
			return true
		}
	}
	return false
}

func splitComma(s string) []string {
	var result []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			part := trimSpace(s[start:i])
			if part != "" {
				result = append(result, part)
			}
			start = i + 1
		}
	}
	return result
}

func trimSpace(s string) string {
	for len(s) > 0 && s[0] == ' ' {
		s = s[1:]
	}
	for len(s) > 0 && s[len(s)-1] == ' ' {
		s = s[:len(s)-1]
	}
	return s
}
