package middleware

import (
	"io"
	"strings"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/exception"
)

// RepeatSubmit 防重复提交中间件（对应 @RepeatSubmit + SameUrlDataInterceptor）
// intervalMs 间隔时间（毫秒），Java 默认 5000
func RepeatSubmit(intervalMs int64) gin.HandlerFunc {
	if intervalMs <= 0 {
		intervalMs = 5000
	}
	return func(c *gin.Context) {
		url := c.Request.URL.Path
		// 仅 POST/PUT/DELETE 校验（对应 RepeatSubmitInterceptor.preHandle 的方法过滤）
		if c.Request.Method != "POST" && c.Request.Method != "PUT" && c.Request.Method != "DELETE" {
			c.Next()
			return
		}
		body := ""
		if c.Request.ContentLength > 0 {
			if b, err := io.ReadAll(c.Request.Body); err == nil {
				body = string(b)
				c.Request.Body = io.NopCloser(strings.NewReader(body))
			}
		}
		submitKey := c.Request.Method + ":" + url + ":" + body
		cacheKey := "repeat_submit:" + submitKey
		if redisx.HasKey(cacheKey) {
			panic(exception.NewBizError("不允许重复提交，请稍候再试"))
		}
		redisx.SetCacheStr(cacheKey, "", int(intervalMs/60000)+1)
		c.Next()
	}
}

// RateLimiter 限流中间件（对应 @RateLimiter + RateLimiterAspect，Redis 固定窗口）
// limit 时间窗口内最大请求数; timeout 窗口秒数
func RateLimiter(limit int64, timeout int) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "rate_limit:" + c.ClientIP() + ":" + c.Request.URL.Path
		count := redisx.Incr(key, timeout)
		if count > limit {
			panic(exception.NewBizError("访问过于频繁，请稍候再试"))
		}
		c.Next()
	}
}
