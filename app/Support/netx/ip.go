package netx

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Support/text"
)

// AddressEnabled 是否查询 IP 归属地（对应 ruoyi.addressEnabled），由 bootstrap 注入
var AddressEnabled = false

// IpAddr 获取客户端 IP（对应 IpUtils.getIpAddr）
func IpAddr(c *gin.Context) string {
	ip := c.ClientIP()
	forwarded := c.GetHeader("X-Forwarded-For")
	if forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if len(parts) > 0 && parts[0] != "" {
			ip = strings.TrimSpace(parts[0])
		}
	}
	if realIP := c.GetHeader("X-Real-IP"); realIP != "" && ip == "" {
		ip = realIP
	}
	return ip
}

// InternalIp 是否内网 IP（对应 IpUtils.internalIp）
func InternalIp(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return true
	}
	return parsed.IsLoopback() || parsed.IsLinkLocalUnicast() || parsed.IsPrivate()
}

// IsMatchedIp 判断 IP 是否匹配黑名单（逗号分隔，支持 * 通配，对应 IpUtils.isMatchedIp）
func IsMatchedIp(blackStr, ip string) bool {
	if text.IsEmpty(blackStr) || text.IsEmpty(ip) {
		return false
	}
	for _, part := range strings.Split(blackStr, ",") {
		part = strings.TrimSpace(part)
		if part == ip {
			return true
		}
		if strings.Contains(part, "*") {
			if ipWildcardMatch(part, ip) {
				return true
			}
		}
	}
	return false
}

func ipWildcardMatch(pattern, ip string) bool {
	pParts := strings.Split(pattern, ".")
	iParts := strings.Split(ip, ".")
	if len(pParts) != len(iParts) {
		return false
	}
	for i := range pParts {
		if pParts[i] != "*" && pParts[i] != iParts[i] {
			return false
		}
	}
	return true
}

// RealAddressByIP 根据 IP 获取归属地（对应 AddressUtils.getRealAddressByIP）
func RealAddressByIP(ip string) string {
	if InternalIp(ip) {
		return "内网IP"
	}
	if !AddressEnabled {
		return "内网IP"
	}
	client := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
		"https://whois.pconline.com/ipJson.jsp?ip="+ip+"&json=true", nil)
	if err != nil {
		return "XX XX"
	}
	resp, err := client.Do(req)
	if err != nil {
		return "XX XX"
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "XX XX"
	}
	var m map[string]string
	if err := json.Unmarshal(body, &m); err != nil {
		return "XX XX"
	}
	city := m["city"]
	region := m["pro"]
	if city == "" && region == "" {
		return "XX XX"
	}
	if city == "XX" {
		return region
	}
	return region + " " + city
}
