// Package services 监控模块业务层。
// 本文件对应 Java 版 com.ruoyi.web.controller.monitor.CacheController 的数据部分。
package services

import (
	"context"
	"sort"
	"strings"

	"ruoyi/app/Infrastructure/redisx"

	entities "ruoyi/app/Entities"
)

// CacheService 缓存监控业务（对应 CacheController + RedisTemplate 查询）
type CacheService struct{}

// NewCacheService 构造
func NewCacheService() *CacheService { return &CacheService{} }

// CacheNameList 获取缓存名称列表（对应 getNames）
func (s *CacheService) CacheNameList() []entities.SysCache {
	return []entities.SysCache{
		{CacheName: "login_tokens:", Remark: "用户信息"},
		{CacheName: "sys_config:", Remark: "配置信息"},
		{CacheName: "sys_dict:", Remark: "数据字典"},
		{CacheName: "captcha_codes:", Remark: "验证码"},
		{CacheName: "repeat_submit:", Remark: "防重提交"},
		{CacheName: "rate_limit:", Remark: "限流处理"},
		{CacheName: "pwd_err_cnt:", Remark: "密码错误次数"},
	}
}

// CacheInfo 缓存监控信息（对应 getInfo：info/dbSize/commandStats）
func (s *CacheService) CacheInfo() map[string]any {
	ctx := context.Background()
	client := redisx.Client()

	info, _ := client.Info(ctx).Result()
	dbSize, _ := client.DBSize(ctx).Result()
	commandStats, _ := client.Info(ctx, "commandstats").Result()

	result := map[string]any{
		"info":   parseRedisInfo(info),
		"dbSize": dbSize,
	}
	// 解析 commandstats 生成饼图数据
	var pieList []map[string]string
	for _, line := range strings.Split(commandStats, "\r\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "cmdstat_") {
			continue
		}
		idx := strings.Index(line, ":")
		if idx < 0 {
			continue
		}
		name := strings.TrimPrefix(line[:idx], "cmdstat_")
		property := line[idx+1:]
		value := subStringBetween(property, "calls=", ",usec")
		pieList = append(pieList, map[string]string{"name": name, "value": value})
	}
	result["commandStats"] = pieList
	return result
}

// parseRedisInfo 将 INFO 结果解析为 key/value 映射
func parseRedisInfo(raw string) map[string]string {
	result := map[string]string{}
	for _, line := range strings.Split(raw, "\r\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.Index(line, ":")
		if idx < 0 {
			continue
		}
		result[line[:idx]] = line[idx+1:]
	}
	return result
}

// subStringBetween 取两个标记之间的子串（对应 StringUtils.substringBetween）
func subStringBetween(s, open, close string) string {
	start := strings.Index(s, open)
	if start < 0 {
		return ""
	}
	start += len(open)
	end := strings.Index(s[start:], close)
	if end < 0 {
		return ""
	}
	return s[start : start+end]
}

// GetCacheKeys 根据缓存名称获取键集合（对应 getCacheKeys，排序返回）
func (s *CacheService) GetCacheKeys(cacheName string) []string {
	keys := redisx.Keys(cacheName + "*")
	sort.Strings(keys)
	return keys
}

// GetCacheValue 获取缓存内容（对应 getCacheValue）
func (s *CacheService) GetCacheValue(cacheName, cacheKey string) entities.SysCache {
	value, _ := redisx.GetCacheStr(cacheKey)
	return entities.SysCache{CacheName: cacheName, CacheKey: cacheKey, CacheValue: value}
}

// ClearCacheName 清理指定缓存名称（对应 clearCacheName）
func (s *CacheService) ClearCacheName(cacheName string) {
	keys := redisx.Keys(cacheName + "*")
	if len(keys) > 0 {
		redisx.DeleteObject(keys...)
	}
}

// ClearCacheKey 清理指定缓存键（对应 clearCacheKey）
func (s *CacheService) ClearCacheKey(cacheKey string) {
	redisx.DeleteObject(cacheKey)
}

// ClearCacheAll 清理全部缓存（对应 clearCacheAll）
func (s *CacheService) ClearCacheAll() {
	keys := redisx.Keys("*")
	if len(keys) > 0 {
		redisx.DeleteObject(keys...)
	}
}
