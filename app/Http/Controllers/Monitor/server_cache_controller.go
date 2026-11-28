// Package controllers 监控模块控制器。
// 本文件对应 ServerController（服务器监控）与 CacheController（缓存监控）。
package controllers

import (
	"github.com/gin-gonic/gin"

	services "ruoyi/app/Services/Monitor"
	"ruoyi/app/Support/response"
)

// ServerGetInfo 获取服务器相关信息（对应 ServerController.getInfo：GET /monitor/server）
func ServerGetInfo(c *gin.Context) {
	svc := services.NewServerService()
	response.SuccessData(svc.GetServerInfo()).WriteJson(c)
}

// CacheGetInfo 获取缓存监控信息（对应 CacheController.getInfo：GET /monitor/cache）
func CacheGetInfo(c *gin.Context) {
	svc := services.NewCacheService()
	response.SuccessData(svc.CacheInfo()).WriteJson(c)
}

// CacheGetNames 获取缓存名称列表（对应 getNames：GET /monitor/cache/getNames）
func CacheGetNames(c *gin.Context) {
	svc := services.NewCacheService()
	response.SuccessData(svc.CacheNameList()).WriteJson(c)
}

// CacheGetKeys 根据缓存名称获取键集合（对应 getKeys：GET /monitor/cache/getKeys/{cacheName}）
func CacheGetKeys(c *gin.Context) {
	svc := services.NewCacheService()
	response.SuccessData(svc.GetCacheKeys(c.Param("cacheName"))).WriteJson(c)
}

// CacheGetValue 获取缓存内容（对应 getValue：GET /monitor/cache/getValue/{cacheName}/{cacheKey}）
func CacheGetValue(c *gin.Context) {
	svc := services.NewCacheService()
	response.SuccessData(svc.GetCacheValue(c.Param("cacheName"), c.Param("cacheKey"))).WriteJson(c)
}

// CacheClearCacheName 清理指定缓存名称（对应 clearCacheName：DELETE /monitor/cache/clearCacheName/{cacheName}）
func CacheClearCacheName(c *gin.Context) {
	svc := services.NewCacheService()
	svc.ClearCacheName(c.Param("cacheName"))
	response.Success().WriteJson(c)
}

// CacheClearCacheKey 清理指定缓存键（对应 clearCacheKey：DELETE /monitor/cache/clearCacheKey/{cacheKey}）
func CacheClearCacheKey(c *gin.Context) {
	svc := services.NewCacheService()
	svc.ClearCacheKey(c.Param("cacheKey"))
	response.Success().WriteJson(c)
}

// CacheClearCacheAll 清理全部缓存（对应 clearCacheAll：DELETE /monitor/cache/clearCacheAll）
func CacheClearCacheAll(c *gin.Context) {
	svc := services.NewCacheService()
	svc.ClearCacheAll()
	response.Success().WriteJson(c)
}
