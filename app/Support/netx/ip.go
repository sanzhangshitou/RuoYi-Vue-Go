package netx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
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

// IsMatchedIp 判断 IP 是否匹配黑名单（分号分隔，支持 * 通配与 a-b 网段，
// 对应 IpUtils.isMatchedIp）
func IsMatchedIp(blackStr, ip string) bool {
	if text.IsEmpty(blackStr) || text.IsEmpty(ip) {
		return false
	}
	for _, part := range strings.Split(blackStr, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if part == ip {
			return true
		}
		if isIPWildCard(part) && ipInWildCard(part, ip) {
			return true
		}
		if isIPSegment(part) && ipInNet(part, ip) {
			return true
		}
	}
	return false
}

// isNumSegment 是否为 1~3 位数字
func isNumSegment(s string) bool {
	if len(s) < 1 || len(s) > 3 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isIP 是否为标准 IPv4 地址
func isIP(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for _, p := range parts {
		if !isNumSegment(p) {
			return false
		}
	}
	return true
}

// isIPWildCard 是否为通配符地址（10.10.10.*）
func isIPWildCard(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for i := 0; i < 3; i++ {
		if !isNumSegment(parts[i]) {
			return false
		}
	}
	return parts[3] == "*" || isNumSegment(parts[3])
}

// ipInWildCard 判断 IP 是否在通配符内（对应 ipIsInWildCardNoCheck）
func ipInWildCard(pattern, ip string) bool {
	pParts := strings.Split(pattern, ".")
	iParts := strings.Split(ip, ".")
	if len(iParts) != 4 {
		return false
	}
	for i := 0; i < len(pParts); i++ {
		if pParts[i] == "*" {
			break
		}
		if pParts[i] != iParts[i] {
			return false
		}
	}
	return true
}

// isIPSegment 是否为网段字符串（10.10.10.1-10.10.10.99）
func isIPSegment(s string) bool {
	idx := strings.Index(s, "-")
	if idx <= 0 {
		return false
	}
	return isIP(s[:idx]) && isIP(s[idx+1:])
}

// ipInNet 判断 IP 是否在网段内（对应 ipIsInNetNoCheck）
func ipInNet(iparea, ip string) bool {
	idx := strings.Index(iparea, "-")
	if idx <= 0 || !isIP(ip) {
		return false
	}
	start, err1 := ipToLong(iparea[:idx])
	end, err2 := ipToLong(iparea[idx+1:])
	target, err3 := ipToLong(ip)
	if err1 != nil || err2 != nil || err3 != nil {
		return false
	}
	if start > end {
		start, end = end, start
	}
	return start <= target && target <= end
}

// ipToLong IPv4 转为无符号整数
func ipToLong(s string) (uint32, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return 0, fmt.Errorf("invalid ip: %s", s)
	}
	var v uint32
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > 255 {
			return 0, fmt.Errorf("invalid ip: %s", s)
		}
		v = v<<8 | uint32(n)
	}
	return v, nil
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
