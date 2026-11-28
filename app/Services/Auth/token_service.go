package auth

import (
	"crypto/sha512"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/identity"
	"ruoyi/app/Support/netx"
	"ruoyi/app/Support/useragent"
	"ruoyi/config"
)

// 缓存 key 常量（对应 CacheConstants）
const (
	LoginTokenKey   = "login_tokens:"
	CaptchaCodeKey  = "captcha_codes:"
	SysConfigKey    = "sys_config:"
	SysDictKey      = "sys_dict:"
	RepeatSubmitKey = "repeat_submit:"
	RateLimitKey    = "rate_limit:"
	PwdErrCntKey    = "pwd_err_cnt:"
)

// 令牌常量（对应 Constants）
const (
	TokenTag       = "token"
	TokenPrefix    = "Bearer "
	LoginUserKey   = "login_user_key"
	AllPermission  = "*:*:*"
	SuperAdminRole = "admin"
)

// TokenService 令牌服务（对应 Java 版 TokenService）
type TokenService struct{}

// TokenSvc 全局令牌服务单例
var TokenSvc = &TokenService{}

func signingKey() []byte {
	c := config.TokenConfig()
	sum := sha512.Sum512([]byte(c.Secret))
	return sum[:]
}

// CreateToken 创建令牌（对应 createToken）
func (t *TokenService) CreateToken(loginUser *LoginUser, c *gin.Context) (string, error) {
	uuid, err := identity.FastUUID()
	if err != nil {
		return "", err
	}
	loginUser.Token = uuid
	t.SetUserAgent(loginUser, c)
	t.RefreshToken(loginUser)

	claims := jwt.MapClaims{
		LoginUserKey: uuid,
		"sub":        loginUser.User.UserName,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	return token.SignedString(signingKey())
}

// GetLoginUser 获取用户身份信息（对应 getLoginUser）
func (t *TokenService) GetLoginUser(c *gin.Context) (*LoginUser, bool) {
	token := t.getToken(c)
	if token == "" {
		return nil, false
	}
	parsed, err := jwt.Parse(token, func(tk *jwt.Token) (interface{}, error) {
		return signingKey(), nil
	}, jwt.WithValidMethods([]string{"HS512"}))
	if err != nil || !parsed.Valid {
		return nil, false
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, false
	}
	uuid, _ := claims[LoginUserKey].(string)
	user, ok := redisx.GetCacheObject[LoginUser](LoginTokenKey + uuid)
	if !ok {
		return nil, false
	}
	return &user, true
}

// DelLoginUser 删除用户身份信息（对应 delLoginUser）
func (t *TokenService) DelLoginUser(token string) {
	if token != "" {
		redisx.DeleteObject(LoginTokenKey + token)
	}
}

// VerifyToken 验证令牌有效期，相差不足20分钟自动续期（对应 verifyToken）
func (t *TokenService) VerifyToken(loginUser *LoginUser) {
	expireTime := loginUser.ExpireTime
	currentTime := time.Now().UnixMilli()
	if expireTime-currentTime <= 20*60*1000 {
		t.RefreshToken(loginUser)
	}
}

// RefreshToken 刷新令牌有效期（对应 refreshToken）
func (t *TokenService) RefreshToken(loginUser *LoginUser) {
	loginUser.LoginTime = time.Now().UnixMilli()
	loginUser.ExpireTime = loginUser.LoginTime + int64(config.TokenConfig().ExpireTime)*60*1000
	redisx.SetCacheObjectExpire(LoginTokenKey+loginUser.Token, loginUser, config.TokenConfig().ExpireTime)
}

// SetUserAgent 设置用户代理信息（对应 setUserAgent）
func (t *TokenService) SetUserAgent(loginUser *LoginUser, c *gin.Context) {
	userAgent := c.GetHeader("User-Agent")
	ip := netx.IpAddr(c)
	loginUser.Ipaddr = ip
	loginUser.LoginLocation = netx.RealAddressByIP(ip)
	loginUser.Browser = useragent.Browser(userAgent)
	loginUser.Os = useragent.OperatingSystem(userAgent)
}

// getToken 获取请求 token（对应 getToken）
func (t *TokenService) getToken(c *gin.Context) string {
	token := c.GetHeader(config.TokenConfig().Header)
	if len(token) > len(TokenPrefix) && token[:len(TokenPrefix)] == TokenPrefix {
		token = token[len(TokenPrefix):]
	}
	return token
}

// TokenFromRequest 从请求提取裸 token
func TokenFromRequest(c *gin.Context) string { return TokenSvc.getToken(c) }

// RefreshPermissionByRoleId 角色权限变更后，刷新所有持有该角色的在线用户权限
// （对应 TokenService.refreshPermissionByRoleId）
func RefreshPermissionByRoleId(roleId int64) {
	keys := redisx.Keys(LoginTokenKey + "*")
	for _, key := range keys {
		loginUser, ok := redisx.GetCacheObject[LoginUser](key)
		if !ok || loginUser.User == nil || loginUser.User.IsAdmin() {
			// 管理员拥有所有权限，跳过
			continue
		}
		// 判断该用户是否拥有此角色
		hasRole := false
		for _, role := range loginUser.User.Roles {
			if role.RoleId == roleId {
				hasRole = true
				break
			}
		}
		if !hasRole {
			continue
		}
		// 刷新权限缓存
		loginUser.Permissions = PermissionSvc.GetMenuPermission(loginUser.User)
		TokenSvc.RefreshToken(&loginUser)
	}
}
