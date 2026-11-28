package auth

import (
	"time"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/i18n"
	"ruoyi/app/Support/text"

	models "ruoyi/app/Models/System"
	services "ruoyi/app/Services/System"
)

// RegisterService 注册校验（对应 Java 版 SysRegisterService）
type RegisterService struct{}

// RegisterSvc 单例
var RegisterSvc = &RegisterService{}

// RegisterBody 注册请求（对应 RegisterBody）
type RegisterBody struct {
	Username        string `json:"username"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
	Code            string `json:"code"`
	Uuid            string `json:"uuid"`
}

// Register 注册（对应 SysRegisterService.register），返回错误消息（空为成功）
func (s *RegisterService) Register(body *RegisterBody, c *gin.Context) string {
	msg := ""
	username, password := body.Username, body.Password
	user := &models.SysUser{UserName: username}

	// 验证码开关
	if services.ConfigServiceInstance().SelectCaptchaEnabled() {
		s.ValidateCaptcha(username, body.Code, body.Uuid)
	}

	switch {
	case username == "":
		msg = "用户名不能为空"
	case password == "":
		msg = "用户密码不能为空"
	case len(username) < text.UsernameMinLength || len(username) > text.UsernameMaxLength:
		msg = "账户长度必须在2到20个字符之间"
	case len(password) < text.PasswordMinLength || len(password) > text.PasswordMaxLength:
		msg = "密码长度必须在5到20个字符之间"
	default:
		// 检查用户名唯一
		existing, err := getUserRepo().SelectUserByUserName(username)
		if err == nil && existing != nil {
			msg = "保存用户'" + username + "'失败，注册账号已存在"
		} else {
			user.NickName = username
			now := time.Now()
			user.PwdUpdateDate = &now
			if enc, err := EncryptPassword(password); err == nil {
				user.Password = enc
			}
			if err := getUserRepo().RegisterUser(user); err != nil {
				msg = "注册失败,请联系系统管理人员"
			} else {
				recordLogin(c, username, Register, i18n.Message("user.register.success"))
			}
		}
	}
	return msg
}

// ValidateCaptcha 校验验证码（对应 SysRegisterService.validateCaptcha）
func (s *RegisterService) ValidateCaptcha(username, code, uuid string) {
	verifyKey := CaptchaCodeKey + text.Nvl(uuid, "")
	captcha, ok := redisx.GetCacheStr(verifyKey)
	redisx.DeleteObject(verifyKey)
	if !ok {
		panic(exception.ErrCaptchaExpire)
	}
	if code != captcha && !equalIgnoreCase(code, captcha) {
		panic(exception.ErrCaptcha)
	}
}
