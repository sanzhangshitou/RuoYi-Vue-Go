// Package captcha 验证码生成（对应 Java 版 Kaptcha + CaptchaConfig）。
package captcha

import (
	"bytes"
	"encoding/base64"
	"image/jpeg"
	"image/png"
	"math/rand"
	"strconv"

	"github.com/mojocn/base64Captcha"
)

// clearFont 清晰易读的字体（base64Captcha 内置 wqy-microhei）。
// 默认驱动会在 9 种艺术花体（3Dumb、Flim-Flam、Comismsh 等）中随机选择，
// 数字会被渲染成难以辨认的“乱码”，因此显式指定字体。
const clearFont = "wqy-microhei.ttc"

// charSet 字符验证码字符集（去掉易混淆的 0/O/1/I）
const charSet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ23456789"

// 验证码尺寸（对应 Java 版 KaptchaConfig：kaptcha.image.width=160、height=60）
const (
	captchaWidth  = 160
	captchaHeight = 60
)

var (
	// mathDriver 数学计算验证码驱动
	// （对应 captchaProducerMath：160×60、无噪点 NoNoise、无干扰线）
	mathDriver = base64Captcha.NewDriverString(
		captchaHeight, captchaWidth, 0, 0, 6,
		"0123456789+-*/=?",
		nil, nil,
		[]string{clearFont},
	)
	// charDriver 字符验证码驱动（对应 captchaProducer：160×60、默认少量噪点）
	charDriver = base64Captcha.NewDriverString(
		captchaHeight, captchaWidth, 2, 0, 4,
		charSet,
		nil, nil,
		[]string{clearFont},
	)
)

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
// 返回答案与 Base64 图片（裸 base64，不含 data URI 前缀）
func CharCaptcha() (string, string, error) {
	b := make([]byte, 4)
	for i := range b {
		b[i] = charSet[rand.Intn(len(charSet))]
	}
	text := string(b)
	item, err := charDriver.DrawCaptcha(text)
	if err != nil {
		return "", "", err
	}
	img, err := encodeBase64JPEG(item)
	if err != nil {
		return "", "", err
	}
	return text, img, nil
}

// Render 将指定文本渲染为 Base64 图片（数学验证码用）
// 返回裸 base64（不含 data URI 前缀），与 Java 版 CaptchaController 返回格式一致
func Render(text string) (string, error) {
	item, err := mathDriver.DrawCaptcha(text)
	if err != nil {
		return "", err
	}
	return encodeBase64JPEG(item)
}

// encodeBase64JPEG 将验证码图片转换为 JPEG 裸 base64。
// 前端 RuoYi-Vue3 使用 'data:image/gif;base64,' + img 自行拼接前缀，
// 且 Java 版返回的也是裸 base64（Kaptcha 输出 JPEG），这里保持一致。
func encodeBase64JPEG(item base64Captcha.Item) (string, error) {
	var pngBuf bytes.Buffer
	if _, err := item.WriteTo(&pngBuf); err != nil {
		return "", err
	}
	img, err := png.Decode(bytes.NewReader(pngBuf.Bytes()))
	if err != nil {
		return "", err
	}
	var jpegBuf bytes.Buffer
	if err := jpeg.Encode(&jpegBuf, img, &jpeg.Options{Quality: 90}); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(jpegBuf.Bytes()), nil
}
