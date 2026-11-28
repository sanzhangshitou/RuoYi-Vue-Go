// Package common 通用控制器（对应 Java 版 com.ruoyi.web.controller.common）。
package common

import (
	"github.com/gin-gonic/gin"

	services "ruoyi/app/Services/System"
	"ruoyi/config"
	captchapkg "ruoyi/pkg/captcha"
	"ruoyi/pkg/exception"
	"ruoyi/pkg/redisx"
	"ruoyi/pkg/response"
	"ruoyi/pkg/utils"
)

// CaptchaExpiration 验证码有效期（分钟）
const CaptchaExpiration = 2

// CaptchaImage 生成验证码（对应 CaptchaController.getCode：GET /captchaImage）
func CaptchaImage(c *gin.Context) {
	ajax := response.Success()
	// 生成验证码
	uuid, err := utils.FastUUID()
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	verifyKey := "captcha_codes:" + uuid
	var text string
	var base64Img string
	if config.AppConfig().Ruoyi.CaptchaType == "math" {
		// 数字计算
		expr, code := captchapkg.MathCaptcha()
		text = code
		img, err := captchapkg.Render(expr)
		if err != nil {
			panic(exception.NewBizError(err.Error()))
		}
		base64Img = img
	} else {
		// 字符验证
		code, img, err := captchapkg.CharCaptcha()
		if err != nil {
			panic(exception.NewBizError(err.Error()))
		}
		text = code
		base64Img = img
	}
	// 保存到 redis
	if err := redisx.SetCacheStr(verifyKey, text, CaptchaExpiration); err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	ajax.With("captchaEnabled", services.ConfigServiceInstance().SelectCaptchaEnabled())
	ajax.With("uuid", uuid)
	ajax.With("img", base64Img)
	ajax.WriteJson(c)
}
