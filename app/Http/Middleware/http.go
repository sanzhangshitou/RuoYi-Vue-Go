package middleware

import (
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"ruoyi/config"
)

// Cors 跨域配置（对应 ResourcesConfig.addCorsMappings）
func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		c.Header("Access-Control-Allow-Origin", c.GetHeader("Origin"))
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, DELETE, PUT")
		c.Header("Access-Control-Allow-Headers", "Content-Type, If-Match, If-Modified-Since, If-None-Match, If-Unmodified-Since, X-Requested-With, Authorization")
		if method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// XssFilter XSS 过滤（对应 XssFilter + XssHttpServletRequestWrapper，Simplified：对 JSON body 做转义）
func XssFilter() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !config.AppConfig().Xss.Enabled {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		// 排除链接
		for _, ex := range strings.Split(config.AppConfig().Xss.Excludes, ",") {
			if strings.TrimSpace(ex) != "" && path == strings.TrimSpace(ex) {
				c.Next()
				return
			}
		}
		// 匹配链接
		matched := false
		for _, pattern := range strings.Split(config.AppConfig().Xss.UrlPatterns, ",") {
			p := strings.TrimSpace(pattern)
			if p == "" {
				continue
			}
			if strings.HasSuffix(p, "/*") && strings.HasPrefix(path, p[:len(p)-2]) {
				matched = true
				break
			}
			if path == p {
				matched = true
				break
			}
		}
		if matched && c.Request.ContentLength > 0 && strings.Contains(c.ContentType(), "application/json") {
			// JSON 参数转义处理：替换 body 中的 < >（对应 XssHttpServletRequestWrapper，仅处理 JSON 请求）
			body, err := c.GetRawData()
			if err == nil && len(body) > 0 {
				escaped := escapeXSS(string(body))
				c.Request.Body = io.NopCloser(strings.NewReader(escaped))
				c.Request.ContentLength = int64(len(escaped))
			}
		}
		c.Next()
	}
}

func escapeXSS(s string) string {
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}
