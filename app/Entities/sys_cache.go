// Package entities 视图对象（对应 Java 版 domain）。
package entities

// SysCache 缓存信息（对应 Java com.ruoyi.system.domain.SysCache）
type SysCache struct {
	CacheName  string `json:"cacheName"`            // 缓存名称
	CacheKey   string `json:"cacheKey,omitempty"`   // 缓存键名
	CacheValue string `json:"cacheValue,omitempty"` // 缓存内容
	Remark     string `json:"remark,omitempty"`     // 备注
}

// NewSysCache 构造缓存信息（对应 SysCache 构造方法）
func NewSysCache(cacheName, remark string) SysCache {
	return SysCache{CacheName: cacheName, Remark: remark}
}
