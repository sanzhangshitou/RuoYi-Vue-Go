// Package captcha 验证码生成（对应 Java 版 Kaptcha + CaptchaConfig）。
package captcha

import (
	"math/rand"
	"strconv"

	"github.com/mojocn/base64Captcha"
)

// DriverString 渲染驱动（与 Java Kaptcha 视觉风格近似：干扰线 + 波浪字符）
var driver = base64Captcha.NewDriverString(40, 160, 4, 2, 4, "0123456789+-*/=?", nil, nil, nil)

// 生成数字字符集
const charSet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ23456789"

// MathCaptcha 数学计算验证码（对应 KaptchaTextCreator.getText）
// 返回展示文本（如 "5+3=?"）与答案（如 "8"）
func MathCaptcha() (string, string) {
	cnumbers := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}
	var result int
	var expr string
	x := rand.Intn(10)
	y := rand.Intn(10)
	switch rand.Intn(3) {
	case 0:
		result = x * y
		expr = cnumbers[x] + "*" + cnumbers[y]
	case 1:
		if x != 0 && y%x == 0 {
			result = y / x
			expr = cnumbers[y] + "/" + cnumbers[x]
		} else {
			result = x + y
			expr = cnumbers[x] + "+" + cnumbers[y]
		}
	default:
		if x >= y {
			result = x - y
			expr = cnumbers[x] + "-" + cnumbers[y]
		} else {
			result = y - x
			expr = cnumbers[y] + "-" + cnumbers[x]
		}
	}
	return expr + "=?", strconv.Itoa(result)
}

// CharCaptcha 字符验证码（对应 captchaType=char）
// 返回答案与 Base64 图片
func CharCaptcha() (string, string, error) {
	b := make([]byte, 4)
	for i := range b {
		b[i] = charSet[rand.Intn(len(charSet))]
	}
	text := string(b)
	item, err := driver.DrawCaptcha(text)
	if err != nil {
		return "", "", err
	}
	return text, item.EncodeB64string(), nil
}

// Render 将指定文本渲染为 Base64 图片（数学验证码用）
func Render(text string) (string, error) {
	item, err := driver.DrawCaptcha(text)
	if err != nil {
		return "", err
	}
	return item.EncodeB64string(), nil
}
