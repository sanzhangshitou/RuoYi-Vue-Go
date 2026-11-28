package auth

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	dbpkg "ruoyi/app/Infrastructure/db"
	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/i18n"
	"ruoyi/app/Support/netx"
	"ruoyi/app/Support/text"
	"ruoyi/app/Support/useragent"

	repos "ruoyi/app/Repositories/System"
	"ruoyi/app/Services/Async"
	services "ruoyi/app/Services/System"
)

// 登录成功/失败状态（对应 Constants）
const (
	LoginSuccess = "Success"
	LoginFail    = "Error"
	Logout       = "Logout"
	Register     = "Register"
)

// 用户状态（对应 UserStatus 枚举）
const (
	StatusOK      = "0"
	StatusDisable = "1"
	DelDeleted    = "2"
)

var (
	userRepoOnce sync.Once
	userRepo     *repos.UserRepo
)

func getUserRepo() *repos.UserRepo {
	userRepoOnce.Do(func() { userRepo = repos.NewUserRepo(dbpkg.DB()) })
	return userRepo
}

// LoginService 登录校验（对应 Java 版 SysLoginService）
type LoginService struct{}

// LoginSvc 单例
var LoginSvc = &LoginService{}

// recordLogin 记录登录日志（对应 AsyncFactory.recordLogininfor：从请求取 IP、
// User-Agent 并解析浏览器/操作系统）
func recordLogin(c *gin.Context, username, status, message string) {
	ua := c.GetHeader("User-Agent")
	async.RecordLogininfor(username, status, message, netx.IpAddr(c), useragent.Browser(ua), useragent.OperatingSystem(ua))
}

// Login 登录验证（对应 SysLoginService.login）
func (s *LoginService) Login(username, password, code, uuid string, c *gin.Context) (string, error) {
	// 验证码校验
	s.ValidateCaptcha(username, code, uuid, c)
	// 登录前置校验
	s.LoginPreCheck(username, password, c)

	ip := netx.IpAddr(c)

	// 用户验证（对应 UserDetailsServiceImpl.loadUserByUsername + AuthenticationManager）
	user, err := getUserRepo().SelectUserByUserName(username)
	if err != nil {
		return "", exception.NewBizError(err.Error())
	}
	if user == nil {
		recordLogin(c, username, LoginFail, i18n.Message("user.not.exists"))
		return "", exception.NewBizError(i18n.Message("user.not.exists"))
	}
	if user.DelFlag == DelDeleted {
		recordLogin(c, username, LoginFail, i18n.Message("user.password.delete"))
		return "", exception.NewBizError(i18n.Message("user.password.delete"))
	}
	if user.Status == StatusDisable {
		recordLogin(c, username, LoginFail, i18n.Message("user.blocked"))
		return "", exception.NewBizError(i18n.Message("user.blocked"))
	}
	// 密码校验（含锁定计数）
	if err := PasswordSvc.Validate(user, username, password); err != nil {
		recordLogin(c, username, LoginFail, i18n.Message("user.password.not.match"))
		return "", err
	}
	// 构造登录用户（对应 createLoginUser）
	loginUser := &LoginUser{
		UserId:      user.UserId,
		DeptId:      user.DeptId,
		Permissions: PermissionSvc.GetMenuPermission(user),
		User:        user,
	}
	recordLogin(c, username, LoginSuccess, i18n.Message("user.login.success"))
	// 记录登录信息
	now := time.Now()
	_ = getUserRepo().UpdateLoginInfo(user.UserId, ip, now)
	// 生成token
	return TokenSvc.CreateToken(loginUser, c)
}

// ValidateCaptcha 校验验证码（对应 validateCaptcha）
func (s *LoginService) ValidateCaptcha(username, code, uuid string, c *gin.Context) {
	if !services.ConfigServiceInstance().SelectCaptchaEnabled() {
		return
	}
	verifyKey := CaptchaCodeKey + text.Nvl(uuid, "")
	captcha, ok := redisx.GetCacheStr(verifyKey)
	if !ok {
		recordLogin(c, username, LoginFail, i18n.Message("user.jcaptcha.expire"))
		panic(exception.ErrCaptchaExpire)
	}
	redisx.DeleteObject(verifyKey)
	if code != captcha && !equalIgnoreCase(code, captcha) {
		recordLogin(c, username, LoginFail, i18n.Message("user.jcaptcha.error"))
		panic(exception.ErrCaptcha)
	}
}

// LoginPreCheck 登录前置校验（对应 loginPreCheck）
func (s *LoginService) LoginPreCheck(username, password string, c *gin.Context) {
	ip := netx.IpAddr(c)
	// 用户名或密码为空 错误
	if username == "" || password == "" {
		recordLogin(c, username, LoginFail, i18n.Message("not.null"))
		panic(exception.ErrUserNotExists)
	}
	// 密码如果不在指定范围内 错误
	if len(password) < text.PasswordMinLength || len(password) > text.PasswordMaxLength {
		recordLogin(c, username, LoginFail, i18n.Message("user.password.not.match"))
		panic(exception.ErrUserPasswordNotMatch)
	}
	// 用户名不在指定范围内 错误
	if len(username) < text.UsernameMinLength || len(username) > text.UsernameMaxLength {
		recordLogin(c, username, LoginFail, i18n.Message("user.password.not.match"))
		panic(exception.ErrUserPasswordNotMatch)
	}
	// IP黑名单校验
	blackStr := services.ConfigServiceInstance().SelectConfigByKey("sys.login.blackIPList")
	if netx.IsMatchedIp(blackStr, ip) {
		recordLogin(c, username, LoginFail, i18n.Message("login.blocked"))
		panic(exception.ErrBlackList)
	}
}

func equalIgnoreCase(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
