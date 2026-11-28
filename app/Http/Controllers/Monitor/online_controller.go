// Package controllers 监控模块控制器。
// 本文件对应 SysUserOnlineController（在线用户监控）。
package controllers

import (
	"github.com/gin-gonic/gin"

	"ruoyi/app/Infrastructure/redisx"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/response"

	entities "ruoyi/app/Entities"
	auth "ruoyi/app/Services/Auth"
	services "ruoyi/app/Services/Monitor"
)

// SysUserOnlineList 查询在线用户（对应 list：GET /monitor/online/list）
func SysUserOnlineList(c *gin.Context) {
	ipaddr := c.Query("ipaddr")
	userName := c.Query("userName")

	svc := services.NewSysUserOnlineService()
	keys := redisx.Keys(auth.LoginTokenKey + "*")
	list := make([]*entities.OnlineUser, 0, len(keys))
	for _, key := range keys {
		loginUser, ok := redisx.GetCacheObject[auth.LoginUser](key)
		if !ok {
			continue
		}
		var online *entities.OnlineUser
		switch {
		case ipaddr != "" && userName != "":
			online = svc.SelectOnlineByInfo(ipaddr, userName, &loginUser)
		case ipaddr != "":
			online = svc.SelectOnlineByIpaddr(ipaddr, &loginUser)
		case userName != "" && loginUser.User != nil:
			online = svc.SelectOnlineByUserName(userName, &loginUser)
		default:
			online = svc.LoginUserToUserOnline(&loginUser)
		}
		if online != nil {
			list = append(list, online)
		}
	}
	// 反转列表（对应 Collections.reverse）
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	response.Table(list, int64(len(list))).WriteJson(c)
}

// SysUserOnlineForceLogout 强退用户（对应 forceLogout：DELETE /monitor/online/{tokenId}）
func SysUserOnlineForceLogout(c *gin.Context) {
	tokenId := c.Param("tokenId")
	if tokenId == "" {
		panic(exception.NewBizError("会话编号不能为空"))
	}
	redisx.DeleteObject(auth.LoginTokenKey + tokenId)
	response.Success().WriteJson(c)
}
