// Package exception 异常与全局异常处理（对应 Java 版 ServiceException / GlobalExceptionHandler）。
package exception

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Support/response"
)

// 业务异常（对应 Java 版 com.ruoyi.common.exception.ServiceException）
type BizError struct {
	Code int
	Msg  string
}

func NewBizError(msg string) *BizError { return &BizError{Code: response.CodeError, Msg: msg} }

// NewBizErrorCode 指定状态码的业务异常（对应 Java 版带 HttpStatus 的 AjaxResult.error）
func NewBizErrorCode(code int, msg string) *BizError { return &BizError{Code: code, Msg: msg} }

func NewBizErrorf(format string, a ...any) *BizError {
	return &BizError{Code: response.CodeError, Msg: fmt.Sprintf(format, a...)}
}

func (e *BizError) Error() string { return e.Msg }

// IsBizError 判断是否业务异常
func IsBizError(err error) bool {
	var be *BizError
	return errors.As(err, &be)
}

// 用户相关异常消息（对应 Java 版 user.password.not.match 等）
var (
	ErrUserPasswordNotMatch   = NewBizError("用户名或密码错误")
	ErrUserPasswordRetryLimit = NewBizError("密码输入错误次数过多，账户锁定10分钟")
	ErrUserNotExists          = NewBizError("登录用户不存在")
	ErrCaptcha                = NewBizError("验证码错误")
	ErrCaptchaExpire          = NewBizError("验证码已失效")
	ErrBlackList              = NewBizError("很遗憾，访问IP已被列入系统黑名单")
)

// Handler 全局异常处理（对应 Java 版 GlobalExceptionHandler）。
// gin recovery 之后将错误统一转换为 AjaxResult。
func Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				var be *BizError
				if errors.As(toError(err), &be) {
					response.Ajax{response.CodeTag: be.Code, response.MsgTag: be.Msg}.WriteJson(c)
					c.Abort()
					return
				}
				response.ErrorMsg(fmt.Sprintf("%v", err)).WriteJson(c)
				c.Abort()
			}
		}()
		c.Next()
	}
}

func toError(err any) error {
	if e, ok := err.(error); ok {
		return e
	}
	return errors.New(fmt.Sprintf("%v", err))
}
